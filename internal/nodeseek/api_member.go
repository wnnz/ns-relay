package nodeseek

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const memberCacheTTL = 30 * time.Minute

func memberCacheKey(name string) string {
	return "member:" + strings.ToLower(strings.TrimSpace(name))
}

// RememberMember caches a known username -> UID mapping discovered while parsing feeds or threads.
func (c *Client) RememberMember(username string, uid int64) {
	name := strings.TrimSpace(username)
	if name == "" || name == "坛友" || uid <= 0 {
		return
	}
	c.cache.Set(memberCacheKey(name), uid, memberCacheTTL)
}

func (c *Client) rememberPostSummaries(items []PostSummary) {
	for _, it := range items {
		c.RememberMember(it.Author, it.AuthorUID)
	}
}

func (c *Client) rememberPostDetail(d PostDetail) {
	c.RememberMember(d.Author, d.AuthorUID)
	for _, cm := range d.Comments {
		c.RememberMember(cm.Author, cm.AuthorUID)
	}
}

// ResolveMemberByName resolves a NodeSeek @username (from /member?t=...) to its numeric UID.
func (c *Client) ResolveMemberByName(ctx context.Context, username string) (int64, error) {
	name := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if name == "" {
		return 0, newRejectedError("无效的用户名")
	}
	key := memberCacheKey(name)
	if v, ok := c.cache.Get(key); ok {
		if uid, ok := v.(int64); ok && uid > 0 {
			return uid, nil
		}
	}

	if uid := c.probeMemberEndpoint(ctx, name); uid > 0 {
		c.RememberMember(name, uid)
		return uid, nil
	}

	if feed, err := c.Search(ctx, name, "all", 1); err == nil {
		for _, it := range feed.Items {
			if it.AuthorUID > 0 && strings.EqualFold(strings.TrimSpace(it.Author), name) {
				c.RememberMember(name, it.AuthorUID)
				return it.AuthorUID, nil
			}
		}
	}
	return 0, newRejectedError("未能解析该用户名对应的 UID，请确认已绑定有效 NodeSeek Cookie")
}

func (c *Client) probeMemberEndpoint(ctx context.Context, name string) int64 {
	if err := c.limiter.Wait(ctx); err != nil {
		return 0
	}
	creds, bound, _, _ := c.LoadCredentials(ctx)
	target := c.baseURL + "/member?t=" + url.QueryEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0
	}
	ua := creds.UserAgent
	if ua == "" {
		ua = defaultUserAgent
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
	if bound && creds.Cookie != "" && isSameOriginURL(req.URL, c.baseURL) {
		req.Header.Set("Referer", c.baseURL+"/")
		req.Header.Set("Cookie", creds.Cookie)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	if resp.Request != nil && resp.Request.URL != nil {
		if uid := extractSpaceUID(resp.Request.URL.Path); uid > 0 {
			return uid
		}
	}
	if resp.StatusCode >= 400 {
		return 0
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return 0
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return 0
	}
	var matched int64
	doc.Find("#nsk-body-left a[href*='/space/'], .member-card a[href*='/space/'], .user-info a[href*='/space/']").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		if link.ParentsFiltered(".nsk-new-member-board").Length() > 0 {
			return true
		}
		uid := extractSpaceUID(link.AttrOr("href", ""))
		if uid <= 0 {
			return true
		}
		txt := strings.TrimSpace(link.Text())
		if txt == "" || strings.EqualFold(txt, name) {
			matched = uid
			return false
		}
		if matched == 0 {
			matched = uid
		}
		return true
	})
	return matched
}

package nodeseek

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// FeedQuery defines query parameters for fetching a NodeSeek board feed.
type FeedQuery struct {
	Category string
	Page     int
	Source   string
	Force    bool
}

// FetchFeed retrieves posts for a category and page using web SSR, RSS, or auto fallback.
func (c *Client) FetchFeed(ctx context.Context, category string, page int, source string) (FeedResult, error) {
	return c.FetchFeedWithOptions(ctx, FeedQuery{
		Category: category,
		Page:     page,
		Source:   source,
	})
}

// FetchFeedWithOptions retrieves posts using structured options, optionally bypassing local TTL caches.
func (c *Client) FetchFeedWithOptions(ctx context.Context, q FeedQuery) (FeedResult, error) {
	cat := NormalizeCategory(q.Category)
	page := q.Page
	if page < 1 {
		page = 1
	}
	src := strings.ToLower(strings.TrimSpace(q.Source))
	if src != "web" && src != "rss" {
		src = "auto"
	}
	if q.Force {
		c.cache.Delete(fmt.Sprintf("feed:%s:%d", cat, page))
		c.cache.Delete("rss:feed")
	}
	if src == "rss" {
		if IsWebOnlyCategory(cat) {
			if _, bound, _, _ := c.LoadCredentials(ctx); bound {
				if webRes, err := c.fetchWebFeedCached(ctx, cat, page); err == nil {
					webRes.Notice = fmt.Sprintf("官方公开 RSS 不包含「%s」板块内容，已自动通过网页会话加载", CategoryName(cat))
					return webRes, nil
				}
			}
			if cat == "inside" {
				return c.feedFromRSS(ctx, cat, true, "「内版」仅对已登录会员开放且不包含在公开 RSS 中，请导入有效 Cookie 并使用智能/网页源查看")
			}
			return c.feedFromRSS(ctx, cat, true, fmt.Sprintf("官方公开 RSS 不包含「%s」板块内容，请切换至「智能」或「网页」源查看", CategoryName(cat)))
		}
		return c.feedFromRSS(ctx, cat, false, "")
	}

	res, err := c.fetchWebFeedCached(ctx, cat, page)
	if err == nil {
		return res, nil
	}

	if cat == "inside" {
		return FeedResult{
			Category:     cat,
			Page:         1,
			HasMore:      false,
			Source:       "web",
			FallbackUsed: true,
			Notice:       "「内版」仅对已登录且等级达标的会员开放，请导入或更新有效 NodeSeek Cookie",
			Items:        []PostSummary{},
		}, nil
	}

	if src == "auto" {
		notice := "网页端上游暂触发风控，已自动切换至 NodeSeek 官方 RSS 实时源"
		if ue, ok := AsUpstreamError(err); ok && ue.Code != CodeUpstreamChallenge {
			notice = "网页端上游暂不可达，已自动降级为官方 RSS 实时源"
		}
		if rssFeed, rssErr := c.feedFromRSS(ctx, cat, true, notice); rssErr == nil {
			return rssFeed, nil
		}
	}
	return FeedResult{}, err
}

func (c *Client) fetchWebFeedCached(ctx context.Context, cat string, page int) (FeedResult, error) {
	cacheKey := fmt.Sprintf("feed:%s:%d", cat, page)
	v, err := c.cache.Do(cacheKey, 25*time.Second, func() (any, error) {
		target := c.buildListURL(cat, page)
		body, _, status, err := c.doRequest(ctx, upstreamRequest{
			method: http.MethodGet,
			url:    target,
			headers: map[string]string{
				"Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			},
		})
		if err != nil {
			return nil, err
		}
		if status >= 400 {
			return nil, newRejectedError(fmt.Sprintf("版块列表请求失败 (HTTP %d)", status))
		}
		items, hasMore, err := ParseFeedHTML(body, c.baseURL, cat)
		if err != nil {
			return nil, err
		}
		return FeedResult{
			Category: cat,
			Page:     page,
			HasMore:  hasMore,
			Source:   "web",
			Items:    items,
		}, nil
	})
	if err != nil {
		return FeedResult{}, err
	}
	res := v.(FeedResult)
	c.rememberPostSummaries(res.Items)
	return res, nil
}

func (c *Client) feedFromRSS(ctx context.Context, cat string, fallback bool, notice string) (FeedResult, error) {
	items, _, err := c.FetchRSS(ctx)
	if err != nil {
		return FeedResult{}, err
	}
	filtered := items
	if cat != "all" {
		filtered = make([]PostSummary, 0, len(items))
		for _, it := range items {
			if it.Category == cat {
				filtered = append(filtered, it)
			}
		}
	}
	return FeedResult{
		Category:     cat,
		Page:         1,
		HasMore:      false,
		Source:       "rss",
		FallbackUsed: fallback,
		Notice:       notice,
		Items:        filtered,
	}, nil
}

func (c *Client) buildListURL(cat string, page int) string {
	if cat == "all" {
		if page <= 1 {
			return c.baseURL + "/"
		}
		return fmt.Sprintf("%s/page-%d", c.baseURL, page)
	}
	if page <= 1 {
		return fmt.Sprintf("%s/categories/%s", c.baseURL, cat)
	}
	return fmt.Sprintf("%s/categories/%s/page-%d", c.baseURL, cat, page)
}

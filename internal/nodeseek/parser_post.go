package nodeseek

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var reCSRFInline = regexp.MustCompile(`["']?csrf[-_]?token["']?\s*[:=]\s*["']([^"']+)["']`)

type parsedPostBundle struct {
	detail    PostDetail
	csrfToken string
}

// FetchPost retrieves a post detail page and its paginated comments, falling back to RSS when challenged.
func (c *Client) FetchPost(ctx context.Context, postID int64, page int) (PostDetail, string, error) {
	if page < 1 {
		page = 1
	}
	cacheKey := fmt.Sprintf("post:%d:%d", postID, page)
	v, err := c.cache.Do(cacheKey, 20*time.Second, func() (any, error) {
		target := fmt.Sprintf("%s/post-%d-%d", c.baseURL, postID, page)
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
		if status == http.StatusNotFound {
			return nil, newRejectedError("帖子不存在或需要更高权限查看")
		}
		if status >= 400 {
			return nil, newRejectedError(fmt.Sprintf("读取帖子失败 (HTTP %d)", status))
		}
		detail, csrf, err := ParsePostHTML(body, c.baseURL, postID, page)
		if err != nil {
			return nil, err
		}
		if page > 1 && (detail.Author == "" || detail.Author == "坛友") {
			if p1, _, p1Err := c.FetchPost(ctx, postID, 1); p1Err == nil {
				detail.Author = p1.Author
				detail.AuthorUID = p1.AuthorUID
				detail.AuthorAvatar = p1.AuthorAvatar
				detail.Rank = p1.Rank
				detail.IsReadOnly = detail.IsReadOnly || p1.IsReadOnly
				if detail.OPCommentID == 0 {
					detail.OPCommentID = p1.OPCommentID
					detail.CollectionCount = p1.CollectionCount
					detail.UpvoteCount = p1.UpvoteCount
					detail.LikeCount = p1.LikeCount
					detail.DislikeCount = p1.DislikeCount
					detail.Upvoted = p1.Upvoted
					detail.Liked = p1.Liked
					detail.Disliked = p1.Disliked
				}
				if detail.ContentMarkdown == "" {
					detail.ContentMarkdown = p1.ContentMarkdown
				}
				if detail.PublishedAt == "" {
					detail.PublishedAt = p1.PublishedAt
				}
				for i := range detail.Comments {
					if (p1.AuthorUID > 0 && detail.Comments[i].AuthorUID == p1.AuthorUID) ||
						(p1.Author != "" && detail.Comments[i].Author == p1.Author) {
						detail.Comments[i].IsOP = true
					}
				}
			}
		}
		return parsedPostBundle{detail: detail, csrfToken: csrf}, nil
	})
	if err == nil {
		b := v.(parsedPostBundle)
		detail := b.detail
		if len(detail.Comments) > 0 {
			cp := make([]CommentItem, len(detail.Comments))
			copy(cp, detail.Comments)
			detail.Comments = cp
		}
		c.rememberPostDetail(detail)
		return detail, b.csrfToken, nil
	}

	if rssDetail, ok := c.tryPostFromRSS(ctx, postID); ok {
		return rssDetail, "", nil
	}
	return PostDetail{}, "", err
}

func (c *Client) tryPostFromRSS(ctx context.Context, postID int64) (PostDetail, bool) {
	items, contents, err := c.FetchRSS(ctx)
	if err != nil {
		return PostDetail{}, false
	}
	for _, it := range items {
		if it.ID != postID {
			continue
		}
		return PostDetail{
			ID:           it.ID,
			Title:        it.Title,
			Category:     it.Category,
			CategoryName: it.CategoryName,
			Author:       it.Author,
			PublishedAt:  it.PublishedAt,
			ContentHTML:  contents[postID],
			Page:         1,
			TotalPages:   1,
			Source:       "rss",
			Notice:       "当前正文来自 NodeSeek 官方 RSS 缓存；导入有效浏览器 Cookie 后可加载完整楼层回复与互动",
			URL:          it.URL,
			Comments:     []CommentItem{},
		}, true
	}
	return PostDetail{}, false
}

// ParsePostHTML parses a NodeSeek SSR thread page into PostDetail and extracts any csrf-token.
func ParsePostHTML(raw []byte, baseURL string, postID int64, page int) (PostDetail, string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(raw))
	if err != nil {
		return PostDetail{}, "", err
	}

	scriptMeta := parseTempScriptPost(doc)
	title := strings.TrimSpace(doc.Find(".post-title-link").First().Text())
	if title == "" && scriptMeta.Title != "" {
		title = scriptMeta.Title
	}
	if title == "" {
		h1Clone := doc.Find("h1.post-title, .nsk-post h1, article h1").First().Clone()
		h1Clone.Find("span, svg").Remove()
		title = strings.TrimSpace(h1Clone.Text())
	}
	if title == "" {
		title = strings.TrimSuffix(strings.TrimSpace(doc.Find("title").First().Text()), " - NodeSeek")
	}

	catSlug := extractPostDetailCategory(doc, scriptMeta.Category)

	opItem := findOPContainer(doc, page)
	opAuthor, opUID := scriptMeta.OPName, scriptMeta.OPUID
	opAvatar, opTime, contentHTML := "", "", ""
	opCommentID := scriptMeta.OPFloor.CommentID
	if opItem != nil && opItem.Length() > 0 {
		if a, u := extractAuthor(opItem); a != "" && a != "坛友" {
			opAuthor, opUID = a, u
		}
		if opCommentID == 0 {
			opCommentID = int64(extractCount(opItem.AttrOr("data-comment-id", "")))
		}
		opAvatar = resolveURL(baseURL, opItem.Find("img.avatar-normal, img").First().AttrOr("src", ""))
		opTimeEl := opItem.Find("time").First()
		opTime = strings.TrimSpace(opTimeEl.AttrOr("title", opTimeEl.AttrOr("datetime", opTimeEl.Text())))
		contentHTML = normalizeContentHTML(opItem.Find("article.post-content, .post-content").First(), baseURL)
	}
	rank := scriptMeta.Rank
	if rank == 0 {
		rank = extractPostRank(doc.Find(".nsk-post .post-title, h1.post-title").First())
	}
	isReadOnly := doc.Find(".nsk-post .read-only, .post-title .read-only").Length() > 0
	comments := parseComments(doc, baseURL, opUID, opAuthor, page, scriptMeta)
	totalPages := parseTotalPages(doc, page)
	csrf := extractCSRF(doc, raw)

	return PostDetail{
		ID:           postID,
		Title:        title,
		Category:     catSlug,
		CategoryName: CategoryName(catSlug),
		Author:       opAuthor,
		AuthorUID:    opUID,
		AuthorAvatar: opAvatar,
		PublishedAt:  opTime,
		Views:           extractCount(doc.Find(".info-views-count, .views-count").First().Text()),
		Replies:         max(extractCount(doc.Find(".info-comments-count, .comments-count").First().Text()), len(comments)),
		Rank:            rank,
		IsReadOnly:      isReadOnly,
		OPCommentID:     opCommentID,
		CollectionCount: scriptMeta.CollectionCount,
		UpvoteCount:     scriptMeta.OPFloor.UpvoteCount,
		LikeCount:       scriptMeta.OPFloor.LikeCount,
		DislikeCount:    scriptMeta.OPFloor.DislikeCount,
		Upvoted:         scriptMeta.OPFloor.Upvoted,
		Liked:           scriptMeta.OPFloor.Liked,
		Disliked:        scriptMeta.OPFloor.Disliked,
		ContentHTML:     strings.TrimSpace(contentHTML),
		ContentMarkdown: scriptMeta.OPMarkdown,
		Page:            page,
		TotalPages:   totalPages,
		Collected:    scriptMeta.Collected || doc.Find(".collection-btn.collected, .collected").Length() > 0,
		Source:       "web",
		URL:          fmt.Sprintf("%s/post-%d-%d", baseURL, postID, page),
		Comments:     comments,
	}, csrf, nil
}

func findOPContainer(doc *goquery.Document, page int) *goquery.Selection {
	// Explicit OP container selectors that never match floor comments inside .comments.
	for _, selector := range []string{".content-item.op", ".nsk-post > .content-item", ".post-main"} {
		sel := doc.Find(selector).First()
		if sel.Length() > 0 && sel.ParentsFiltered(".comments, ul.comments").Length() == 0 {
			return sel
		}
	}
	if page > 1 {
		return nil
	}
	// On page 1 only, accept a top-level .content-item outside .comments.
	var found *goquery.Selection
	doc.Find(".nsk-post-wrapper .content-item, .content-item").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if s.ParentsFiltered(".comments, ul.comments").Length() == 0 && !s.HasClass("comment-item") {
			found = s
			return false
		}
		return true
	})
	return found
}

func parseTotalPages(doc *goquery.Document, current int) int {
	maxPage := current
	doc.Find(".nsk-pager a, .pager-pos, .pagination a").Each(func(_ int, s *goquery.Selection) {
		n := extractCount(s.Text())
		if n > maxPage && n < 5000 {
			maxPage = n
		}
	})
	if maxPage < 1 {
		return 1
	}
	return maxPage
}

func extractCSRF(doc *goquery.Document, raw []byte) string {
	if token := strings.TrimSpace(doc.Find(`meta[name="csrf-token"]`).AttrOr("content", "")); token != "" {
		return token
	}
	if m := reCSRFInline.FindSubmatch(raw); len(m) > 1 {
		return string(m[1])
	}
	return ""
}

func extractPostDetailCategory(doc *goquery.Document, scriptCat string) string {
	if strings.TrimSpace(scriptCat) != "" {
		if norm := NormalizeCategory(scriptCat); norm != "all" {
			return norm
		}
	}
	// Try post-scoped category selectors in strict priority order so global <header> nav links never match first.
	for _, selector := range []string{
		".nsk-post .post-category",
		".post-category",
		".content-category a",
		".nsk-post a[href*='/categories/']",
		".nsk-post-wrapper a[href*='/categories/']",
		"article a[href*='/categories/']",
	} {
		var found string
		doc.Find(selector).EachWithBreak(func(_ int, s *goquery.Selection) bool {
			if s.ParentsFiltered("header, nav, #nsk-head").Length() > 0 {
				return true
			}
			if href, ok := s.Attr("href"); ok {
				if m := reCatSlug.FindStringSubmatch(href); len(m) > 1 {
					found = NormalizeCategory(m[1])
					return false
				}
			}
			if txt := strings.TrimSpace(s.Text()); txt != "" {
				if norm := NormalizeCategory(txt); norm != "all" {
					found = norm
					return false
				}
			}
			return true
		})
		if found != "" {
			return found
		}
	}
	return "all"
}

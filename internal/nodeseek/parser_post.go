package nodeseek

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var (
	reCSRFInline = regexp.MustCompile(`["']?csrf[-_]?token["']?\s*[:=]\s*["']([^"']+)["']`)
	reFloorNum   = regexp.MustCompile(`#?(\d+)`)
)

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
		body, _, status, err := c.doRequest(ctx, http.MethodGet, target, nil, map[string]string{
			"Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
		}, false)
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

	title := strings.TrimSpace(doc.Find("h1.post-title, .nsk-post h1, article h1").First().Text())
	if title == "" {
		title = strings.TrimSpace(doc.Find("title").First().Text())
		title = strings.TrimSuffix(title, " - NodeSeek")
	}

	catSlug := "all"
	if href, ok := doc.Find(".post-category, a[href*='/categories/']").First().Attr("href"); ok {
		if m := reCatSlug.FindStringSubmatch(href); len(m) > 1 {
			catSlug = NormalizeCategory(m[1])
		}
	}

	opItem := findOPContainer(doc, page)
	opAuthor, opUID := "", int64(0)
	opAvatar, opTime, contentHTML := "", "", ""
	if opItem != nil && opItem.Length() > 0 {
		opAuthor, opUID = extractAuthor(opItem)
		opAvatar = resolveURL(baseURL, opItem.Find("img.avatar-normal, img").First().AttrOr("src", ""))
		opTimeEl := opItem.Find("time").First()
		opTime = strings.TrimSpace(opTimeEl.AttrOr("title", opTimeEl.AttrOr("datetime", opTimeEl.Text())))
		contentSel := opItem.Find("article.post-content, .post-content").First()
		contentHTML = normalizeContentHTML(contentSel, baseURL)
	}

	scriptMeta := parseTempScriptPost(doc)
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
		Rank:            scriptMeta.Rank,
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

func parseComments(doc *goquery.Document, baseURL string, opUID int64, opAuthor string, page int, scriptMeta PostScriptMeta) []CommentItem {
	comments := make([]CommentItem, 0, 20)
	floorSeed := (page - 1) * 10

	doc.Find(".comments .content-item, ul.comments > li, .comment-item").Each(func(idx int, s *goquery.Selection) {
		bodySel := s.Find("article.post-content, .post-content, .comment-content").First()
		bodyHTML := normalizeContentHTML(bodySel, baseURL)
		if bodyHTML == "" {
			return
		}
		author, uid := extractAuthor(s)
		avatar := resolveURL(baseURL, s.Find("img.avatar-normal, img").First().AttrOr("src", ""))
		timeEl := s.Find("time").First()
		createdAt := strings.TrimSpace(timeEl.AttrOr("title", timeEl.AttrOr("datetime", timeEl.Text())))

		floor := floorSeed + idx + 1
		if floorText := strings.TrimSpace(s.Find(".floor-link, .floor").First().Text()); floorText != "" {
			if m := reFloorNum.FindStringSubmatch(floorText); len(m) > 1 {
				if parsed, err := strconv.Atoi(m[1]); err == nil && parsed > 0 {
					floor = parsed
				}
			}
		}

		commentID, _ := strconv.ParseInt(strings.TrimSpace(s.AttrOr("data-comment-id", "")), 10, 64)
		var fm FloorScriptMeta
		var hasFM bool
		if commentID > 0 && len(scriptMeta.ByCommentID) > 0 {
			fm, hasFM = scriptMeta.ByCommentID[commentID]
		}
		if !hasFM && len(scriptMeta.ByFloor) > 0 {
			fm, hasFM = scriptMeta.ByFloor[floor]
			if hasFM && commentID == 0 {
				commentID = fm.CommentID
			}
		}
		if createdAt == "" && fm.CreatedAt != "" {
			createdAt = fm.CreatedAt
		}

		id := s.AttrOr("id", fmt.Sprintf("floor-%d", floor))
		if commentID > 0 && s.Find(".hot-badge").Length() > 0 {
			id = fmt.Sprintf("hot-%d", commentID)
		}
		hasOPBadge := s.Find(".op-badge, .is-op, .is-poster, [title*='楼主']").Length() > 0
		isOP := hasOPBadge || fm.IsOP || (opUID > 0 && uid == opUID) || (opAuthor != "" && opAuthor != "坛友" && author == opAuthor)
		isHot := s.Find(".hot-badge").Length() > 0 || fm.IsHot
		comments = append(comments, CommentItem{
			ID:           id,
			CommentID:    commentID,
			Floor:        floor,
			Author:       author,
			AuthorUID:    uid,
			AuthorAvatar: avatar,
			IsOP:         isOP,
			IsMe:         fm.IsMe,
			IsHot:        isHot,
			Markdown:     fm.Markdown,
			ContentHTML:  strings.TrimSpace(bodyHTML),
			CreatedAt:    createdAt,
			EditedAt:     fm.EditedAt,
			UpvoteCount:  fm.UpvoteCount,
			LikeCount:    fm.LikeCount,
			DislikeCount: fm.DislikeCount,
			Upvoted:      fm.Upvoted,
			Liked:        fm.Liked,
			Disliked:     fm.Disliked,
		})
	})
	return comments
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

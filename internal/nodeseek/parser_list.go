package nodeseek

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	reSpaceUID  = regexp.MustCompile(`/space/(\d+)`)
	reCatSlug   = regexp.MustCompile(`/categories/([a-zA-Z0-9_-]+)`)
	reIntNumber = regexp.MustCompile(`\d+`)
)

// ParseFeedHTML extracts PostSummary entries from a NodeSeek SSR list page.
func ParseFeedHTML(raw []byte, baseURL, defaultCategory string) ([]PostSummary, bool, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(raw))
	if err != nil {
		return nil, false, err
	}

	items := make([]PostSummary, 0, 32)
	doc.Find(".post-list-item, ul.post-list > li").Each(func(_ int, s *goquery.Selection) {
		titleLink := s.Find(".post-title a, a[href*='/post-']").First()
		href, _ := titleLink.Attr("href")
		id := extractPostID(href)
		if id == 0 {
			return
		}
		title := strings.TrimSpace(titleLink.Text())
		if title == "" {
			return
		}

		author, uid := extractAuthor(s)
		avatar := resolveURL(baseURL, s.Find("img.avatar-normal, .avatar img, img").First().AttrOr("src", ""))

		catSlug := defaultCategory
		if catHref, ok := s.Find(".post-category, a[href*='/categories/']").First().Attr("href"); ok {
			if m := reCatSlug.FindStringSubmatch(catHref); len(m) > 1 {
				catSlug = NormalizeCategory(m[1])
			}
		} else if catText := strings.TrimSpace(s.Find(".post-category").First().Text()); catText != "" {
			catSlug = NormalizeCategory(catText)
		}

		views := extractCount(s.Find(".info-views-count, .views-count").First().Text())
		replies := extractCount(s.Find(".info-comments-count, .comments-count").First().Text())
		timeEl := s.Find("time").First()
		published := strings.TrimSpace(timeEl.AttrOr("title", timeEl.AttrOr("datetime", timeEl.Text())))

		isPinned := s.Find(".sticky, .pinned, .pined, use[href='#pin'], [title*='置顶']").Length() > 0
		isFeatured := s.Find(".featured, .digest, [title*='加精']").Length() > 0
		isReadOnly := s.Find(".read-only, .nsk-badge.read-only").Length() > 0
		rank := extractPostRank(s.Find(".post-title").First())
		if rank == 0 {
			rank = extractPostRank(s)
		}

		items = append(items, PostSummary{
			ID:           id,
			Title:        title,
			Category:     catSlug,
			CategoryName: CategoryName(catSlug),
			Author:       author,
			AuthorUID:    uid,
			AuthorAvatar: avatar,
			Views:        views,
			Replies:      replies,
			Rank:         rank,
			IsPinned:     isPinned,
			IsFeatured:   isFeatured,
			IsReadOnly:   isReadOnly,
			PublishedAt:  published,
			URL:          resolveURL(baseURL, href),
			Source:       "web",
		})
	})

	hasMore := doc.Find(".pager-next:not(.disabled), a[rel='next'], .nsk-pager a").Length() > 0
	return items, hasMore, nil
}

func extractAuthor(s *goquery.Selection) (string, int64) {
	var uid int64
	for _, selector := range []string{".info-author a", ".author-name", "a[href*='/space/']"} {
		var name string
		s.Find(selector).EachWithBreak(func(_ int, link *goquery.Selection) bool {
			if uid == 0 {
				uid = extractSpaceUID(link.AttrOr("href", ""))
			}
			if t := strings.TrimSpace(link.Text()); t != "" {
				name = t
				if u := extractSpaceUID(link.AttrOr("href", "")); u > 0 {
					uid = u
				}
				return false
			}
			return true
		})
		if name != "" {
			return name, uid
		}
	}
	return "坛友", uid
}

func extractSpaceUID(href string) int64 {
	m := reSpaceUID.FindStringSubmatch(href)
	if len(m) < 2 {
		return 0
	}
	v, _ := strconv.ParseInt(m[1], 10, 64)
	return v
}

func extractCount(text string) int {
	m := reIntNumber.FindString(strings.ReplaceAll(text, ",", ""))
	if m == "" {
		return 0
	}
	n, _ := strconv.Atoi(m)
	return n
}

func extractPostRank(sel *goquery.Selection) int {
	if sel == nil || sel.Length() == 0 {
		return 0
	}
	rank := 0
	sel.Find("use[href='#lock'], use[xlink\\:href='#lock']").EachWithBreak(func(_ int, u *goquery.Selection) bool {
		holder := u.Closest("span, div, a")
		if holder.Length() == 0 {
			holder = u.Parent()
		}
		txt := strings.TrimSpace(holder.Text())
		if strings.Contains(txt, "私有") {
			rank = 255
			return false
		}
		if n := extractCount(txt); n > 0 {
			rank = n
			return false
		}
		return true
	})
	if rank > 0 {
		return rank
	}
	if rawAttr, ok := sel.Find("[data-rank]").First().Attr("data-rank"); ok {
		if n := extractCount(rawAttr); n > 0 {
			return n
		}
	}
	if badgeTxt := strings.TrimSpace(sel.Find(".post-rank, .access-limit, [title*='阅读权限']").First().Text()); badgeTxt != "" {
		if strings.Contains(badgeTxt, "私有") {
			return 255
		}
		return extractCount(badgeTxt)
	}
	return 0
}

func resolveURL(baseURL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	if strings.HasPrefix(raw, "/") {
		return baseURL + raw
	}
	return baseURL + "/" + raw
}

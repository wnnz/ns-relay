package nodeseek

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Search queries NodeSeek posts by keyword with optional category filtering.
func (c *Client) Search(ctx context.Context, query, category string, page int) (FeedResult, error) {
	q := strings.TrimSpace(query)
	cat := NormalizeCategory(category)
	if q == "" {
		return FeedResult{Category: cat, Page: 1, Source: "web", Items: []PostSummary{}}, nil
	}
	if page < 1 {
		page = 1
	}

	cacheKey := fmt.Sprintf("search:%s:%d:%s", cat, page, strings.ToLower(q))
	v, err := c.cache.Do(cacheKey, 30*time.Second, func() (any, error) {
		return c.searchUncached(ctx, q, cat, page)
	})
	if err != nil {
		return FeedResult{}, err
	}
	res := v.(FeedResult)
	c.rememberPostSummaries(res.Items)
	return res, nil
}

func (c *Client) searchUncached(ctx context.Context, q, cat string, page int) (FeedResult, error) {
	target := fmt.Sprintf("%s/search?q=%s&page=%d", c.baseURL, url.QueryEscape(q), page)
	if cat != "all" {
		target += "&category=" + url.QueryEscape(cat)
	}
	body, _, status, err := c.doRequest(ctx, http.MethodGet, target, nil, map[string]string{
		"Accept": "text/html,application/xhtml+xml,*/*;q=0.8",
	}, false)
	if err == nil && status < 400 {
		items, hasMore, parseErr := ParseFeedHTML(body, c.baseURL, cat)
		if parseErr == nil {
			filtered := filterByCategory(items, cat)
			isSearchDoc := bytes.Contains(body, []byte("post-list")) || bytes.Contains(body, []byte("nsk-body"))
			if len(filtered) > 0 || (len(items) == 0 && (isSearchDoc || page > 1)) {
				// NodeSeek /search renders 50 items per full page and keeps pager-next even past the final page.
				nextAvailable := hasMore && len(items) > 0 && hasNextPageLink(body, page)
				return FeedResult{
					Category: cat,
					Page:     page,
					HasMore:  nextAvailable,
					Source:   "web",
					Items:    filtered,
				}, nil
			}
		}
	}
	if page > 1 {
		return FeedResult{
			Category: cat,
			Page:     page,
			HasMore:  false,
			Source:   "web",
			Items:    []PostSummary{},
		}, nil
	}

	// Scan recent category pages (cached) so category-scoped search works reliably even if upstream /search ignores category.
	if cat != "all" {
		if matched := c.searchCategoryPages(ctx, q, cat); len(matched) > 0 {
			return FeedResult{
				Category: cat,
				Page:     1,
				HasMore:  false,
				Source:   "web",
				Notice:   fmt.Sprintf("已从「%s」板块近期主题中匹配到 %d 条结果", CategoryName(cat), len(matched)),
				Items:    matched,
			}, nil
		}
	}

	// Final fallback: filter official RSS stream by keyword and category.
	rssItems, _, rssErr := c.FetchRSS(ctx)
	if rssErr != nil {
		if err != nil {
			return FeedResult{}, err
		}
		return FeedResult{}, rssErr
	}
	matched := filterSearchItems(rssItems, q, cat)
	return FeedResult{
		Category:     cat,
		Page:         1,
		HasMore:      false,
		Source:       "rss",
		FallbackUsed: true,
		Notice:       "当前展示来自官方 RSS 实时流中的关键词匹配结果",
		Items:        matched,
	}, nil
}

func (c *Client) searchCategoryPages(ctx context.Context, query, cat string) []PostSummary {
	seen := make(map[int64]bool)
	out := make([]PostSummary, 0)
	for p := 1; p <= 3; p++ {
		res, err := c.FetchFeed(ctx, cat, p, "web")
		if err != nil || len(res.Items) == 0 {
			break
		}
		for _, it := range filterSearchItems(res.Items, query, cat) {
			if !seen[it.ID] {
				seen[it.ID] = true
				out = append(out, it)
			}
		}
		if !res.HasMore {
			break
		}
	}
	return out
}

func filterByCategory(items []PostSummary, cat string) []PostSummary {
	if cat == "all" {
		return items
	}
	out := make([]PostSummary, 0, len(items))
	for _, it := range items {
		if it.Category == cat {
			out = append(out, it)
		}
	}
	return out
}

func filterSearchItems(items []PostSummary, query, cat string) []PostSummary {
	lowerQ := strings.ToLower(strings.TrimSpace(query))
	out := make([]PostSummary, 0)
	for _, it := range items {
		if cat != "all" && it.Category != cat {
			continue
		}
		if strings.Contains(strings.ToLower(it.Title), lowerQ) ||
			strings.Contains(strings.ToLower(it.Summary), lowerQ) ||
			strings.Contains(strings.ToLower(it.Author), lowerQ) {
			out = append(out, it)
		}
	}
	return out
}

func hasNextPageLink(raw []byte, currentPage int) bool {
	if bytes.Contains(raw, []byte("pager-next")) || bytes.Contains(raw, []byte(`rel="next"`)) || bytes.Contains(raw, []byte(`rel='next'`)) {
		return true
	}
	nextMarker := fmt.Sprintf("page=%d", currentPage+1)
	return bytes.Contains(raw, []byte(nextMarker))
}

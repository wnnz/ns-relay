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

// SearchQuery defines structured parameters for searching NodeSeek posts.
type SearchQuery struct {
	Query    string
	Category string
	Page     int
	Force    bool
}

// Search queries NodeSeek posts by keyword with optional category filtering.
func (c *Client) Search(ctx context.Context, query, category string, page int) (FeedResult, error) {
	return c.SearchWithOptions(ctx, SearchQuery{
		Query:    query,
		Category: category,
		Page:     page,
	})
}

// SearchWithOptions queries NodeSeek posts by keyword and optionally bypasses the local search TTL cache.
func (c *Client) SearchWithOptions(ctx context.Context, opts SearchQuery) (FeedResult, error) {
	q := strings.TrimSpace(opts.Query)
	cat := NormalizeCategory(opts.Category)
	if q == "" {
		return FeedResult{Category: cat, Page: 1, Source: "web", Items: []PostSummary{}}, nil
	}
	page := opts.Page
	if page < 1 {
		page = 1
	}

	cacheKey := fmt.Sprintf("search:%s:%d:%s", cat, page, strings.ToLower(q))
	if opts.Force {
		c.cache.Delete(cacheKey)
	}
	v, err := c.cache.Do(cacheKey, 30*time.Second, func() (any, error) {
		return c.searchUncached(ctx, q, cat, page)
	})
	if err != nil {
		return FeedResult{}, err
	}
	res := v.(FeedResult)
	if res.FallbackUsed || res.Notice != "" {
		// Never poison the cache with transient degraded/fallback search results.
		c.cache.Delete(cacheKey)
	}
	c.rememberPostSummaries(res.Items)
	return res, nil
}

func (c *Client) searchUncached(ctx context.Context, q, cat string, page int) (FeedResult, error) {
	target := fmt.Sprintf("%s/search?q=%s&page=%d", c.baseURL, url.QueryEscape(q), page)
	if cat != "all" {
		target += "&category=" + url.QueryEscape(cat)
	}
	body, status, err := c.doSearchHTTP(ctx, target)
	if err == nil && status < 400 {
		items, hasMore, parseErr := ParseFeedHTML(body, c.baseURL, cat)
		if parseErr == nil {
			filtered := filterByCategory(items, cat)
			isSearchDoc := bytes.Contains(body, []byte("post-list")) || bytes.Contains(body, []byte("nsk-body"))
			if len(filtered) > 0 || isSearchDoc || page > 1 {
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

	// Degraded fallback when upstream /search is blocked or unreachable: scan recent category pages.
	if cat != "all" {
		if matched := c.searchCategoryPages(ctx, q, cat); len(matched) > 0 {
			return FeedResult{
				Category:     cat,
				Page:         1,
				HasMore:      false,
				Source:       "web",
				FallbackUsed: true,
				Notice:       fmt.Sprintf("已从「%s」板块近期主题中匹配到 %d 条结果", CategoryName(cat), len(matched)),
				Items:        matched,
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

// doSearchHTTP paces upstream /search requests against NodeSeek's 2-second per-account cooldown
// without holding searchMu across slow network I/O, and retries on HTTP 429.
func (c *Client) doSearchHTTP(ctx context.Context, target string) ([]byte, int, error) {
	retryWait := c.searchRetryWait
	if retryWait <= 0 {
		retryWait = 2250 * time.Millisecond
	}
	headers := map[string]string{
		"Accept": "text/html,application/xhtml+xml,*/*;q=0.8",
	}

	var (
		body   []byte
		status int
		err    error
	)
	for attempt := 0; attempt < 3; attempt++ {
		if err = c.reserveSearchSlot(ctx, c.searchCooldown); err != nil {
			return nil, 0, err
		}
		body, _, status, err = c.doRequest(ctx, upstreamRequest{
			method:  http.MethodGet,
			url:     target,
			headers: headers,
		})
		if err == nil && status == http.StatusTooManyRequests && attempt < 2 {
			c.bumpSearchCooldown(retryWait)
			if sleepErr := sleepWithContext(ctx, retryWait); sleepErr != nil {
				return body, status, sleepErr
			}
			continue
		}
		return body, status, err
	}
	return body, status, err
}

func (c *Client) reserveSearchSlot(ctx context.Context, gap time.Duration) error {
	if gap <= 0 {
		return nil
	}
	c.searchMu.Lock()
	now := time.Now()
	slot := now
	if c.nextSearchAt.After(now) {
		slot = c.nextSearchAt
	}
	c.nextSearchAt = slot.Add(gap)
	c.searchMu.Unlock()

	if wait := time.Until(slot); wait > 0 {
		return sleepWithContext(ctx, wait)
	}
	return nil
}

func (c *Client) bumpSearchCooldown(wait time.Duration) {
	if wait <= 0 {
		return
	}
	c.searchMu.Lock()
	target := time.Now().Add(wait)
	if target.After(c.nextSearchAt) {
		c.nextSearchAt = target
	}
	c.searchMu.Unlock()
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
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

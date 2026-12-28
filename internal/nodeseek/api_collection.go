package nodeseek

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// FetchCollections retrieves a page of the user's official NodeSeek collections.
func (c *Client) FetchCollections(ctx context.Context, page int) (CollectionResult, error) {
	if page < 1 {
		page = 1
	}
	referer := c.baseURL + "/space/1#collections"
	if acc, err := c.AccountStatus(ctx); err == nil && acc.UID > 0 {
		referer = c.baseURL + "/space/" + strconv.FormatInt(acc.UID, 10) + "#collections"
	}
	target := fmt.Sprintf("%s/api/statistics/list-collection?page=%d", c.baseURL, page)
	body, _, status, err := c.doRequest(ctx, upstreamRequest{
		method: http.MethodGet,
		url:    target,
		headers: map[string]string{
			"Accept":  "application/json, text/plain, */*",
			"Referer": referer,
		},
		requireAuth: true,
	})
	if err != nil {
		return CollectionResult{}, err
	}
	if err := checkNotificationStatus(status); err != nil {
		return CollectionResult{}, err
	}

	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return CollectionResult{Page: page, Source: "nodeseek", Items: []CollectionItem{}}, nil
	}
	if err := checkNotificationJSONError(raw); err != nil {
		return CollectionResult{}, err
	}
	items := parseCollectionItems(raw)
	hasMore := len(items) >= 20
	if nPage := intFromAny(raw["nPage"]); nPage > 0 {
		hasMore = page < nPage
	}
	return CollectionResult{
		Page:    page,
		HasMore: hasMore,
		Source:  "nodeseek",
		Items:   items,
	}, nil
}

// ToggleCollection syncs post favorite/collection state with NodeSeek's official API.
func (c *Client) ToggleCollection(ctx context.Context, postID int64, add bool) error {
	action := "remove"
	if add {
		action = "add"
	}
	res, err := c.postJSON(ctx, "/api/statistics/collection", map[string]any{
		"postId": postID,
		"action": action,
	}, "")
	if err != nil {
		return err
	}
	if err := checkNotificationJSONError(res); err != nil {
		return err
	}
	c.cache.DeletePrefix(fmt.Sprintf("post:%d:", postID))
	return nil
}

func parseCollectionItems(raw map[string]any) []CollectionItem {
	list, _ := raw["collections"].([]any)
	if len(list) == 0 {
		list, _ = raw["data"].([]any)
	}
	out := make([]CollectionItem, 0, len(list))
	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		postID := int64(firstNonZero(intFromAny(m["post_id"]), intFromAny(m["postId"]), intFromAny(m["id"])))
		if postID <= 0 {
			continue
		}
		cat := strings.TrimSpace(stringFromAny(m["category"]))
		out = append(out, CollectionItem{
			PostID:    postID,
			Title:     firstNonEmpty(stringFromAny(m["title"]), fmt.Sprintf("主题 #%d", postID)),
			Rank:      intFromAny(m["rank"]),
			Category:  cat,
			Author:    firstNonEmpty(stringFromAny(m["member_name"]), stringFromAny(m["author"])),
			CreatedAt: firstNonEmpty(stringFromAny(m["created_at"]), stringFromAny(m["updated_at"])),
		})
	}
	return out
}

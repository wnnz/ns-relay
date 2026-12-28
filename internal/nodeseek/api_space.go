package nodeseek

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const userSpacePageSize = 15

// FetchUserDiscussions retrieves a paginated list of threads authored by uid from /api/content/list-discussions.
func (c *Client) FetchUserDiscussions(ctx context.Context, uid int64, page int) (UserDiscussionResult, error) {
	if uid <= 0 {
		return UserDiscussionResult{}, newRejectedError("无效的用户 UID")
	}
	if page < 1 {
		page = 1
	}
	cacheKey := fmt.Sprintf("user:posts:%d:%d", uid, page)
	v, err := c.cache.Do(cacheKey, 25*time.Second, func() (any, error) {
		target := fmt.Sprintf("%s/api/content/list-discussions?uid=%d&page=%d", c.baseURL, uid, page)
		body, _, status, err := c.doRequest(ctx, upstreamRequest{
			method: http.MethodGet,
			url:    target,
			headers: map[string]string{
				"Accept":  "application/json, text/plain, */*",
				"Referer": fmt.Sprintf("%s/space/%d#discussions", c.baseURL, uid),
			},
		})
		if err != nil {
			return nil, err
		}
		if err := checkNotificationStatus(status); err != nil {
			return nil, err
		}
		var raw map[string]any
		if err := json.Unmarshal(body, &raw); err != nil {
			return UserDiscussionResult{UID: uid, Page: page, Items: []UserDiscussionItem{}}, nil
		}
		if err := checkNotificationJSONError(raw); err != nil {
			return nil, err
		}
		items := parseUserDiscussions(raw)
		hasMore := len(items) >= userSpacePageSize
		if nPage := intFromAny(raw["nPage"]); nPage > 0 {
			hasMore = page < nPage
		}
		return UserDiscussionResult{
			UID:     uid,
			Page:    page,
			HasMore: hasMore,
			Items:   items,
		}, nil
	})
	if err != nil {
		return UserDiscussionResult{}, err
	}
	return v.(UserDiscussionResult), nil
}

// FetchUserComments retrieves a paginated list of comments posted by uid from /api/content/list-comments.
func (c *Client) FetchUserComments(ctx context.Context, uid int64, page int) (UserCommentResult, error) {
	if uid <= 0 {
		return UserCommentResult{}, newRejectedError("无效的用户 UID")
	}
	if page < 1 {
		page = 1
	}
	cacheKey := fmt.Sprintf("user:comments:%d:%d", uid, page)
	v, err := c.cache.Do(cacheKey, 25*time.Second, func() (any, error) {
		target := fmt.Sprintf("%s/api/content/list-comments?uid=%d&page=%d", c.baseURL, uid, page)
		body, _, status, err := c.doRequest(ctx, upstreamRequest{
			method: http.MethodGet,
			url:    target,
			headers: map[string]string{
				"Accept":  "application/json, text/plain, */*",
				"Referer": fmt.Sprintf("%s/space/%d#comments", c.baseURL, uid),
			},
		})
		if err != nil {
			return nil, err
		}
		if err := checkNotificationStatus(status); err != nil {
			return nil, err
		}
		var raw map[string]any
		if err := json.Unmarshal(body, &raw); err != nil {
			return UserCommentResult{UID: uid, Page: page, Items: []UserCommentItem{}}, nil
		}
		if err := checkNotificationJSONError(raw); err != nil {
			return nil, err
		}
		items := parseUserComments(raw)
		hasMore := len(items) >= userSpacePageSize
		if nPage := intFromAny(raw["nPage"]); nPage > 0 {
			hasMore = page < nPage
		}
		return UserCommentResult{
			UID:     uid,
			Page:    page,
			HasMore: hasMore,
			Items:   items,
		}, nil
	})
	if err != nil {
		return UserCommentResult{}, err
	}
	return v.(UserCommentResult), nil
}

func parseUserDiscussions(raw map[string]any) []UserDiscussionItem {
	list, _ := raw["discussions"].([]any)
	if len(list) == 0 {
		list, _ = raw["data"].([]any)
	}
	out := make([]UserDiscussionItem, 0, len(list))
	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		postID := int64(firstNonZero(intFromAny(m["post_id"]), intFromAny(m["postId"]), intFromAny(m["id"])))
		if postID <= 0 {
			continue
		}
		rawCat := strings.TrimSpace(stringFromAny(m["category"]))
		cat, catName := "", ""
		if rawCat != "" {
			cat = NormalizeCategory(rawCat)
			catName = CategoryName(cat)
		}
		out = append(out, UserDiscussionItem{
			PostID:       postID,
			Title:        firstNonEmpty(stringFromAny(m["title"]), fmt.Sprintf("主题 #%d", postID)),
			Category:     cat,
			CategoryName: catName,
			Rank:         intFromAny(m["rank"]),
			CreatedAt:    firstNonEmpty(stringFromAny(m["created_at"]), stringFromAny(m["updated_at"])),
		})
	}
	return out
}

func parseUserComments(raw map[string]any) []UserCommentItem {
	list, _ := raw["comments"].([]any)
	if len(list) == 0 {
		list, _ = raw["data"].([]any)
	}
	out := make([]UserCommentItem, 0, len(list))
	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		postID := int64(firstNonZero(intFromAny(m["post_id"]), intFromAny(m["postId"])))
		if postID <= 0 {
			continue
		}
		floor := firstNonZero(intFromAny(m["floor_id"]), intFromAny(m["floor"]))
		commentPage := 1
		if floor > 10 {
			commentPage = (floor-1)/10 + 1
		}
		excerpt := strings.Join(strings.Fields(firstNonEmpty(stringFromAny(m["text"]), stringFromAny(m["content"]))), " ")
		out = append(out, UserCommentItem{
			PostID:    postID,
			PostTitle: firstNonEmpty(stringFromAny(m["title"]), fmt.Sprintf("主题 #%d", postID)),
			Rank:      intFromAny(m["rank"]),
			Floor:     floor,
			Page:      commentPage,
			Excerpt:   excerpt,
			CreatedAt: firstNonEmpty(stringFromAny(m["created_at"]), stringFromAny(m["updated_at"])),
		})
	}
	return out
}

package nodeseek

import (
	"context"
	"fmt"
	"strings"
)

// EditComment updates an existing floor comment authored by the bound NodeSeek account.
func (c *Client) EditComment(ctx context.Context, postID, commentID int64, content string) (map[string]any, error) {
	content = strings.TrimSpace(content)
	if commentID <= 0 {
		return nil, newRejectedError("无效的评论 ID")
	}
	if content == "" {
		return nil, newRejectedError("回复内容不能为空")
	}
	payload := map[string]any{
		"commentId": commentID,
		"content":   content,
		"mode":      "edit-comment",
	}
	referer := "/"
	if postID > 0 {
		referer = fmt.Sprintf("/post-%d-1", postID)
	}
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/content/edit-comment",
		refererPath: referer,
		payload:     payload,
		csrfToken:   generateCSRFToken(16),
	})
	if err != nil {
		return nil, err
	}
	if ok, exists := res["success"].(bool); exists && !ok {
		msg, _ := res["message"].(string)
		if strings.TrimSpace(msg) == "" {
			msg = "编辑回复失败，请确认你是该回复作者且会话有效"
		}
		return nil, newRejectedError(msg)
	}
	if postID > 0 {
		c.cache.DeletePrefix(fmt.Sprintf("post:%d:", postID))
	}
	c.cache.DeletePrefix("user:")
	return res, nil
}

// ReactComment submits a one-way floor reaction to NodeSeek:
//   - "upvote": free thumbs-up (awards stardust to the comment author)
//   - "like":   award chicken leg (加鸡腿, uses daily free quota or 1 coin)
//   - "dislike": thumbs-down / oppose (反对, costs 2 coins)
func (c *Client) ReactComment(ctx context.Context, postID, commentID int64, action string) (CommentReactionResult, error) {
	if commentID <= 0 {
		return CommentReactionResult{}, newRejectedError("无效的评论 ID")
	}
	act := strings.ToLower(strings.TrimSpace(action))
	switch act {
	case "upvote", "like", "dislike":
	default:
		return CommentReactionResult{}, newRejectedError("不支持的互动类型")
	}

	referer := "/"
	if postID > 0 {
		referer = fmt.Sprintf("/post-%d-1", postID)
	}
	payload := map[string]any{
		"commentId": commentID,
		"action":    "add",
	}
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/statistics/" + act,
		refererPath: referer,
		payload:     payload,
		csrfToken:   generateCSRFToken(16),
	})
	if err != nil {
		return CommentReactionResult{}, err
	}
	if ok, exists := res["success"].(bool); !exists || !ok {
		msg, _ := res["message"].(string)
		if strings.TrimSpace(msg) == "" {
			msg = "互动操作未成功"
		}
		return CommentReactionResult{}, newRejectedError(msg)
	}

	current := -1
	if _, hasCurrent := res["current"]; hasCurrent {
		current = int(int64FromAnyLoose(res["current"]))
	}
	coin := int(int64FromAnyLoose(res["coin"]))
	if coin > 0 {
		c.syncAccountCoin(ctx, coin, 0)
		c.cache.DeletePrefix("user:")
	}
	if postID > 0 {
		c.cache.DeletePrefix(fmt.Sprintf("post:%d:", postID))
	}
	msg, _ := res["message"].(string)
	return CommentReactionResult{
		Action:  act,
		Current: current,
		Coin:    coin,
		Message: msg,
	}, nil
}

// CommentPinRequest represents a pin/unpin request on a floor comment by the thread OP.
type CommentPinRequest struct {
	Pinned bool `json:"pinned"`
}

// CommentPinResult captures the updated pinned state returned from NodeSeek.
type CommentPinResult struct {
	Pinned  bool   `json:"pinned"`
	Message string `json:"message,omitempty"`
}

// PinComment pins ("add", costs 5 coins) or unpins ("remove") a floor comment on an own thread.
func (c *Client) PinComment(ctx context.Context, postID, commentID int64, pin bool) (CommentPinResult, error) {
	if commentID <= 0 {
		return CommentPinResult{}, newRejectedError("无效的评论 ID")
	}
	action := "add"
	if !pin {
		action = "remove"
	}
	referer := "/"
	if postID > 0 {
		referer = fmt.Sprintf("/post-%d-1", postID)
	}
	payload := map[string]any{
		"commentId": commentID,
		"action":    action,
	}
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/content/pin-comment",
		refererPath: referer,
		payload:     payload,
		csrfToken:   generateCSRFToken(16),
	})
	if err != nil {
		return CommentPinResult{}, err
	}
	if ok, exists := res["success"].(bool); !exists || !ok {
		msg, _ := res["message"].(string)
		if strings.TrimSpace(msg) == "" {
			msg = "置顶评论操作未成功，请确认你是该帖楼主且鸡腿充足"
		}
		return CommentPinResult{}, newRejectedError(msg)
	}
	msg, _ := res["message"].(string)
	pinned := pin
	if msg == "added" {
		pinned = true
	} else if msg == "removed" {
		pinned = false
	}
	if postID > 0 {
		c.cache.DeletePrefix(fmt.Sprintf("post:%d:", postID))
	}
	return CommentPinResult{
		Pinned:  pinned,
		Message: msg,
	}, nil
}

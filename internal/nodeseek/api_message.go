package nodeseek

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// FetchMessageThread loads the 1-on-1 private message conversation with peerUID and marks unread messages viewed.
func (c *Client) FetchMessageThread(ctx context.Context, peerUID int64) (DirectMessageThread, error) {
	if peerUID <= 0 {
		return DirectMessageThread{}, newRejectedError("无效的用户 UID")
	}
	target := fmt.Sprintf("%s/api/notification/message/with/%d", c.baseURL, peerUID)
	referer := fmt.Sprintf("%s/notification#/message?to=%d", c.baseURL, peerUID)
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
		return DirectMessageThread{}, err
	}
	if err := checkNotificationStatus(status); err != nil {
		return DirectMessageThread{}, err
	}

	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return DirectMessageThread{
			PeerUID:    peerUID,
			PeerAvatar: c.baseURL + "/avatar/" + strconv.FormatInt(peerUID, 10) + ".png",
			Messages:   []DirectMessageItem{},
		}, nil
	}
	if err := checkNotificationJSONError(raw); err != nil {
		return DirectMessageThread{}, err
	}

	var meUID int64
	var meName string
	if acc, accErr := c.AccountStatus(ctx); accErr == nil {
		meUID = acc.UID
		meName = acc.Username
	}
	thread, unreadIDs := parseMessageThread(raw, peerUID, meUID, meName, c.baseURL)
	if len(unreadIDs) > 0 {
		if markErr := c.MarkNotificationsRead(ctx, "message", unreadIDs, false); markErr != nil {
			log.Printf("mark message thread read failed (peer=%d): %v", peerUID, markErr)
		}
	}
	return thread, nil
}

// SendDirectMessage sends a 1-on-1 private message to peerUID via NodeSeek's official message endpoint.
func (c *Client) SendDirectMessage(ctx context.Context, peerUID int64, content string, markdown bool) error {
	content = strings.TrimSpace(content)
	if peerUID <= 0 {
		return newRejectedError("无效的收件人 UID")
	}
	if content == "" {
		return newRejectedError("私信内容不能为空")
	}
	referer := fmt.Sprintf("/notification#/message?to=%d", peerUID)
	res, err := c.postJSONReq(ctx, jsonPostRequest{
		path:        "/api/notification/message/send",
		refererPath: referer,
		payload: map[string]any{
			"receiverUid": peerUID,
			"content":     content,
			"markdown":    markdown,
		},
		csrfToken: generateCSRFToken(16),
	})
	if err != nil {
		return err
	}
	return checkNotificationJSONError(res)
}

func parseMessageThread(raw map[string]any, peerUID, meUID int64, meName, baseURL string) (DirectMessageThread, []int64) {
	peerName := fmt.Sprintf("UID %d", peerUID)
	if talkTo, ok := raw["talkTo"].(map[string]any); ok {
		if id := int64(firstNonZero(intFromAny(talkTo["member_id"]), intFromAny(talkTo["uid"]))); id > 0 {
			peerUID = id
		}
		if name := firstNonEmpty(stringFromAny(talkTo["member_name"]), stringFromAny(talkTo["username"])); name != "" {
			peerName = name
		}
	}
	peerAvatar := baseURL + "/avatar/" + strconv.FormatInt(peerUID, 10) + ".png"

	list, _ := raw["msgArray"].([]any)
	if len(list) == 0 {
		list, _ = raw["data"].([]any)
	}
	msgs := make([]DirectMessageItem, 0, len(list))
	unreadIDs := make([]int64, 0)

	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		id := int64(intFromAny(m["id"]))
		senderID := int64(intFromAny(m["sender_id"]))
		receiverID := int64(intFromAny(m["receiver_id"]))
		fromMe := (meUID > 0 && senderID == meUID) || (senderID > 0 && senderID != peerUID)
		senderName := peerName
		if fromMe {
			senderName = firstNonEmpty(meName, "我")
		}
		avatar := ""
		if senderID > 0 {
			avatar = baseURL + "/avatar/" + strconv.FormatInt(senderID, 10) + ".png"
		}
		viewed := boolFromAny(m["viewed"])
		if !viewed && !fromMe && id > 0 && (meUID == 0 || receiverID == meUID || receiverID == 0) {
			unreadIDs = append(unreadIDs, id)
		}
		msgs = append(msgs, DirectMessageItem{
			ID:         id,
			SenderID:   senderID,
			SenderName: senderName,
			Avatar:     avatar,
			FromMe:     fromMe,
			Content:    stringFromAny(m["content"]),
			IsMarkdown: boolFromAny(m["is_markdown"]),
			Viewed:     viewed || fromMe,
			CreatedAt:  stringFromAny(m["created_at"]),
		})
	}

	sort.SliceStable(msgs, func(i, j int) bool {
		if msgs[i].ID > 0 && msgs[j].ID > 0 && msgs[i].ID != msgs[j].ID {
			return msgs[i].ID < msgs[j].ID
		}
		return msgs[i].CreatedAt < msgs[j].CreatedAt
	})

	return DirectMessageThread{
		PeerUID:    peerUID,
		PeerName:   peerName,
		PeerAvatar: peerAvatar,
		Messages:   msgs,
	}, unreadIDs
}

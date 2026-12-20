package nodeseek

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func parseUnreadCounts(raw map[string]any) NotificationCounts {
	var counts NotificationCounts
	u := raw["unreadCount"]
	if m, ok := u.(map[string]any); ok {
		counts.Reply = intFromAny(m["reply"])
		counts.At = firstNonZero(intFromAny(m["atMe"]), intFromAny(m["at"]))
		counts.Message = intFromAny(m["message"])
		sum := counts.Reply + counts.At + counts.Message
		allVal := intFromAny(m["all"])
		if allVal > sum {
			counts.Total = allVal
		} else {
			counts.Total = sum
		}
		return counts
	}
	counts.Total = intFromAny(u)
	return counts
}

func parseNotificationItems(raw map[string]any, kind, baseURL string) []NotificationItem {
	list, _ := raw["data"].([]any)
	if len(list) == 0 {
		list, _ = raw["list"].([]any)
	}
	out := make([]NotificationItem, 0, len(list))
	for i, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		rawID := int64(intFromAny(m["id"]))
		actor := firstNonEmpty(
			stringFromAny(m["commenter_name"]),
			stringFromAny(m["from_member_name"]),
			stringFromAny(m["sender_name"]),
			stringFromAny(m["sender"]),
		)
		actorUID := int64(firstNonZero(
			intFromAny(m["commenter_id"]),
			intFromAny(m["from_member_id"]),
			intFromAny(m["sender_id"]),
		))
		postID := int64(intFromAny(m["post_id"]))
		floor := firstNonZero(intFromAny(m["floor_id"]), intFromAny(m["floor"]))
		page := 1
		if floor > 0 {
			page = (floor-1)/10 + 1
		}
		title := firstNonEmpty(stringFromAny(m["title"]), stringFromAny(m["post_title"]))
		excerpt := summarizeHTML(firstNonEmpty(stringFromAny(m["content"]), stringFromAny(m["message"])), 160)
		readVal := boolFromAny(m["viewed"]) || boolFromAny(m["read"])
		avatar := ""
		if actorUID > 0 {
			avatar = baseURL + "/avatar/" + strconv.FormatInt(actorUID, 10) + ".png"
		}
		idStr := fmt.Sprintf("%s-%d", kind, i+1)
		if rawID > 0 {
			idStr = fmt.Sprintf("%s-%d", kind, rawID)
		}
		out = append(out, NotificationItem{
			ID:          idStr,
			RawID:       rawID,
			Type:        kind,
			Actor:       actor,
			ActorUID:    actorUID,
			ActorAvatar: avatar,
			PostID:      postID,
			Floor:       floor,
			Page:        page,
			PostTitle:   title,
			Excerpt:     excerpt,
			Read:        readVal,
			CreatedAt:   stringFromAny(m["created_at"]),
		})
	}
	return out
}

func parseMessageItems(raw map[string]any, meUID int64, baseURL string) []NotificationItem {
	list, _ := raw["msgArray"].([]any)
	if len(list) == 0 {
		list, _ = raw["data"].([]any)
	}
	seenPeer := make(map[int64]bool, len(list))
	out := make([]NotificationItem, 0, len(list))
	for i, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		senderID := int64(intFromAny(m["sender_id"]))
		receiverID := int64(intFromAny(m["receiver_id"]))
		senderName := stringFromAny(m["sender_name"])
		receiverName := stringFromAny(m["receiver_name"])

		peerUID := senderID
		peerName := senderName
		isFromMe := meUID > 0 && senderID == meUID
		if isFromMe && receiverID > 0 {
			peerUID = receiverID
			peerName = firstNonEmpty(receiverName, senderName)
		}
		if peerUID > 0 {
			if seenPeer[peerUID] {
				continue
			}
			seenPeer[peerUID] = true
		}
		rawID := int64(firstNonZero(intFromAny(m["max_id"]), intFromAny(m["id"])))
		readVal := isFromMe || boolFromAny(m["viewed"]) || boolFromAny(m["read"])
		avatar := ""
		if peerUID > 0 {
			avatar = baseURL + "/avatar/" + strconv.FormatInt(peerUID, 10) + ".png"
		}
		idStr := fmt.Sprintf("message-%d", i+1)
		if rawID > 0 {
			idStr = fmt.Sprintf("message-%d", rawID)
		}
		out = append(out, NotificationItem{
			ID:          idStr,
			RawID:       rawID,
			Type:        "message",
			Actor:       firstNonEmpty(peerName, "私信会话"),
			ActorUID:    peerUID,
			ActorAvatar: avatar,
			Excerpt:     summarizeHTML(stringFromAny(m["content"]), 180),
			Read:        readVal,
			CreatedAt:   stringFromAny(m["created_at"]),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out
}

func stringFromAny(v any) string {
	s, _ := v.(string)
	return s
}

func boolFromAny(v any) bool {
	switch b := v.(type) {
	case bool:
		return b
	case float64:
		return b != 0
	case int:
		return b != 0
	default:
		return false
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func firstNonZero(vals ...int) int {
	for _, v := range vals {
		if v != 0 {
			return v
		}
	}
	return 0
}

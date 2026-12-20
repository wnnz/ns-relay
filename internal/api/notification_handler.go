package api

import (
	"net/http"

	"github.com/wnnz/ns-relay/internal/nodeseek"
)

type notificationHandler struct {
	ns *nodeseek.Client
}

func (h *notificationHandler) list(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	res, err := h.ns.FetchNotifications(r.Context(), kind)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *notificationHandler) unread(w http.ResponseWriter, r *http.Request) {
	counts, err := h.ns.FetchUnreadCounts(r.Context())
	if err != nil {
		writeJSON(w, http.StatusOK, nodeseek.NotificationCounts{})
		return
	}
	writeJSON(w, http.StatusOK, counts)
}

func (h *notificationHandler) markRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string  `json:"kind"`
		IDs  []int64 `json:"ids"`
		All  bool    `json:"all"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "请求体格式无效")
		return
	}
	if err := h.ns.MarkNotificationsRead(r.Context(), req.Kind, req.IDs, req.All); err != nil {
		writeUpstreamError(w, err)
		return
	}
	counts, _ := h.ns.FetchUnreadCounts(r.Context())
	writeJSON(w, http.StatusOK, counts)
}

package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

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

func (h *notificationHandler) messageThread(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(chi.URLParam(r, "uid"), 10, 64)
	if err != nil || uid <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_UID", "无效的用户 UID")
		return
	}
	thread, err := h.ns.FetchMessageThread(r.Context(), uid)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, thread)
}

func (h *notificationHandler) sendMessage(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(chi.URLParam(r, "uid"), 10, 64)
	if err != nil || uid <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_UID", "无效的用户 UID")
		return
	}
	var req struct {
		Content  string `json:"content"`
		Markdown bool   `json:"markdown"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "请求体格式无效")
		return
	}
	if err := h.ns.SendDirectMessage(r.Context(), uid, req.Content, req.Markdown); err != nil {
		writeUpstreamError(w, err)
		return
	}
	thread, err := h.ns.FetchMessageThread(r.Context(), uid)
	if err != nil {
		writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
		return
	}
	writeJSON(w, http.StatusCreated, thread)
}

package api

import (
	"net/http"

	"github.com/wnnz/ns-relay/internal/webpush"
)

type webPushHandler struct {
	svc *webpush.Service
}

func (h *webPushHandler) status(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WEBPUSH_STATUS_FAILED", "读取浏览器推送状态失败")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *webPushHandler) subscribe(w http.ResponseWriter, r *http.Request) {
	var body webpush.SubscribeInput
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "订阅请求格式无效")
		return
	}
	st, err := h.svc.Subscribe(r.Context(), body, r.UserAgent())
	if err != nil {
		writeError(w, http.StatusBadRequest, "WEBPUSH_SUBSCRIBE_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *webPushHandler) unsubscribe(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Endpoint string `json:"endpoint"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "取消订阅请求格式无效")
		return
	}
	st, err := h.svc.Unsubscribe(r.Context(), body.Endpoint)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WEBPUSH_UNSUBSCRIBE_FAILED", "取消浏览器推送失败")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

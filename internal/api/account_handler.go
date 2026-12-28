package api

import (
	"errors"
	"io"
	"net/http"

	"github.com/wnnz/ns-relay/internal/checkin"
	"github.com/wnnz/ns-relay/internal/monitor"
	"github.com/wnnz/ns-relay/internal/nodeseek"
)

type accountHandler struct {
	ns      *nodeseek.Client
	checkin *checkin.Service
	monitor *monitor.Service
}

func (h *accountHandler) status(w http.ResponseWriter, r *http.Request) {
	info, err := h.ns.AccountStatus(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ACCOUNT_STATUS_FAILED", "读取 NodeSeek 账号状态失败")
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (h *accountHandler) importCookie(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Raw       string `json:"raw"`
		UserAgent string `json:"userAgent"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	info, err := h.ns.ImportAndVerifyCredentials(r.Context(), body.Raw, body.UserAgent)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (h *accountHandler) unbind(w http.ResponseWriter, r *http.Request) {
	if err := h.ns.ClearCredentials(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "UNBIND_FAILED", "解绑失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"bound": false})
}

func (h *accountHandler) checkinNow(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Random bool `json:"random"`
	}
	if err := decodeJSON(w, r, &body); err != nil && !errors.Is(err, io.EOF) {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	var (
		res nodeseek.CheckinResult
		err error
	)
	if h.checkin != nil {
		res, err = h.checkin.ManualCheckIn(r.Context(), body.Random)
	} else {
		res, err = h.ns.CheckIn(r.Context(), body.Random)
	}
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *accountHandler) healthCheck(w http.ResponseWriter, r *http.Request) {
	if h.monitor != nil {
		info, err := h.monitor.CheckCookieNow(r.Context())
		if err != nil {
			writeUpstreamError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, info)
		return
	}
	info, _, err := h.ns.CheckSessionHealth(r.Context())
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

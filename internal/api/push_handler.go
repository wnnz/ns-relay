package api

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/wnnz/ns-relay/internal/notify"
)

type pushHandler struct {
	svc *notify.Service
}

func (h *pushHandler) getConfig(w http.ResponseWriter, r *http.Request) {
	h.svc.ObserveBaseURL(r.Context(), detectRequestOrigin(r))
	view, err := h.svc.View(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "PUSH_CONFIG_FAILED", "读取推送配置失败")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *pushHandler) updateConfig(w http.ResponseWriter, r *http.Request) {
	h.svc.ObserveBaseURL(r.Context(), detectRequestOrigin(r))
	var body notify.UpdateInput
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "请求体格式无效")
		return
	}
	view, err := h.svc.Update(r.Context(), body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "PUSH_UPDATE_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *pushHandler) sendTest(w http.ResponseWriter, r *http.Request) {
	h.svc.ObserveBaseURL(r.Context(), detectRequestOrigin(r))
	if err := h.svc.SendTest(r.Context()); err != nil {
		writeError(w, http.StatusBadGateway, "PUSH_TEST_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func detectRequestOrigin(r *http.Request) string {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		if parsed, err := url.Parse(origin); err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != "" {
			return parsed.Scheme + "://" + parsed.Host
		}
	}
	host := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if host != "" {
		host, _, _ = strings.Cut(host, ",")
		host = strings.TrimSpace(host)
	}
	if host == "" {
		host = strings.TrimSpace(r.Host)
	}
	if host == "" || strings.ContainsAny(host, "/ \t\r\n") {
		return ""
	}
	scheme := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if scheme != "" {
		scheme, _, _ = strings.Cut(scheme, ",")
		scheme = strings.ToLower(strings.TrimSpace(scheme))
	}
	if scheme != "http" && scheme != "https" {
		if r.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	return scheme + "://" + host
}

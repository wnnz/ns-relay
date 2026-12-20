package api

import (
	"net/http"

	"github.com/wnnz/ns-relay/internal/notify"
)

type pushHandler struct {
	svc *notify.Service
}

func (h *pushHandler) getConfig(w http.ResponseWriter, r *http.Request) {
	view, err := h.svc.View(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "PUSH_CONFIG_FAILED", "读取推送配置失败")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *pushHandler) updateConfig(w http.ResponseWriter, r *http.Request) {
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
	if err := h.svc.SendTest(r.Context()); err != nil {
		writeError(w, http.StatusBadGateway, "PUSH_TEST_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

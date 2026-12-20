package api

import (
	"net/http"

	"github.com/wnnz/ns-relay/internal/updater"
)

type updateHandler struct {
	svc *updater.Service
}

func (h *updateHandler) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Status(r.Context()))
}

func (h *updateHandler) check(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.CheckNow(r.Context(), true)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPDATE_CHECK_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *updateHandler) saveConfig(w http.ResponseWriter, r *http.Request) {
	var cfg updater.Config
	if err := decodeJSON(r, &cfg); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "请求体格式无效")
		return
	}
	st, err := h.svc.UpdateConfig(r.Context(), cfg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "UPDATE_CONFIG_FAILED", "保存自动更新设置失败")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *updateHandler) apply(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.ApplyNow(r.Context())
	if err != nil {
		writeError(w, http.StatusBadRequest, "UPDATE_APPLY_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

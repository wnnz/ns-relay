package api

import (
	"net/http"

	"github.com/wnnz/ns-relay/internal/checkin"
)

type checkinHandler struct {
	svc *checkin.Service
}

func (h *checkinHandler) state(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "CHECKIN_STATE_FAILED", "读取自动签到配置失败")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *checkinHandler) update(w http.ResponseWriter, r *http.Request) {
	var body checkin.UpdateInput
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "请求体格式无效")
		return
	}
	st, err := h.svc.UpdateConfig(r.Context(), body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_CHECKIN_CONFIG", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

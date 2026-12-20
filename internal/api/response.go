package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/wnnz/ns-relay/internal/nodeseek"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": data,
	})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": apiError{
			Code:    code,
			Message: message,
		},
	})
}

func writeUpstreamError(w http.ResponseWriter, err error) {
	if ue, ok := nodeseek.AsUpstreamError(err); ok {
		writeError(w, ue.HTTPStatus, ue.Code, ue.Message)
		return
	}
	log.Printf("[api] upstream/internal error: %v", err)
	writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "上游或内部服务请求失败，请稍后重试")
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 2<<20))
	return dec.Decode(dst)
}

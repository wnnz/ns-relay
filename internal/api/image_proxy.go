package api

import (
	"errors"
	"io"
	"net/http"

	"github.com/wnnz/ns-relay/internal/nodeimage"
)

func (h *imageHandler) proxy(w http.ResponseWriter, r *http.Request) {
	img, err := nodeimage.FetchProxyImage(r.Context(), r.URL.Query().Get("url"))
	if err != nil {
		var pe *nodeimage.ProxyError
		if errors.As(err, &pe) {
			if pe.Code == "UPSTREAM_STATUS" {
				w.WriteHeader(pe.Status)
				return
			}
			writeError(w, pe.Status, pe.Code, pe.Message)
			return
		}
		writeError(w, http.StatusBadGateway, "IMAGE_PROXY_FAILED", "拉取上游图片失败")
		return
	}
	defer img.Body.Close()

	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, img.Body)
}

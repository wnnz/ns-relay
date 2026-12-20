package api

import (
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/wnnz/ns-relay/internal/nodeimage"
)

type imageHandler struct {
	client *nodeimage.Client
}

func (h *imageHandler) configStatus(w http.ResponseWriter, r *http.Request) {
	st, err := h.client.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "NODEIMAGE_STATUS_FAILED", "读取 NodeImage 配置失败")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *imageHandler) saveConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		APIKey string `json:"apiKey"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "请求体格式无效")
		return
	}
	st, err := h.client.SaveAPIKey(r.Context(), body.APIKey)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_API_KEY", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *imageHandler) deleteConfig(w http.ResponseWriter, r *http.Request) {
	if err := h.client.DeleteAPIKey(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "DELETE_KEY_FAILED", "清除 NodeImage 配置失败")
		return
	}
	writeJSON(w, http.StatusOK, nodeimage.ConfigStatus{Configured: false})
}

func (h *imageHandler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, nodeimage.MaxUploadBytes+1024*1024)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_MULTIPART", "图片表单解析失败或文件超过 20MB")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		file, header, err = r.FormFile("file")
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "MISSING_FILE", "请选择要上传的图片文件")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, nodeimage.MaxUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "READ_FAILED", "读取图片数据失败")
		return
	}

	res, err := h.client.Upload(r.Context(), header.Filename, data)
	if err != nil {
		if errors.Is(err, nodeimage.ErrNotConfigured) {
			writeError(w, http.StatusPreconditionRequired, "NODEIMAGE_NOT_CONFIGURED", err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, "NODEIMAGE_UPLOAD_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *imageHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.client.ListImages(r.Context())
	if err != nil {
		if errors.Is(err, nodeimage.ErrNotConfigured) {
			writeError(w, http.StatusPreconditionRequired, "NODEIMAGE_NOT_CONFIGURED", err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, "NODEIMAGE_LIST_FAILED", err.Error())
		return
	}
	if items == nil {
		items = []nodeimage.ImageItem{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *imageHandler) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "无效的图片 ID")
		return
	}
	if err := h.client.DeleteImage(r.Context(), id); err != nil {
		writeError(w, http.StatusBadGateway, "NODEIMAGE_DELETE_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/wnnz/ns-relay/internal/storage"
)

type muteHandler struct {
	repo storage.ExtrasRepo
}

func (h *muteHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListMuteRules(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "MUTE_LIST_FAILED", "读取屏蔽规则失败")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *muteHandler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind    string `json:"kind"`
		Pattern string `json:"pattern"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	kind := strings.TrimSpace(strings.ToLower(body.Kind))
	pattern := strings.TrimSpace(body.Pattern)
	if (kind != "keyword" && kind != "category" && kind != "author") || pattern == "" {
		writeError(w, http.StatusBadRequest, "INVALID_MUTE_RULE", "屏蔽类型仅支持 keyword / category / author 且内容不能为空")
		return
	}
	existing, err := h.repo.ListMuteRules(r.Context())
	if err == nil && len(existing) >= 200 {
		writeError(w, http.StatusBadRequest, "MUTE_LIMIT_EXCEEDED", "最多支持创建 200 条屏蔽规则")
		return
	}
	item, err := h.repo.CreateMuteRule(r.Context(), kind, pattern)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "MUTE_CREATE_FAILED", "添加屏蔽规则失败")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *muteHandler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "无效的屏蔽规则 ID")
		return
	}
	if err := h.repo.DeleteMuteRule(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "MUTE_DELETE_FAILED", "删除屏蔽规则失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

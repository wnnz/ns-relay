package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/wnnz/ns-relay/internal/monitor"
	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
)

type watchHandler struct {
	repo    storage.ExtrasRepo
	monitor *monitor.Service
}

func (h *watchHandler) listRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.repo.ListWatchRules(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WATCH_LIST_FAILED", "读取监控规则失败")
		return
	}
	writeJSON(w, http.StatusOK, rules)
}

func (h *watchHandler) createRule(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name            string `json:"name"`
		Category        string `json:"category"`
		Keywords        string `json:"keywords"`
		ExcludeKeywords string `json:"excludeKeywords"`
		Enabled         *bool  `json:"enabled"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	kw := strings.TrimSpace(body.Keywords)
	if kw == "" {
		writeError(w, http.StatusBadRequest, "EMPTY_KEYWORDS", "请填写至少一个监控关键词")
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = kw
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	existing, err := h.repo.ListWatchRules(r.Context())
	if err == nil && len(existing) >= 100 {
		writeError(w, http.StatusBadRequest, "WATCH_LIMIT_EXCEEDED", "最多支持创建 100 条监控规则")
		return
	}
	rule, err := h.repo.CreateWatchRule(r.Context(), storage.WatchRule{
		Name:            name,
		Category:        nodeseek.NormalizeCategory(body.Category),
		Keywords:        kw,
		ExcludeKeywords: strings.TrimSpace(body.ExcludeKeywords),
		Enabled:         enabled,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WATCH_CREATE_FAILED", "创建监控规则失败")
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (h *watchHandler) updateRule(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "无效的规则 ID")
		return
	}
	var body struct {
		Name            string `json:"name"`
		Category        string `json:"category"`
		Keywords        string `json:"keywords"`
		ExcludeKeywords string `json:"excludeKeywords"`
		Enabled         bool   `json:"enabled"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	kw := strings.TrimSpace(body.Keywords)
	if kw == "" {
		writeError(w, http.StatusBadRequest, "EMPTY_KEYWORDS", "请填写至少一个监控关键词")
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = kw
	}
	rule, err := h.repo.UpdateWatchRule(r.Context(), storage.WatchRule{
		ID:              id,
		Name:            name,
		Category:        nodeseek.NormalizeCategory(body.Category),
		Keywords:        kw,
		ExcludeKeywords: strings.TrimSpace(body.ExcludeKeywords),
		Enabled:         body.Enabled,
	})
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "WATCH_NOT_FOUND", "监控规则不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "WATCH_UPDATE_FAILED", "更新监控规则失败")
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

func (h *watchHandler) deleteRule(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "无效的规则 ID")
		return
	}
	if err := h.repo.DeleteWatchRule(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "WATCH_DELETE_FAILED", "删除监控规则失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *watchHandler) listHits(w http.ResponseWriter, r *http.Request) {
	hits, err := h.repo.ListWatchHits(r.Context(), 30)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WATCH_HITS_FAILED", "读取命中记录失败")
		return
	}
	writeJSON(w, http.StatusOK, hits)
}

func (h *watchHandler) scanNow(w http.ResponseWriter, r *http.Request) {
	if h.monitor == nil {
		writeJSON(w, http.StatusOK, monitor.ScanSummary{})
		return
	}
	res, err := h.monitor.ScanOnce(r.Context())
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *watchHandler) getOptions(w http.ResponseWriter, r *http.Request) {
	if h.monitor == nil {
		writeJSON(w, http.StatusOK, monitor.Options{})
		return
	}
	writeJSON(w, http.StatusOK, h.monitor.GetOptions(r.Context()))
}

func (h *watchHandler) saveOptions(w http.ResponseWriter, r *http.Request) {
	var body monitor.Options
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	if h.monitor == nil {
		writeJSON(w, http.StatusOK, body)
		return
	}
	saved, err := h.monitor.SaveOptions(r.Context(), body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WATCH_OPTIONS_FAILED", "保存监控选项失败")
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

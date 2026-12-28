package api

import (
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
)

type userHandler struct {
	ns  *nodeseek.Client
	lib storage.LibraryRepo
}

func (h *userHandler) profile(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(chi.URLParam(r, "uid"), 10, 64)
	if err != nil || uid <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_UID", "无效的用户 UID")
		return
	}
	profile, err := h.ns.FetchUserProfile(r.Context(), uid)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (h *userHandler) resolveByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	uid, err := h.ns.ResolveMemberByName(r.Context(), name)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"uid":      uid,
		"username": name,
	})
}

func (h *userHandler) posts(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(chi.URLParam(r, "uid"), 10, 64)
	if err != nil || uid <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_UID", "无效的用户 UID")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	res, err := h.ns.FetchUserDiscussions(r.Context(), uid, page)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *userHandler) comments(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(chi.URLParam(r, "uid"), 10, 64)
	if err != nil || uid <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_UID", "无效的用户 UID")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	res, err := h.ns.FetchUserComments(r.Context(), uid, page)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *userHandler) listBookmarks(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	res, err := h.ns.FetchCollections(r.Context(), page)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *userHandler) deleteBookmark(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	if err := h.ns.ToggleCollection(r.Context(), id, false); err != nil {
		writeUpstreamError(w, err)
		return
	}
	if err := h.lib.DeleteBookmark(r.Context(), id); err != nil {
		log.Printf("[api] delete local bookmark mirror failed (post=%d): %v", id, err)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *userHandler) listHistory(w http.ResponseWriter, r *http.Request) {
	items, err := h.lib.ListHistory(r.Context(), 100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "HISTORY_FAILED", "读取历史记录失败")
		return
	}
	if items == nil {
		items = []storage.ReadHistoryItem{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *userHandler) clearHistory(w http.ResponseWriter, r *http.Request) {
	if err := h.lib.ClearHistory(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "CLEAR_FAILED", "清空历史记录失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

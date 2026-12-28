package api

import (
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
)

type postHandler struct {
	ns  *nodeseek.Client
	lib storage.LibraryRepo
}

func (h *postHandler) detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	detail, _, err := h.ns.FetchPost(r.Context(), id, page)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	if acc, accErr := h.ns.AccountStatus(r.Context()); accErr == nil && acc.Bound && detail.Source == "web" {
		detail.Bookmarked = detail.Collected
	} else if bookmarked, err := h.lib.IsBookmarked(r.Context(), id); err == nil {
		detail.Bookmarked = bookmarked
	}
	if err := h.lib.UpsertHistory(r.Context(), storage.ReadHistoryItem{
		PostID:   detail.ID,
		Title:    detail.Title,
		Category: detail.Category,
		LastPage: detail.Page,
	}); err != nil {
		log.Printf("[api] upsert read history failed (post=%d): %v", detail.ID, err)
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *postHandler) create(w http.ResponseWriter, r *http.Request) {
	var body nodeseek.NewPostRequest
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	res, err := h.ns.CreateDiscussion(r.Context(), body)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *postHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	var body nodeseek.EditPostRequest
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	res, err := h.ns.EditDiscussion(r.Context(), id, body)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *postHandler) comment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	var body nodeseek.NewCommentRequest
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	res, err := h.ns.CreateComment(r.Context(), id, body.Content)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *postHandler) updateComment(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || postID <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	commentID, err := strconv.ParseInt(chi.URLParam(r, "commentId"), 10, 64)
	if err != nil || commentID <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_COMMENT_ID", "无效的评论 ID")
		return
	}
	var body nodeseek.EditCommentRequest
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	res, err := h.ns.EditComment(r.Context(), postID, commentID, body.Content)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *postHandler) reactComment(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || postID <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	commentID, err := strconv.ParseInt(chi.URLParam(r, "commentId"), 10, 64)
	if err != nil || commentID <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_COMMENT_ID", "无效的评论 ID")
		return
	}
	var body nodeseek.CommentReactionRequest
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	res, err := h.ns.ReactComment(r.Context(), postID, commentID, body.Action)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *postHandler) pinComment(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || postID <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	commentID, err := strconv.ParseInt(chi.URLParam(r, "commentId"), 10, 64)
	if err != nil || commentID <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_COMMENT_ID", "无效的评论 ID")
		return
	}
	var body nodeseek.CommentPinRequest
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	res, err := h.ns.PinComment(r.Context(), postID, commentID, body.Pinned)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *postHandler) collect(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_POST_ID", "无效的帖子 ID")
		return
	}
	var body struct {
		Add      bool   `json:"add"`
		SyncNS   bool   `json:"syncNs"`
		Title    string `json:"title"`
		Category string `json:"category"`
		Author   string `json:"author"`
		Summary  string `json:"summary"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}

	if err := h.ns.ToggleCollection(r.Context(), id, body.Add); err != nil {
		writeUpstreamError(w, err)
		return
	}
	if body.Add {
		if err := h.lib.UpsertBookmark(r.Context(), storage.Bookmark{
			PostID:   id,
			Title:    body.Title,
			Category: body.Category,
			Author:   body.Author,
			Summary:  body.Summary,
		}); err != nil {
			log.Printf("[api] upsert local bookmark mirror failed (post=%d): %v", id, err)
		}
	} else {
		if err := h.lib.DeleteBookmark(r.Context(), id); err != nil {
			log.Printf("[api] delete local bookmark mirror failed (post=%d): %v", id, err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"bookmarked": body.Add,
		"synced":     true,
		"syncNote":   "",
	})
}

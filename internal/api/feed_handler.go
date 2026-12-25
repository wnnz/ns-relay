package api

import (
	"net/http"
	"strconv"

	"github.com/wnnz/ns-relay/internal/nodeseek"
)

type feedHandler struct {
	ns *nodeseek.Client
}

func (h *feedHandler) categories(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, nodeseek.Categories())
}

func (h *feedHandler) feed(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cat := q.Get("category")
	source := q.Get("source")
	force := q.Get("force") == "1" || q.Get("force") == "true"
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}

	result, err := h.ns.FetchFeedWithForce(r.Context(), cat, page, source, force)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *feedHandler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	keyword := q.Get("q")
	category := q.Get("category")
	force := q.Get("force") == "1" || q.Get("force") == "true"
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	result, err := h.ns.SearchWithForce(r.Context(), keyword, category, page, force)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

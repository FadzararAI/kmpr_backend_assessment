package app

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	Store           *Store
	Cache           *Cache
	DefaultPageSize int
	MaxPageSize     int
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("POST /articles", s.createArticle)
	mux.HandleFunc("GET /articles", s.listArticles)
	mux.HandleFunc("PATCH /articles/{id}", s.updateArticle)
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) createArticle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AuthorID int64  `json:"author_id"`
		Title    string `json:"title"`
		Body     string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	body.Title = strings.TrimSpace(body.Title)
	body.Body = strings.TrimSpace(body.Body)
	if body.AuthorID <= 0 || body.Title == "" || body.Body == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "author_id, title, and body are required"})
		return
	}

	ok, err := s.Store.AuthorExists(r.Context(), body.AuthorID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "author not found"})
		return
	}

	article, err := s.Store.CreateArticle(r.Context(), body.AuthorID, body.Title, body.Body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}

	s.Cache.ClearArticleLists(r.Context())
	writeJSON(w, http.StatusCreated, article)
}

func (s *Server) updateArticle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var body struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	body.Title = strings.TrimSpace(body.Title)
	body.Body = strings.TrimSpace(body.Body)
	if body.Title == "" || body.Body == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title and body are required"})
		return
	}

	article, err := s.Store.UpdateArticle(r.Context(), id, body.Title, body.Body)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}

	s.Cache.ClearArticleLists(r.Context())
	writeJSON(w, http.StatusOK, article)
}

type cachedList struct {
	Data       []Article `json:"data"`
	NextCursor string    `json:"next_cursor,omitempty"`
}

func (s *Server) listArticles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := strings.TrimSpace(q.Get("query"))
	author := strings.TrimSpace(q.Get("author"))

	limit := s.DefaultPageSize
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be a positive number"})
			return
		}
		limit = n
	}
	if limit > s.MaxPageSize {
		limit = s.MaxPageSize
	}

	cursorRaw := strings.TrimSpace(q.Get("cursor"))
	cursor, err := decodeCursor(cursorRaw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cursor"})
		return
	}

	cacheKey := listCacheKey(query, author, cursorRaw, limit)
	var cached cachedList
	if s.Cache.Get(r.Context(), cacheKey, &cached) {
		writeJSON(w, http.StatusOK, map[string]any{
			"data":        cached.Data,
			"next_cursor": emptyToNil(cached.NextCursor),
		})
		return
	}

	var authorIDs []int64
	if author != "" {
		authorIDs, err = s.Store.FindAuthorIDsByName(r.Context(), author)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
			return
		}
		if len(authorIDs) == 0 {
			resp := cachedList{Data: []Article{}}
			s.Cache.Set(r.Context(), cacheKey, resp)
			writeJSON(w, http.StatusOK, map[string]any{"data": resp.Data, "next_cursor": nil})
			return
		}
	}

	rows, err := s.Store.ListArticles(r.Context(), authorIDs, query, cursor, limit+1)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}

	nextCursor := ""
	if len(rows) > limit {
		last := rows[limit-1]
		rows = rows[:limit]
		nextCursor, err = encodeCursor(Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cursor error"})
			return
		}
	}
	if rows == nil {
		rows = []Article{}
	}

	resp := cachedList{Data: rows, NextCursor: nextCursor}
	s.Cache.Set(r.Context(), cacheKey, resp)
	writeJSON(w, http.StatusOK, map[string]any{
		"data":        resp.Data,
		"next_cursor": emptyToNil(nextCursor),
	})
}

func emptyToNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

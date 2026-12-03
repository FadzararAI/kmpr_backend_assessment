package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateArticleValidation(t *testing.T) {
	s := &Server{
		DefaultPageSize: 20,
		MaxPageSize:     100,
	}

	req := httptest.NewRequest(http.MethodPost, "/articles", bytes.NewBufferString(`{"author_id":0,"title":"","body":""}`))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestListArticlesBadLimit(t *testing.T) {
	s := &Server{
		DefaultPageSize: 20,
		MaxPageSize:     100,
	}

	req := httptest.NewRequest(http.MethodGet, "/articles?limit=abc", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"UrlShortener/internal/domain"
)

type fakeStore struct {
	createFunc    func(context.Context, string) (domain.Link, error)
	getByCodeFunc func(context.Context, string) (domain.Link, error)
}

func (f *fakeStore) Create(ctx context.Context, url string) (domain.Link, error) {
	return f.createFunc(ctx, url)
}

func (f *fakeStore) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	return f.getByCodeFunc(ctx, code)
}

func TestShortenWithFakeStoreSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		createFunc: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{
				Code:      "abc123",
				URL:       url,
				CreatedAt: time.Now(),
			}, nil
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.POST("/api/shorten", h.Shorten)

	body := `{"url":"https://example.com"}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		bytes.NewBufferString(body),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", response.Code)
	}
}

func TestShortenWithFakeStoreInvalidURL(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		createFunc: func(ctx context.Context, url string) (domain.Link, error) {
			t.Fatal("Create should not be called for invalid URL")
			return domain.Link{}, nil
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.POST("/api/shorten", h.Shorten)

	body := `{"url":"ftp://example.com"}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		bytes.NewBufferString(body),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}

func TestRedirectWithFakeStoreSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		getByCodeFunc: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{
				Code: "abc123",
				URL:  "https://example.com",
			}, nil
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.GET("/:code", h.Redirect)

	request := httptest.NewRequest(
		http.MethodGet,
		"/abc123",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("expected status 302, got %d", response.Code)
	}

	if location := response.Header().Get("Location"); location != "https://example.com" {
		t.Fatalf("expected Location https://example.com, got %s", location)
	}
}

func TestRedirectWithFakeStoreNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		getByCodeFunc: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrNotFound
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.GET("/:code", h.Redirect)

	request := httptest.NewRequest(
		http.MethodGet,
		"/abcdef",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", response.Code)
	}
}

func TestGetLinkWithFakeStoreSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	createdAt := time.Date(
		2026,
		10,
		5,
		12,
		0,
		0,
		0,
		time.UTC,
	)

	fake := &fakeStore{
		getByCodeFunc: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{
				Code:      "abc123",
				URL:       "https://example.com",
				CreatedAt: createdAt,
			}, nil
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.GET("/api/v1/links/:code", h.GetLink)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/links/abc123",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.Code)
	}

	expectedBody := `{"url":"https://example.com","created_at":"2026-10-05T12:00:00Z"}`

	if response.Body.String() != expectedBody {
		t.Fatalf("expected body %s, got %s", expectedBody, response.Body.String())
	}
}

func TestGetLinkWithFakeStoreNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		getByCodeFunc: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrNotFound
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.GET("/api/v1/links/:code", h.GetLink)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/links/abcdef",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", response.Code)
	}
}

func TestRedirectWithFakeStoreError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		getByCodeFunc: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, errors.New("database error")
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.GET("/:code", h.Redirect)

	request := httptest.NewRequest(
		http.MethodGet,
		"/abcdef",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", response.Code)
	}

	expectedBody := `{"error":"failed to get link"}`

	if response.Body.String() != expectedBody {
		t.Fatalf("expected body %s, got %s", expectedBody, response.Body.String())
	}
}

func TestGetLinkWithFakeStoreError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fake := &fakeStore{
		getByCodeFunc: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, errors.New("database error")
		},
	}

	h := New(fake, "http://localhost:8080")

	router := gin.New()
	router.GET("/api/v1/links/:code", h.GetLink)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/links/abcdef",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", response.Code)
	}

	expectedBody := `{"error":"failed to get link"}`

	if response.Body.String() != expectedBody {
		t.Fatalf("expected body %s, got %s", expectedBody, response.Body.String())
	}
}

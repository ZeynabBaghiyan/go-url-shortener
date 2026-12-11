package handler

import (
	"UrlShortener/internal/shortcode"
	"UrlShortener/internal/store"
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testBaseURL = "http://localhost:8080"

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	idGenerator := shortcode.NewIDGenerator(0)
	memoryStore := store.NewMemoryStore(idGenerator)
	handler := New(memoryStore, testBaseURL)

	router := gin.New()
	router.POST("/api/shorten", handler.Shorten)
	router.GET("/:code", handler.Redirect)
	router.GET("/api/v1/links/:code", handler.GetLink)

	return router
}

func TestShorten(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":"https://example.com"}`))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, response.Code)
	}

	expected := `{"code":"000001","short_url":"http://localhost:8080/000001"}`

	if strings.TrimSpace(response.Body.String()) != expected {
		t.Fatalf("expected body %s, got %s", expected, response.Body.String())
	}
}

func TestShortenInvalidURL(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":"not-a-url"}`))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestShortenInvalidJSON(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":`))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestRedirect(t *testing.T) {
	idGenerator := shortcode.NewIDGenerator(0)
	memoryStore := store.NewMemoryStore(idGenerator)
	handler := New(memoryStore, testBaseURL)

	_, err := memoryStore.Create(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	router := gin.New()
	router.GET("/:code", handler.Redirect)

	request := httptest.NewRequest(http.MethodGet, "/000001", nil)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d", http.StatusFound, response.Code)
	}

	location := response.Header().Get("Location")

	if location != "https://example.com" {
		t.Fatalf("expected Location https://example.com, got %s", location)
	}
}

func TestRedirectNotFound(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodGet, "/abcdef", nil)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestGetLink(t *testing.T) {
	idGenerator := shortcode.NewIDGenerator(0)
	memoryStore := store.NewMemoryStore(idGenerator)
	handler := New(memoryStore, testBaseURL)

	created, err := memoryStore.Create(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	router := gin.New()
	router.GET("/api/v1/links/:code", handler.GetLink)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/links/"+created.Code, nil)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	body := response.Body.String()

	if !strings.Contains(body, `"url":"https://example.com"`) {
		t.Fatalf("expected URL in response, got %s", body)
	}

	if !strings.Contains(body, `"created_at"`) {
		t.Fatalf("expected created_at in response, got %s", body)
	}
}

func TestGetLinkNotFound(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodGet, "/api/v1/links/abcdef", nil)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

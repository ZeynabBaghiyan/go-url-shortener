package handler

import (
	"UrlShortener/internal/domain"
	"UrlShortener/internal/urlutil"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Store interface {
	Create(ctx context.Context, url string) (domain.Link, error)
	GetByCode(ctx context.Context, code string) (domain.Link, error)
}

type Handler struct {
	store   Store
	baseURL string
}

func New(store Store, baseURL string) *Handler {
	return &Handler{
		store:   store,
		baseURL: baseURL,
	}
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
}

type linkResponse struct {
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *Handler) Shorten(c *gin.Context) {
	var request shortenRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	url, err := urlutil.Validate(request.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid URL"})
		return
	}

	link, err := h.store.Create(c.Request.Context(), url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create short link"})
		return
	}

	c.JSON(http.StatusCreated, shortenResponse{
		Code:     link.Code,
		ShortURL: h.baseURL + "/" + link.Code,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")

	link, err := h.store.GetByCode(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "link not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get link"})
		return
	}

	c.Redirect(http.StatusFound, link.URL)
}

func (h *Handler) GetLink(c *gin.Context) {
	code := c.Param("code")

	link, err := h.store.GetByCode(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "link not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get link"})
		return
	}

	c.JSON(http.StatusOK, linkResponse{
		URL:       link.URL,
		CreatedAt: link.CreatedAt,
	})
}

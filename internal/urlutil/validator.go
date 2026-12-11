package urlutil

import (
	"net/url"
	"strings"

	"UrlShortener/internal/domain"
)

func Validate(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", domain.ErrInvalidURL
	}
	if len(rawURL) > 500 {
		return "", domain.ErrURLTooLong
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", domain.ErrInvalidURL
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", domain.ErrInvalidURL
	}
	if parsed.Host == "" {
		return "", domain.ErrInvalidURL
	}
	host := parsed.Hostname()
	if host == "localhost" || host == "127.0.0.1" || host == "0.0.0.0" || host == "::1" {
		return "", domain.ErrInvalidURL
	}
	return parsed.String(), nil
}

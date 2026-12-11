package store

import (
	"testing"
)

func TestNewPostgresConnection(t *testing.T) {
	db, err := NewPostgresConnection("localhost", "5433", "urlshortener", "urlshortener", "urlshortener")
	if err != nil {
		t.Fatalf("failed to connect to postgres: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("failed to ping postgres: %v", err)
	}

	if err := sqlDB.Close(); err != nil {
		t.Fatalf("failed to close database: %v", err)
	}
}

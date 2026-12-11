package store

import (
	"context"
	"errors"
	"sync"
	"testing"

	"UrlShortener/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testPostgresDSN = "host=localhost port=5433 user=urlshortener password=urlshortener dbname=urlshortener sslmode=disable"

func newTestPostgresStore(t testing.TB) *PostgresStore {
	t.Helper()

	db, err := gorm.Open(postgres.Open(testPostgresDSN), &gorm.Config{TranslateError: true,
		Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("failed to connect to postgres: %v", err)
	}

	if err := Migrate(db); err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return NewPostgresStore(db)
}

func cleanTestDatabase(t testing.TB, store *PostgresStore) {
	t.Helper()

	if err := store.db.Exec("TRUNCATE TABLE link_models RESTART IDENTITY").Error; err != nil {
		t.Fatalf("failed to clean database: %v", err)
	}
}

func TestPostgresStoreMigrate(t *testing.T) {
	store := newTestPostgresStore(t)

	var exists bool

	err := store.db.Raw(`
		SELECT EXISTS (
			SELECT FROM information_schema.tables
			WHERE table_schema = 'public'
			AND table_name = 'link_models'
		)
	`).Scan(&exists).Error

	if err != nil {
		t.Fatalf("failed to check link_models table: %v", err)
	}

	if !exists {
		t.Fatal("link_models table was not created")
	}
}

func TestPostgresStoreCreate(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	url := "https://example.com/create-test"

	link, err := store.Create(context.Background(), url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if link.Code == "" {
		t.Fatal("expected code to be generated")
	}

	if link.URL != url {
		t.Fatalf("expected URL %s, got %s", url, link.URL)
	}

	if link.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be set")
	}
}

func TestPostgresStoreCreateIsIdempotent(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	ctx := context.Background()
	url := "https://example.com/idempotent-test"

	first, err := store.Create(ctx, url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	second, err := store.Create(ctx, url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if first.Code != second.Code {
		t.Fatalf("expected same code, got %s and %s", first.Code, second.Code)
	}

	if first.URL != second.URL {
		t.Fatalf("expected same URL, got %s and %s", first.URL, second.URL)
	}

	if !first.CreatedAt.Equal(second.CreatedAt) {
		t.Fatalf("expected same CreatedAt, got %v and %v", first.CreatedAt, second.CreatedAt)
	}
}

func TestPostgresStoreCreateDifferentURLs(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	ctx := context.Background()

	first, err := store.Create(ctx, "https://example.com/first")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	second, err := store.Create(ctx, "https://example.com/second")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if first.Code == second.Code {
		t.Fatalf("expected different codes, got %s and %s", first.Code, second.Code)
	}

	if first.URL == second.URL {
		t.Fatal("expected different URLs")
	}
}

func TestPostgresStoreCreateConcurrentSameURL(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	const numberOfRequests = 20
	ctx := context.Background()
	url := "https://example.com/concurrent-same-url"

	results := make([]domain.Link, numberOfRequests)
	errorsResult := make([]error, numberOfRequests)

	var wg sync.WaitGroup

	for i := 0; i < numberOfRequests; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			results[index], errorsResult[index] = store.Create(ctx, url)
		}(i)
	}

	wg.Wait()

	for i := 0; i < numberOfRequests; i++ {
		if errorsResult[i] != nil {
			t.Fatalf("request %d failed: %v", i, errorsResult[i])
		}

		if results[i].Code != results[0].Code {
			t.Fatalf("expected same code, got %s and %s", results[0].Code, results[i].Code)
		}

		if results[i].URL != results[0].URL {
			t.Fatalf("expected same URL, got %s and %s", results[0].URL, results[i].URL)
		}
	}

	var count int64
	if err := store.db.Model(&linkModel{}).Where("url = ?", url).Count(&count).Error; err != nil {
		t.Fatalf("failed to count links: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected exactly one link, got %d", count)
	}
}

func TestPostgresStoreGetByCode(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	ctx := context.Background()

	created, err := store.Create(ctx, "https://example.com/get-test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found, err := store.GetByCode(ctx, created.Code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if found.Code != created.Code {
		t.Fatalf("expected code %s, got %s", created.Code, found.Code)
	}

	if found.URL != created.URL {
		t.Fatalf("expected URL %s, got %s", created.URL, found.URL)
	}

	if !found.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("expected same CreatedAt, got %v", found.CreatedAt)
	}
}

func TestPostgresStoreGetByCodeNotFound(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	_, err := store.GetByCode(context.Background(), "abcdef")

	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestPostgresStorePersistence(t *testing.T) {
	store1 := newTestPostgresStore(t)
	cleanTestDatabase(t, store1)

	ctx := context.Background()

	created, err := store1.Create(ctx, "https://example.com/persistence-test")
	if err != nil {
		t.Fatalf("failed to create link: %v", err)
	}

	sqlDB, err := store1.db.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}

	if err := sqlDB.Close(); err != nil {
		t.Fatalf("failed to close database: %v", err)
	}

	db2, err := gorm.Open(postgres.Open(testPostgresDSN), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("failed to reopen postgres: %v", err)
	}

	store2 := NewPostgresStore(db2)

	found, err := store2.GetByCode(ctx, created.Code)
	if err != nil {
		t.Fatalf("failed to get persisted link: %v", err)
	}

	if found.Code != created.Code {
		t.Fatalf("expected code %s, got %s", created.Code, found.Code)
	}

	if found.URL != created.URL {
		t.Fatalf("expected URL %s, got %s", created.URL, found.URL)
	}

	if !found.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("expected same CreatedAt, got %v", found.CreatedAt)
	}

	sqlDB2, err := db2.DB()
	if err != nil {
		t.Fatalf("failed to get reopened sql db: %v", err)
	}

	if err := sqlDB2.Close(); err != nil {
		t.Fatalf("failed to close reopened database: %v", err)
	}
}

func TestToDomain(t *testing.T) {
	model := linkModel{
		ID:   1,
		Code: "000001",
		URL:  "https://example.com",
	}

	link := toDomain(model)

	if link.Code != model.Code {
		t.Fatalf("expected code %s, got %s", model.Code, link.Code)
	}

	if link.URL != model.URL {
		t.Fatalf("expected URL %s, got %s", model.URL, link.URL)
	}
}
func TestPostgresStoreGetByCodeDatabaseError(t *testing.T) {
	store := newTestPostgresStore(t)

	sqlDB, err := store.db.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}

	if err := sqlDB.Close(); err != nil {
		t.Fatalf("failed to close database: %v", err)
	}

	_, err = store.GetByCode(context.Background(), "abcdef")

	if err == nil {
		t.Fatal("expected database error")
	}

	if errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected database error, got ErrNotFound")
	}
}

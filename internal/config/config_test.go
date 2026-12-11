package config

import (
	"flag"
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	oldArgs := os.Args
	oldCommandLine := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldCommandLine
	}()

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"test"}

	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")

	cfg := Load()

	if cfg.Storage != "memory" {
		t.Fatalf("expected storage memory, got %s", cfg.Storage)
	}

	if cfg.Address != ":8080" {
		t.Fatalf("expected address :8080, got %s", cfg.Address)
	}

	if cfg.BaseURL != "http://localhost:8080" {
		t.Fatalf("expected base URL http://localhost:8080, got %s", cfg.BaseURL)
	}

	if cfg.DatabaseHost != "localhost" {
		t.Fatalf("expected database host localhost, got %s", cfg.DatabaseHost)
	}

	if cfg.DatabasePort != "5433" {
		t.Fatalf("expected database port 5433, got %s", cfg.DatabasePort)
	}

	if cfg.DatabaseUser != "urlshortener" {
		t.Fatalf("expected database user urlshortener, got %s", cfg.DatabaseUser)
	}

	if cfg.DatabasePassword != "urlshortener" {
		t.Fatalf("expected database password urlshortener, got %s", cfg.DatabasePassword)
	}

	if cfg.DatabaseName != "urlshortener" {
		t.Fatalf("expected database name urlshortener, got %s", cfg.DatabaseName)
	}
}

func TestLoadFromEnvironment(t *testing.T) {
	oldArgs := os.Args
	oldCommandLine := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldCommandLine
	}()

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"test"}

	t.Setenv("DB_HOST", "db.example.com")
	t.Setenv("DB_PORT", "5434")
	t.Setenv("DB_USER", "testuser")
	t.Setenv("DB_PASSWORD", "testpassword")
	t.Setenv("DB_NAME", "testdb")

	cfg := Load()

	if cfg.DatabaseHost != "db.example.com" {
		t.Fatalf("expected database host db.example.com, got %s", cfg.DatabaseHost)
	}

	if cfg.DatabasePort != "5434" {
		t.Fatalf("expected database port 5434, got %s", cfg.DatabasePort)
	}

	if cfg.DatabaseUser != "testuser" {
		t.Fatalf("expected database user testuser, got %s", cfg.DatabaseUser)
	}

	if cfg.DatabasePassword != "testpassword" {
		t.Fatalf("expected database password testpassword, got %s", cfg.DatabasePassword)
	}

	if cfg.DatabaseName != "testdb" {
		t.Fatalf("expected database name testdb, got %s", cfg.DatabaseName)
	}
}

func TestLoadFromFlags(t *testing.T) {
	oldArgs := os.Args
	oldCommandLine := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldCommandLine
	}()

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"test", "-storage", "postgres", "-addr", ":9090", "-base", "http://example.com"}

	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")

	cfg := Load()

	if cfg.Storage != "postgres" {
		t.Fatalf("expected storage postgres, got %s", cfg.Storage)
	}

	if cfg.Address != ":9090" {
		t.Fatalf("expected address :9090, got %s", cfg.Address)
	}

	if cfg.BaseURL != "http://example.com" {
		t.Fatalf("expected base URL http://example.com, got %s", cfg.BaseURL)
	}
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_CONFIG_VALUE", "hello")

	if got := getEnv("TEST_CONFIG_VALUE", "fallback"); got != "hello" {
		t.Fatalf("expected hello, got %s", got)
	}

	t.Setenv("TEST_CONFIG_VALUE", "")

	if got := getEnv("TEST_CONFIG_VALUE", "fallback"); got != "fallback" {
		t.Fatalf("expected fallback, got %s", got)
	}
}

package main

import (
	"UrlShortener/internal/config"
	"UrlShortener/internal/handler"
	"UrlShortener/internal/shortcode"
	"UrlShortener/internal/store"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		log.Printf(
			"method=%s path=%s status=%d duration=%s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			time.Since(start),
		)
	}
}

func main() {
	cfg := config.Load()

	var linkStore handler.Store

	if cfg.Storage == "postgres" {
		db, err := store.NewPostgresConnection(cfg.DatabaseHost, cfg.DatabasePort, cfg.DatabaseUser, cfg.DatabasePassword, cfg.DatabaseName)
		if err != nil {
			log.Fatal(err)
		}

		if err := store.Migrate(db); err != nil {
			log.Fatal(err)
		}

		linkStore = store.NewPostgresStore(db)

		log.Println("using postgres storage")
	} else {
		generator := shortcode.NewIDGenerator(0)
		linkStore = store.NewMemoryStore(generator)

		log.Println("using memory storage")
	}

	h := handler.New(linkStore, cfg.BaseURL)

	router := gin.New()
	router.Use(gin.Recovery(), requestLogger())

	rateLimiter := handler.NewRateLimiter(10, time.Second)

	router.POST("/api/shorten", rateLimiter.Middleware(), h.Shorten)
	router.GET("/:code", h.Redirect)
	router.GET("/api/v1/links/:code", h.GetLink)

	server := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Println("server is running on " + cfg.BaseURL)

		if err := server.ListenAndServe(); err != nil {
			serverErrors <- err
		}
	}()

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signalChannel)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}

	case signal := <-signalChannel:
		log.Println("received shutdown signal:", signal)

		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownContext); err != nil {
			log.Fatal(err)
		}

		log.Println("server shutdown completed")
	}
}

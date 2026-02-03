package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-packs/internal/api"
	"order-packs/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	// Define flags with env var fallbacks
	port := flag.String("port", getEnv("PORT", "8080"), "HTTP server port")
	configPath := flag.String("config", getEnv("CONFIG_PATH", "internal/config/packs.json"), "path to pack sizes config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	log.Printf("loaded pack sizes: %v", cfg.PackSizes)

	r := gin.Default()

	r.Use(api.MaxBodySize(1 << 20)) // Add global middleware 1MB max body size

	handler := api.NewHandler(cfg.PackSizes)
	handler.RegisterRoutes(r)

	// Serve frontend
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/index.html", "./web/index.html")

	r.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })

	srv := &http.Server{
		Addr:              ":" + *port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)

	go func() {
		log.Printf("starting server on :%s", *port)
		errCh <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case <-quit:
		log.Println("shutting down server...")
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		_ = srv.Close()
	}

	log.Println("server stopped")
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"safeai-take-home/internal/httpapi"
	"safeai-take-home/internal/usage"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
		if port := os.Getenv("PORT"); port != "" {
			addr = ":" + port
		}
	}
	webDir := os.Getenv("WEB_DIST_DIR")
	if webDir == "" {
		webDir = "web/dist"
	}
	dataFile := os.Getenv("DATA_FILE")
	if dataFile == "" {
		dataFile = "service-usage.json"
	}
	file, err := os.Open(dataFile)
	if err != nil {
		log.Fatalf("open usage data: %v", err)
	}
	dataset, err := usage.Load(file)
	file.Close()
	if err != nil {
		log.Fatalf("load usage data: %v", err)
	}
	quality := dataset.Quality()
	log.Printf("loaded %d/%d rows (%d duplicates, %d conflicts, %d invalid)",
		quality.AcceptedRows, quality.SourceRows, quality.DuplicateRows, quality.ConflictingRows, quality.InvalidRows)

	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewHandler(webDir, dataset),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("server listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

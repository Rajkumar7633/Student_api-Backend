package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "github.com/Rajkumar7633/students-api/internal/confg"
	"github.com/Rajkumar7633/students-api/internal/http/handlres/student"
	"github.com/Rajkumar7633/students-api/internal/storage"

	// "github.com/Rajkumar7633/students-api/internal/storage"
	"github.com/Rajkumar7633/students-api/internal/storage/sqlite"
)

func main() {

	//load config

	cfg := config.MustLoad()

	// database setup
	db, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Log the resolved storage path so it's clear which DB file will be used.
	slog.Info("using storage", slog.String("path", cfg.StoragePath))

	var store storage.Storage = db

	slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	//setup router
	router := http.NewServeMux()

	// register handler for students
	router.HandleFunc("/api/students", student.New(store))
	//setup server

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("server started", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			// If the error is because the server was closed during shutdown, ignore it
			if err == http.ErrServerClosed {
				return
			}
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-done

	slog.Info("shutting down the server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown successfully")

}

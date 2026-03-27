package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	student "github.com/raselofficial/student-api/internal/api/handlers"
	"github.com/raselofficial/student-api/internal/config"
	"github.com/raselofficial/student-api/internal/repository/sqlite"
)

func main() {
	// Load the config
	cfg := config.MustLoad()

	// Setup Database
	db, err := sqlite.NewDB(cfg)
	if err != nil {
		log.Fatal("Failed to setup database")
	}

	defer db.Db.Close()

	// Setup the router
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(db))
	router.HandleFunc("GET /api/students/{id}", student.GetById(db))

	// Setup Server
	server := http.Server{
		Addr:    cfg.HttpServer.Addr,
		Handler: router,
	}
	fmt.Printf("Server Started %s", cfg.HttpServer.Addr)

	// Block and wait until something is sent to the done channel
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)

	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("Failed to start server")
		}
	}()

	<-done
	slog.Info("Shutting down the server!")

	// Shutdown the server gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("Error", err.Error()))
	}

	slog.Info("Server shutdown successfully")
}

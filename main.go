package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"

	"googleform2/internal/config"
	"googleform2/internal/database"
	"googleform2/internal/handlers"
)

func main() {
	cfg, err := config.Load("app.env.local", "app.env", ".env.local", ".env")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	dbPool, err := database.NewPool(ctx, cfg)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer dbPool.Close()

	e := echo.New()
	formHandler := handlers.NewFormHandler(dbPool, cfg.DefaultAnswer)
	formHandler.Register(e)

	server := &http.Server{
		Addr:         cfg.ServerAddress(),
		Handler:      e,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("listening on %s (env files: %v)", cfg.ServerAddress(), cfg.EnvFilesLoaded)
		if err := e.StartServer(server); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	waitForShutdown(e, server)
}

func waitForShutdown(e *echo.Echo, srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		if err := srv.Close(); err != nil {
			log.Printf("forced close failed: %v", err)
		}
	}
}

package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"eventCalendar/internal/config"
	delivery "eventCalendar/internal/delivery/http"
	"eventCalendar/internal/service/event"
	"eventCalendar/internal/storage"
)

type App struct {
	server *http.Server
	cfg    *config.Config
}

func NewApp(cfg *config.Config) *App {
	store := storage.NewInMemoryStorage()
	eventService := event.NewEventService(store)
	handler := delivery.NewHandler(eventService)
	router := handler.InitRouter()
	mw := delivery.LoggingMiddleware(router)

	addr := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)

	return &App{
		server: &http.Server{
			Addr:    addr,
			Handler: mw,
		},
		cfg: cfg,
	}
}

func (a *App) Run() error {
	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Listening on %s", a.server.Addr)
		serverErr <- a.server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return err
	case sig := <-quit:
		log.Printf("Received signal %v, shutting down gracefully...", sig)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
		return a.server.Close()
	}

	log.Println("Server stopped gracefully")
	return nil
}

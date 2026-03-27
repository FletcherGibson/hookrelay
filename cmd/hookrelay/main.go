package main

import (
	"log"
	"net/http"
	"os"

	"github.com/FletcherGibson/hookrelay/internal/config"
	"github.com/FletcherGibson/hookrelay/internal/events"
	"github.com/FletcherGibson/hookrelay/internal/httpapi"
)

func main() {
	cfg := config.Load()
	logger := log.New(os.Stdout, "hookrelay ", log.LstdFlags|log.LUTC)
	store := events.NewMemoryStore()
	handler := httpapi.New(store, logger)

	logger.Printf("starting server on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, handler.Routes()); err != nil {
		logger.Fatalf("server exited: %v", err)
	}
}

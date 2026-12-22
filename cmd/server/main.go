package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/rgmaz/go-url-shortener/internal/config"
)

func main() {
	cfg, err := config.Init()
	if err != nil {
		log.Fatal(err)
	}

	// Logger
	var loggerOpts *slog.HandlerOptions
	if cfg.ServerMode == "prod" {
		loggerOpts.Level = slog.LevelInfo
	} else {
		loggerOpts.Level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))
	slog.SetDefault(logger)
}

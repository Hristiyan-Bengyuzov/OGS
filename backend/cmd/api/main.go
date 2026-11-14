package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"ogs/internal/genre"
	genrerepo "ogs/internal/genre/repository"
	"ogs/internal/infrastructure/config"
	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/httpserver"
	"ogs/internal/infrastructure/logger"
	"ogs/internal/infrastructure/objectstore"
	"ogs/internal/publisher"
	publisherrepo "ogs/internal/publisher/repository"
)

// @title        Online Game Store API
// @version      1.0
// @description  REST API of the Online Game Store (OGS).
// @BasePath     /api
func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	slog.SetDefault(logger.New(cfg.LogLevel))

	db, err := database.Open(cfg.Database)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	minioClient, err := objectstore.Open(cfg.Storage)
	if err != nil {
		return err
	}
	if err := objectstore.CheckBuckets(ctx, minioClient, cfg.Storage); err != nil {
		return err
	}

	router := httpserver.NewRouter(httpserver.Handlers{
		Genres:     genre.NewHandler(genre.NewService(genrerepo.NewPostgres(db))),
		Publishers: publisher.NewHandler(publisher.NewService(publisherrepo.NewPostgres(db))),
	})

	slog.Info("api listening", "addr", cfg.HTTP.Addr, "swagger", "/swagger/index.html")
	return httpserver.Serve(ctx, cfg.HTTP.Addr, router)
}

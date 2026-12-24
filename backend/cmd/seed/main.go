package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"ogs/internal/game"
	gamerepo "ogs/internal/game/repository"
	"ogs/internal/genre"
	genrerepo "ogs/internal/genre/repository"
	"ogs/internal/infrastructure/config"
	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/jev"
	"ogs/internal/infrastructure/objectstore"
	"ogs/internal/infrastructure/seed"
	"ogs/internal/publisher"
	publisherrepo "ogs/internal/publisher/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(cfg.Database)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	client, err := objectstore.Open(cfg.Storage)
	if err != nil {
		return err
	}
	if err := objectstore.CheckBuckets(ctx, client, cfg.Storage); err != nil {
		return err
	}

	genreRepo := genrerepo.NewPostgres(db)
	publisherRepo := publisherrepo.NewPostgres(db)
	genres := genre.NewService(genreRepo)
	publishers := publisher.NewService(publisherRepo)
	games := game.NewService(gamerepo.NewPostgres(db), publisherRepo, genreRepo, jev.New(cfg.Jev),
		objectstore.NewPublicBucket(client, cfg.Storage), objectstore.NewPrivateBucket(client, cfg.Storage))

	return seed.Run(ctx, db,
		seed.NewGenres(genres),
		seed.NewPublishers(publishers),
		seed.NewGames(games, genres, publishers),
		seed.NewCovers(games),
	)
}

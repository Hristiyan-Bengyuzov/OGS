package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"ogs/internal/dashboard"
	dashboardrepo "ogs/internal/dashboard/repository"
	"ogs/internal/game"
	gamerepo "ogs/internal/game/repository"
	"ogs/internal/genre"
	genrerepo "ogs/internal/genre/repository"
	"ogs/internal/guide"
	guiderepo "ogs/internal/guide/repository"
	"ogs/internal/infrastructure/config"
	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/eventhub"
	"ogs/internal/infrastructure/httpserver"
	"ogs/internal/infrastructure/jev"
	"ogs/internal/infrastructure/logger"
	"ogs/internal/infrastructure/objectstore"
	"ogs/internal/infrastructure/payment"
	"ogs/internal/infrastructure/sharelink"
	"ogs/internal/library"
	libraryrepo "ogs/internal/library/repository"
	"ogs/internal/order"
	orderrepo "ogs/internal/order/repository"
	"ogs/internal/platform/auth"
	"ogs/internal/publisher"
	publisherrepo "ogs/internal/publisher/repository"
	"ogs/internal/receipt"
	receiptrepo "ogs/internal/receipt/repository"
	"ogs/internal/refund"
	refundrepo "ogs/internal/refund/repository"
	"ogs/internal/review"
	reviewrepo "ogs/internal/review/repository"
	"ogs/internal/user"
	userrepo "ogs/internal/user/repository"
)

// @title        Online Game Store API
// @version      1.0
// @description  REST API of the Online Game Store (OGS).
// @BasePath     /api
//
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Enter "Bearer " followed by the token from POST /login.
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

	tokens, err := auth.NewTokens(cfg.JWT.Secret, cfg.JWT.TTL, userrepo.NewRevokedTokens(db))
	if err != nil {
		return err
	}
	userRepo := userrepo.NewPostgres(db)
	users := user.NewService(userRepo, tokens)

	judge := jev.New(cfg.Jev)
	if !judge.Configured() {
		slog.Warn("TYPESAFE_API_KEY is not set, AI features are turned off")
	}

	hub := eventhub.New()
	context.AfterFunc(ctx, hub.Close)
	stream := eventhub.NewShared(db, cfg.Database.DSN(cfg.Database.Name), hub)
	go stream.Listen(ctx)
	events := dashboard.NewService(dashboardrepo.NewPostgres(db), stream)

	payments := payment.NewStripe(cfg.Stripe)
	if !payments.Configured() {
		slog.Warn("STRIPE_SECRET_KEY and STRIPE_WEBHOOK_SECRET are not set, payments are turned off")
	}
	games := gamerepo.NewPostgres(db)
	genres := genrerepo.NewPostgres(db)
	publishers := publisherrepo.NewPostgres(db)
	publicFiles := objectstore.NewPublicBucket(minioClient, cfg.Storage)
	privateFiles := objectstore.NewPrivateBucket(minioClient, cfg.Storage)
	refunds := refund.NewService(refundrepo.NewPostgres(db), payments, judge, events)
	router := httpserver.NewRouter(cfg.HTTP.TrustedProxies, auth.Authenticate(tokens, users), httpserver.Handlers{
		Health:     httpserver.NewHealth(sqlDB),
		Dashboard:  dashboard.NewHandler(events),
		Genres:     genre.NewHandler(genre.NewService(genres)),
		Publishers: publisher.NewHandler(publisher.NewService(publishers)),
		Guides:     guide.NewHandler(guide.NewService(guiderepo.NewPostgres(db), games, publicFiles, sharelink.New())),
		Games:      game.NewHandler(game.NewService(games, publishers, genres, judge, publicFiles, privateFiles)),
		Orders:     order.NewHandler(order.NewService(orderrepo.NewPostgres(db), userRepo, payments, refunds, cfg.VATRate)),
		Receipts:   receipt.NewHandler(receipt.NewService(receiptrepo.NewPostgres(db))),
		Refunds:    refund.NewHandler(refunds),
		Reviews:    review.NewHandler(review.NewService(reviewrepo.NewPostgres(db), games, judge, events)),
		Library:    library.NewHandler(library.NewService(libraryrepo.NewPostgres(db), publicFiles, privateFiles)),
		Users:      user.NewHandler(users),
	})

	slog.Info("api listening", "addr", cfg.HTTP.Addr, "swagger", "/swagger/index.html")
	return httpserver.Serve(ctx, cfg.HTTP.Addr, router)
}

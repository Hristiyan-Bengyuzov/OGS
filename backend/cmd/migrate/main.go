package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"

	"ogs/internal/infrastructure/config"
	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/objectstore"
	"ogs/internal/platform/apperr"
	"ogs/internal/user"
	"ogs/internal/user/dto"
	userrepo "ogs/internal/user/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	verbose := flag.Bool("v", false, "print every SQL statement")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	created, err := database.EnsureDatabase(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}
	if created {
		log.Printf("created database %q", cfg.Database.Name)
	} else {
		log.Printf("database %q already exists", cfg.Database.Name)
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}
	if *verbose {
		db = db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Info)})
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	tables, err := db.Migrator().GetTables()
	if err != nil {
		log.Fatalf("list tables: %v", err)
	}
	log.Printf("tables are up to date (%d tables in %q)", len(tables), cfg.Database.Name)

	if cfg.Admin.Email != "" {
		users := user.NewService(userrepo.NewPostgres(db), nil)
		admin, err := users.SeedAdministrator(context.Background(), dto.CreateUserRequest{
			Email:     strings.TrimSpace(cfg.Admin.Email),
			Password:  cfg.Admin.Password,
			FirstName: strings.TrimSpace(cfg.Admin.FirstName),
			LastName:  strings.TrimSpace(cfg.Admin.LastName),
		})
		if err != nil {
			log.Fatalf("seed administrator: %v", seedError(err))
		}
		if admin != nil {
			log.Printf("created administrator %q", admin.Email)
		} else {
			log.Printf("an administrator already exists, skipped seeding %q", cfg.Admin.Email)
		}
	}

	client, err := objectstore.Open(cfg.Storage)
	if err != nil {
		log.Fatal(err)
	}
	buckets, err := objectstore.EnsureBuckets(context.Background(), client, cfg.Storage)
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range buckets {
		log.Printf("created bucket %q", name)
	}
	log.Printf("buckets are ready (%q public, %q private)", cfg.Storage.PublicBucket, cfg.Storage.PrivateBucket)
}

func seedError(err error) error {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || len(appErr.Fields) == 0 {
		return err
	}
	var parts []string
	for _, field := range slices.Sorted(maps.Keys(appErr.Fields)) {
		parts = append(parts, fmt.Sprintf("ADMIN_%s %s", envName(field), appErr.Fields[field]))
	}
	return errors.New(strings.Join(parts, "; "))
}

func envName(field string) string {
	switch field {
	case "firstName":
		return "FIRST_NAME"
	case "lastName":
		return "LAST_NAME"
	default:
		return strings.ToUpper(field)
	}
}

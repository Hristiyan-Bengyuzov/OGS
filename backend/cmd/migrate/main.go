package main

import (
	"context"
	"flag"
	"log"

	"ogs/internal/infrastructure/config"
	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/objectstore"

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

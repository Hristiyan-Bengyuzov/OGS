package main

import (
	"errors"
	"flag"
	"io/fs"
	"log"

	"ogs/internal/database"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	verbose := flag.Bool("v", false, "print every SQL statement")
	flag.Parse()

	if err := godotenv.Load(); errors.Is(err, fs.ErrNotExist) {
		log.Print("no .env in the current folder; run this from the backend folder")
	} else if err != nil {
		log.Fatalf("read .env: %v", err)
	}

	cfg, err := database.ConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	created, err := database.EnsureDatabase(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if created {
		log.Printf("created database %q", cfg.Name)
	} else {
		log.Printf("database %q already exists", cfg.Name)
	}

	db, err := database.Open(cfg)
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
	log.Printf("tables are up to date (%d tables in %q)", len(tables), cfg.Name)
}

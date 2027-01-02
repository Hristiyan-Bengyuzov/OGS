package database

import (
	"fmt"
	"strings"

	"ogs/internal/game"
	"ogs/internal/genre"
	"ogs/internal/guide"
	"ogs/internal/infrastructure/seed"
	"ogs/internal/library"
	"ogs/internal/order"
	"ogs/internal/publisher"
	"ogs/internal/receipt"
	"ogs/internal/refund"
	"ogs/internal/review"
	"ogs/internal/user"

	"gorm.io/gorm"
)

var Models = []any{
	&user.User{},
	&user.RevokedToken{},
	&publisher.Publisher{},
	&genre.Genre{},
	&game.Game{},
	&game.Cover{},
	&game.File{},
	&order.Order{},
	&order.OrderItem{},
	&library.LibraryEntry{},
	&refund.RefundRequest{},
	&receipt.Receipt{},
	&receipt.ReceiptItem{},
	&review.Review{},
	&guide.Guide{},
	&guide.Section{},
	&guide.Image{},
	&guide.Vote{},
	&seed.Record{},
}

const clashingGenres = "SELECT id, name FROM genres WHERE lower(name) IN (SELECT lower(name) FROM genres GROUP BY lower(name) HAVING count(*) > 1) ORDER BY lower(name), id"

func checkGenreNames(db *gorm.DB) error {
	if !db.Migrator().HasTable(&genre.Genre{}) {
		return nil
	}
	var clashing []genre.Genre
	if err := db.Raw(clashingGenres).Scan(&clashing).Error; err != nil {
		return fmt.Errorf("look for clashing genre names: %w", err)
	}
	if len(clashing) == 0 {
		return nil
	}
	names := make([]string, len(clashing))
	for i, g := range clashing {
		names[i] = fmt.Sprintf("%q (id %d)", g.Name, g.ID)
	}
	return fmt.Errorf(`some genre names differ only in upper and lower case: %s
Each genre needs its own name now. The database was not changed. Rename the extra genres, then run this again.
If the previous version of the store is still running, rename or delete them in its admin pages.
If not, rename them with SQL in the database %q, for example:
  UPDATE genres SET name = 'another name' WHERE id = %d;`, strings.Join(names, ", "), db.Migrator().CurrentDatabase(), clashing[1].ID)
}

func Migrate(db *gorm.DB) error {
	if err := checkGenreNames(db); err != nil {
		return err
	}
	if err := db.AutoMigrate(Models...); err != nil {
		return err
	}
	if err := db.Exec("DROP INDEX IF EXISTS idx_publishers_name").Error; err != nil {
		return fmt.Errorf("drop old publisher name index: %w", err)
	}
	if err := db.Exec("DROP INDEX IF EXISTS idx_genres_name").Error; err != nil {
		return fmt.Errorf("drop old genre name index: %w", err)
	}
	if err := db.Exec("CREATE SEQUENCE IF NOT EXISTS receipt_number_seq").Error; err != nil {
		return fmt.Errorf("create receipt number sequence: %w", err)
	}
	return nil
}

package database

import (
	"fmt"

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

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(Models...); err != nil {
		return err
	}
	if err := db.Exec("DROP INDEX IF EXISTS idx_publishers_name").Error; err != nil {
		return fmt.Errorf("drop old publisher name index: %w", err)
	}
	if err := db.Exec("CREATE SEQUENCE IF NOT EXISTS receipt_number_seq").Error; err != nil {
		return fmt.Errorf("create receipt number sequence: %w", err)
	}
	return nil
}

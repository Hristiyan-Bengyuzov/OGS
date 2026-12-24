package seed

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

var ErrIncomplete = errors.New("not everything could be seeded")

type Seeder interface {
	Name() string
	Seed(ctx context.Context) (created int, err error)
}

type Record struct {
	Name      string `gorm:"primaryKey;size:100"`
	CreatedAt time.Time
}

func (Record) TableName() string {
	return "seeds"
}

func Run(ctx context.Context, db *gorm.DB, seeders ...Seeder) error {
	db = db.WithContext(ctx)
	for _, s := range seeders {
		var done int64
		if err := db.Model(&Record{}).Where("name = ?", s.Name()).Count(&done).Error; err != nil {
			return fmt.Errorf("check seeder %q: %w", s.Name(), err)
		}
		if done > 0 {
			slog.InfoContext(ctx, "already seeded", "seeder", s.Name())
			continue
		}

		created, err := s.Seed(ctx)
		if errors.Is(err, ErrIncomplete) {
			slog.WarnContext(ctx, "seeded in part, the next run tries the rest again", "seeder", s.Name(), "created", created, "error", err)
			continue
		}
		if err != nil {
			return fmt.Errorf("seed %s: %w", s.Name(), err)
		}
		if err := db.Create(&Record{Name: s.Name()}).Error; err != nil {
			return fmt.Errorf("record seeder %q: %w", s.Name(), err)
		}
		slog.InfoContext(ctx, "seeded", "seeder", s.Name(), "created", created)
	}
	return nil
}

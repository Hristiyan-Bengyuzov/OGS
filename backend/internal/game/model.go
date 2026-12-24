package game

import (
	"time"

	"ogs/internal/genre"
	"ogs/internal/publisher"
	"ogs/internal/storage"

	"gorm.io/gorm"
)

type Game struct {
	ID          uint                `gorm:"primaryKey" json:"id"`
	Title       string              `gorm:"size:200;not null;index" json:"title"`
	Description string              `gorm:"type:text" json:"description"`
	Price       int64               `gorm:"not null;check:price >= 0" json:"price"`
	Currency    string              `gorm:"size:3;not null;default:USD" json:"currency"`
	ReleaseDate time.Time           `gorm:"type:date;index" json:"releaseDate"`
	AgeRating   string              `gorm:"size:10" json:"ageRating"`
	PublisherID uint                `gorm:"not null;index" json:"publisherId"`
	Publisher   publisher.Publisher `gorm:"foreignKey:PublisherID;constraint:OnDelete:RESTRICT" json:"publisher"`
	Genres      []genre.Genre       `gorm:"many2many:game_genres" json:"genres"`
	Cover       *Cover              `gorm:"foreignKey:GameID;constraint:OnDelete:CASCADE" json:"-"`
	File        *File               `gorm:"foreignKey:GameID;constraint:OnDelete:CASCADE" json:"-"`
	Rating      Rating              `gorm:"-" json:"-"`
	CreatedAt   time.Time           `json:"createdAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt      `gorm:"index" json:"-"`
}

type Rating struct {
	Average     *float64
	Sentiment   *float64
	ReviewCount int64
}

type Cover struct {
	ID     uint `gorm:"primaryKey"`
	GameID uint `gorm:"not null;uniqueIndex"`
	storage.Object
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Cover) TableName() string {
	return "game_covers"
}

type File struct {
	ID       uint   `gorm:"primaryKey"`
	GameID   uint   `gorm:"not null;uniqueIndex"`
	FileName string `gorm:"size:255;not null"`
	Checksum string `gorm:"size:64;not null"`
	storage.Object
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (File) TableName() string {
	return "game_files"
}

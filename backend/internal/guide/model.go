package guide

import (
	"time"

	"ogs/internal/game"
	"ogs/internal/storage"
	"ogs/internal/user"
)

type Category string

const (
	CategoryWalkthrough  Category = "walkthrough"
	CategoryBasics       Category = "basics"
	CategoryAchievements Category = "achievements"
	CategoryCharacters   Category = "characters"
	CategoryMaps         Category = "maps"
	CategorySecrets      Category = "secrets"
	CategoryMultiplayer  Category = "multiplayer"
	CategoryTechnical    Category = "technical"
	CategoryOther        Category = "other"
)

type Guide struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AuthorID  uint      `gorm:"not null;index" json:"authorId"`
	Author    user.User `gorm:"foreignKey:AuthorID;constraint:OnDelete:CASCADE" json:"author"`
	GameID    uint      `gorm:"not null;index" json:"gameId"`
	Game      game.Game `gorm:"foreignKey:GameID;constraint:OnDelete:CASCADE" json:"-"`
	Title     string    `gorm:"size:150;not null" json:"title"`
	Category  Category  `gorm:"type:varchar(30);not null;index" json:"category"`
	ViewCount int       `gorm:"not null;default:0" json:"viewCount"`
	Sections  []Section `gorm:"foreignKey:GuideID;constraint:OnDelete:CASCADE" json:"sections"`
	Votes     []Vote    `gorm:"foreignKey:GuideID;constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt time.Time `gorm:"index" json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Section struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	GuideID   uint      `gorm:"not null;index:idx_guide_sections_order,priority:1" json:"guideId"`
	Position  int       `gorm:"not null;index:idx_guide_sections_order,priority:2;check:position >= 0" json:"position"`
	Title     string    `gorm:"size:150;not null" json:"title"`
	Body      string    `gorm:"type:text;not null" json:"body"`
	Images    []Image   `gorm:"foreignKey:SectionID;constraint:OnDelete:CASCADE" json:"images"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Section) TableName() string {
	return "guide_sections"
}

type Image struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	SectionID uint `gorm:"not null;index:idx_guide_images_order,priority:1" json:"sectionId"`
	Position  int  `gorm:"not null;index:idx_guide_images_order,priority:2;check:position >= 0" json:"position"`
	storage.Object
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Image) TableName() string {
	return "guide_images"
}

type Vote struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	GuideID   uint      `gorm:"not null;uniqueIndex:idx_guide_votes_guide_user" json:"guideId"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_guide_votes_guide_user;index" json:"userId"`
	User      user.User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Helpful   bool      `gorm:"not null" json:"helpful"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Vote) TableName() string {
	return "guide_votes"
}

package publisher

import (
	"time"

	"gorm.io/gorm"
)

type Publisher struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:150;not null;uniqueIndex:idx_publishers_active_name,where:deleted_at IS NULL" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Website     string         `gorm:"size:255" json:"website"`
	LogoURL     string         `gorm:"size:255" json:"logoUrl"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

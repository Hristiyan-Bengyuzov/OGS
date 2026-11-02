package storage

type Object struct {
	ObjectKey   string `gorm:"size:255;not null;uniqueIndex" json:"-"`
	ContentType string `gorm:"size:100;not null" json:"contentType"`
	Size        int64  `gorm:"not null;check:size > 0" json:"size"`
}

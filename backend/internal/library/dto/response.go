package dto

import "time"

type LibraryEntryResponse struct {
	ID            uint        `json:"id" example:"1"`
	Game          LibraryGame `json:"game"`
	DownloadCount int         `json:"downloadCount" example:"2"`
	AcquiredAt    time.Time   `json:"acquiredAt" example:"2026-11-08T12:05:00Z"`
} // @name LibraryEntryResponse

type LibraryGame struct {
	ID        uint             `json:"id" example:"1"`
	Title     string           `json:"title" example:"Portal 2"`
	Publisher LibraryPublisher `json:"publisher"`
	CoverURL  *string          `json:"coverUrl" example:"http://localhost:9000/ogs-public/covers/1/9f1c2e7a4b5d6c8e0f1a2b3c4d5e6f70.png"`
	File      *LibraryFile     `json:"file"`
	InCatalog bool             `json:"inCatalog" example:"true"`
} // @name LibraryGame

type LibraryPublisher struct {
	ID   uint   `json:"id" example:"1"`
	Name string `json:"name" example:"Valve"`
} // @name LibraryPublisher

type LibraryFile struct {
	FileName string `json:"fileName" example:"portal2-setup.zip"`
	Size     int64  `json:"size" example:"104857600"`
	Checksum string `json:"checksum" example:"9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"`
} // @name LibraryFile

type LibraryListResponse struct {
	Items  []LibraryEntryResponse `json:"items"`
	Total  int64                  `json:"total" example:"3"`
	Limit  int                    `json:"limit" example:"20"`
	Offset int                    `json:"offset" example:"0"`
} // @name LibraryListResponse

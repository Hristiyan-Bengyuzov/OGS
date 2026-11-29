package library

import (
	"ogs/internal/library/dto"
	"ogs/internal/platform/crud"
)

func toResponse(e *LibraryEntry, coverURL func(key string) string) dto.LibraryEntryResponse {
	g := e.Game
	var cover *string
	if g.Cover != nil {
		url := coverURL(g.Cover.ObjectKey)
		cover = &url
	}
	var file *dto.LibraryFile
	if g.File != nil {
		file = &dto.LibraryFile{FileName: g.File.FileName, Size: g.File.Size, Checksum: g.File.Checksum}
	}
	return dto.LibraryEntryResponse{
		ID: e.ID,
		Game: dto.LibraryGame{
			ID:        g.ID,
			Title:     g.Title,
			Publisher: dto.LibraryPublisher{ID: g.Publisher.ID, Name: g.Publisher.Name},
			CoverURL:  cover,
			File:      file,
			InCatalog: !g.DeletedAt.Valid,
		},
		DownloadCount: e.DownloadCount,
		AcquiredAt:    e.CreatedAt,
	}
}

func toListResponse(page crud.Page[LibraryEntry], opts crud.ListOptions, coverURL func(key string) string) dto.LibraryListResponse {
	items := make([]dto.LibraryEntryResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i], coverURL)
	}
	return dto.LibraryListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}

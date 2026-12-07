package library

import (
	"context"
	"io"
	"time"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/storage"
)

type Download struct {
	Body        io.ReadSeekCloser
	FileName    string
	ContentType string
	Checksum    string
	ModTime     time.Time
}

type Service struct {
	repo   Repository
	covers storage.PublicStore
	files  storage.Store
}

func NewService(repo Repository, covers storage.PublicStore, files storage.Store) *Service {
	return &Service{repo: repo, covers: covers, files: files}
}

func (s *Service) CoverURL(key string) string {
	return s.covers.URL(key)
}

func (s *Service) List(ctx context.Context, actor auth.Identity, opts crud.ListOptions) (crud.Page[LibraryEntry], error) {
	return s.repo.ListOwned(ctx, actor.UserID, opts)
}

func (s *Service) Download(ctx context.Context, actor auth.Identity, gameID uint, count bool) (*Download, error) {
	e, err := s.repo.FindByGame(ctx, actor.UserID, gameID)
	if err != nil {
		return nil, err
	}
	if e.RevokedAt != nil {
		return nil, ErrRevoked
	}
	f := e.Game.File
	if f == nil {
		return nil, ErrNoFile
	}

	body, err := s.files.Open(ctx, f.ObjectKey)
	if err != nil {
		return nil, err
	}
	if count || e.DownloadCount == 0 {
		if err := s.repo.CountDownload(ctx, e.ID); err != nil {
			body.Close()
			return nil, err
		}
	}
	return &Download{
		Body:        body,
		FileName:    f.FileName,
		ContentType: f.ContentType,
		Checksum:    f.Checksum,
		ModTime:     f.UpdatedAt,
	}, nil
}

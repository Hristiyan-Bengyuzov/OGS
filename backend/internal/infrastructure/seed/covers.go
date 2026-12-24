package seed

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ogs/internal/game"
	"ogs/internal/storage"
)

const coverTimeout = 20 * time.Second

var _ Seeder = (*Covers)(nil)

var errOffline = errors.New("the image server cannot be reached")

type Covers struct {
	service *game.Service
	client  *http.Client
}

func NewCovers(service *game.Service) *Covers {
	return &Covers{service: service, client: &http.Client{Timeout: coverTimeout}}
}

func (s *Covers) Name() string {
	return "covers"
}

func (s *Covers) Seed(ctx context.Context) (int, error) {
	games, err := gamesByTitle(ctx, s.service)
	if err != nil {
		return 0, err
	}
	created := 0
	var failed []error
	for _, entry := range gameCatalog {
		g, ok := games[key(entry.title)]
		if !ok || g.Cover != nil {
			continue
		}
		image, err := s.download(ctx, coverBaseURL+entry.cover)
		if ctx.Err() != nil {
			return created, ctx.Err()
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("cover of %q: %w", entry.title, err))
			if errors.Is(err, errOffline) {
				break
			}
			continue
		}
		_, err = s.service.SetCover(ctx, g.ID, storage.Upload{
			Body:        bytes.NewReader(image),
			Size:        int64(len(image)),
			ContentType: http.DetectContentType(image),
		})
		if err != nil {
			return created, fmt.Errorf("cover of %q: %w", entry.title, err)
		}
		created++
	}
	if len(failed) > 0 {
		return created, fmt.Errorf("%w: %w", ErrIncomplete, errors.Join(failed...))
	}
	return created, nil
}

func (s *Covers) download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errOffline, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", url, res.Status)
	}
	image, err := io.ReadAll(io.LimitReader(res.Body, game.MaxCoverBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errOffline, err)
	}
	if len(image) > game.MaxCoverBytes {
		return nil, fmt.Errorf("%s is larger than %d bytes", url, game.MaxCoverBytes)
	}
	if !strings.HasPrefix(http.DetectContentType(image), "image/") {
		return nil, fmt.Errorf("%s is not an image", url)
	}
	return image, nil
}

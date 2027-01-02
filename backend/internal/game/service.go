package game

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ogs/internal/ai"
	"ogs/internal/game/dto"
	"ogs/internal/genre"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
	"ogs/internal/publisher"
	"ogs/internal/storage"
)

const (
	dateLayout      = "2006-01-02"
	defaultCurrency = "USD"

	MaxCoverBytes = 5 << 20
	MaxFileBytes  = 4 << 30

	maxFileNameBytes   = 255
	defaultContentType = "application/octet-stream"

	maxKeyNameBytes = 100
	maxKeyExtBytes  = 16

	suggestThreshold = 0.5
)

var coverExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type Publishers interface {
	GetByID(ctx context.Context, id uint) (*publisher.Publisher, error)
}

type Genres interface {
	List(ctx context.Context, opts crud.ListOptions) (crud.Page[genre.Genre], error)
}

type GenreSuggestion struct {
	Genre       genre.Genre
	Probability float64
	Suggested   bool
	Assigned    bool
}

type GenreSuggestions struct {
	Available bool
	Items     []GenreSuggestion
}

type suggestionState struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Service struct {
	repo       Repository
	publishers Publishers
	genres     Genres
	judge      ai.Judge
	covers     storage.PublicStore
	files      storage.Store
}

func NewService(repo Repository, publishers Publishers, genres Genres, judge ai.Judge, covers storage.PublicStore, files storage.Store) *Service {
	return &Service{repo: repo, publishers: publishers, genres: genres, judge: judge, covers: covers, files: files}
}

func (s *Service) CoverURL(key string) string {
	return s.covers.URL(key)
}

func (s *Service) List(ctx context.Context, filter dto.GameFilter, opts crud.ListOptions) (crud.Page[Game], error) {
	if filter.MinPrice != nil && filter.MaxPrice != nil && *filter.MinPrice > *filter.MaxPrice {
		return crud.Page[Game]{}, apperr.Validation(map[string]string{"maxPrice": "must be greater than or equal to minPrice"})
	}
	from, err := parseDate(filter.ReleasedFrom)
	if err != nil {
		return crud.Page[Game]{}, err
	}
	to, err := parseDate(filter.ReleasedTo)
	if err != nil {
		return crud.Page[Game]{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return crud.Page[Game]{}, apperr.Validation(map[string]string{"releasedTo": "must be on or after releasedFrom"})
	}
	return s.repo.ListFiltered(ctx, Filter{
		Search:       filter.Search,
		PublisherID:  filter.PublisherID,
		GenreID:      filter.GenreID,
		MinPrice:     filter.MinPrice,
		MaxPrice:     filter.MaxPrice,
		ReleasedFrom: from,
		ReleasedTo:   to,
	}, opts)
}

func (s *Service) ListByPublisher(ctx context.Context, publisherID uint, opts crud.ListOptions) (crud.Page[Game], error) {
	if _, err := s.publishers.GetByID(ctx, publisherID); err != nil {
		return crud.Page[Game]{}, err
	}
	return s.repo.ListFiltered(ctx, Filter{PublisherID: &publisherID}, opts)
}

func (s *Service) GetByID(ctx context.Context, id uint) (*Game, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.CreateGameRequest) (*Game, error) {
	g := &Game{}
	if err := s.apply(ctx, g, req.GameFields); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) Update(ctx context.Context, id uint, req dto.UpdateGameRequest) (*Game, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.apply(ctx, g, req.GameFields); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) SetCover(ctx context.Context, gameID uint, up storage.Upload) (*Game, error) {
	g, err := s.repo.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	ext, ok := coverExtensions[up.ContentType]
	if !ok {
		return nil, apperr.Validation(map[string]string{"cover": "must be a JPEG, PNG or WebP image"})
	}

	key := fmt.Sprintf("covers/%d/%s%s", gameID, randomName(), ext)
	if err := s.covers.Put(ctx, key, up.Body, up.Size, up.ContentType); err != nil {
		return nil, err
	}
	cover := &Cover{GameID: gameID, Object: storage.Object{ObjectKey: key, ContentType: up.ContentType, Size: up.Size}}
	oldKey, err := s.repo.SaveCover(ctx, cover)
	if err != nil {
		deleteObject(ctx, s.covers, key)
		return nil, err
	}
	if oldKey != "" {
		deleteObject(ctx, s.covers, oldKey)
	}
	g.Cover = cover
	return g, nil
}

func (s *Service) SetFile(ctx context.Context, gameID uint, up storage.Upload) (*Game, error) {
	g, err := s.repo.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}

	name := fileName(up.FileName, gameID)
	contentType := up.ContentType
	if contentType == "" {
		contentType = defaultContentType
	}
	key := fileKey(gameID, name)
	hash := sha256.New()
	var size byteCounter
	body := io.TeeReader(up.Body, io.MultiWriter(hash, &size))
	if err := s.files.Put(ctx, key, body, up.Size, contentType); err != nil {
		return nil, err
	}
	file := &File{
		GameID:   gameID,
		FileName: name,
		Checksum: hex.EncodeToString(hash.Sum(nil)),
		Object:   storage.Object{ObjectKey: key, ContentType: contentType, Size: int64(size)},
	}
	oldKey, err := s.repo.SaveFile(ctx, file)
	if err != nil {
		deleteObject(ctx, s.files, key)
		return nil, err
	}
	if oldKey != "" {
		deleteObject(ctx, s.files, oldKey)
	}
	g.File = file
	return g, nil
}

func (s *Service) SuggestGenres(ctx context.Context, gameID uint) (*GenreSuggestions, error) {
	g, err := s.repo.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.Description == "" {
		return nil, ErrNoDescription
	}
	genres, err := s.genres.List(ctx, crud.ListOptions{})
	if err != nil {
		return nil, err
	}
	result := &GenreSuggestions{Available: true, Items: []GenreSuggestion{}}
	if len(genres.Items) == 0 {
		return result, nil
	}

	questions := ai.Questions{Nouls: make(map[string]ai.Noul, len(genres.Items))}
	for _, gn := range genres.Items {
		questions.Nouls[genreQuestion(gn.ID)] = ai.Noul{
			Instructions: fmt.Sprintf("The game belongs to the %q genre", gn.Name),
		}
	}
	answers, err := s.judge.Ask(ctx, suggestionState{Title: g.Title, Description: g.Description}, questions)
	if err != nil {
		level := slog.LevelError
		if errors.Is(err, ai.ErrUnavailable) {
			level = slog.LevelWarn
		}
		slog.Log(ctx, level, "no genre suggestions from jev", "game", gameID, "error", err)
		result.Available = false
		return result, nil
	}

	assigned := make(map[uint]bool, len(g.Genres))
	for _, gn := range g.Genres {
		assigned[gn.ID] = true
	}
	for _, gn := range genres.Items {
		p := answers.Nouls[genreQuestion(gn.ID)]
		result.Items = append(result.Items, GenreSuggestion{
			Genre:       gn,
			Probability: p,
			Suggested:   p >= suggestThreshold,
			Assigned:    assigned[gn.ID],
		})
	}
	slices.SortStableFunc(result.Items, func(a, b GenreSuggestion) int {
		return cmp.Compare(b.Probability, a.Probability)
	})
	return result, nil
}

func (s *Service) apply(ctx context.Context, g *Game, in dto.GameFields) error {
	releaseDate, err := time.Parse(dateLayout, in.ReleaseDate)
	if err != nil {
		return fmt.Errorf("parse release date: %w", err)
	}

	p, err := s.publishers.GetByID(ctx, in.PublisherID)
	if errors.Is(err, publisher.ErrNotFound) {
		return apperr.Validation(map[string]string{"publisherId": "does not exist"})
	}
	if err != nil {
		return err
	}

	genres, err := s.repo.FindGenres(ctx, in.GenreIDs)
	if err != nil {
		return err
	}
	if len(genres) != len(in.GenreIDs) {
		return apperr.Validation(map[string]string{"genreIds": "contains a genre that does not exist"})
	}

	currency := in.Currency
	if currency == "" {
		currency = defaultCurrency
	}

	g.Title = in.Title
	g.Description = in.Description
	g.Price = *in.Price
	g.Currency = currency
	g.ReleaseDate = releaseDate
	g.AgeRating = in.AgeRating
	g.PublisherID = p.ID
	g.Publisher = *p
	g.Genres = genres
	return nil
}

type byteCounter int64

func (c *byteCounter) Write(p []byte) (int, error) {
	*c += byteCounter(len(p))
	return len(p), nil
}

func deleteObject(ctx context.Context, store storage.Store, key string) {
	if err := store.Delete(context.WithoutCancel(ctx), key); err != nil {
		slog.WarnContext(ctx, "delete stored object", "key", key, "error", err)
	}
}

func parseDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func genreQuestion(id uint) string {
	return fmt.Sprintf("genre_%d", id)
}

func randomName() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func fileName(name string, gameID uint) string {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || name == "/" {
		return fmt.Sprintf("game-%d", gameID)
	}
	for len(name) > maxFileNameBytes {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	return name
}

func fileKey(gameID uint, name string) string {
	return fmt.Sprintf("games/%d/%s/%s", gameID, randomName(), keySegment(name))
}

func keySegment(name string) string {
	s := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, name)
	if len(s) <= maxKeyNameBytes {
		return s
	}
	ext := path.Ext(s)
	if len(ext) > maxKeyExtBytes {
		ext = ""
	}
	return s[:maxKeyNameBytes-len(ext)] + ext
}

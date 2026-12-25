package guide

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"

	"ogs/internal/game"
	"ogs/internal/guide/dto"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/storage"
	"ogs/internal/user"
)

const MaxImageBytes = 5 << 20

var imageExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type Games interface {
	GetByID(ctx context.Context, id uint) (*game.Game, error)
}

type ShareLinks interface {
	Follow(ctx context.Context, link string) (string, error)
}

type Listing struct {
	Page  crud.Page[Guide]
	Votes map[uint]Votes
}

type Details struct {
	Guide *Guide
	Votes Votes
}

type Service struct {
	repo   Repository
	games  Games
	images storage.PublicStore
	links  ShareLinks
}

func NewService(repo Repository, games Games, images storage.PublicStore, links ShareLinks) *Service {
	return &Service{repo: repo, games: games, images: images, links: links}
}

func (s *Service) ImageURL(key string) string {
	return s.images.URL(key)
}

func (s *Service) FollowShareLink(ctx context.Context, link string) (string, error) {
	return s.links.Follow(ctx, link)
}

func (s *Service) ListByGame(ctx context.Context, gameID uint, filter dto.GuideFilter, opts crud.ListOptions) (*Listing, error) {
	if _, err := s.games.GetByID(ctx, gameID); err != nil {
		return nil, err
	}
	page, err := s.repo.ListByGame(ctx, gameID, Category(filter.Category), opts)
	if err != nil {
		return nil, err
	}
	ids := make([]uint, len(page.Items))
	for i := range page.Items {
		ids[i] = page.Items[i].ID
	}
	votes, err := s.repo.Votes(ctx, ids, 0)
	if err != nil {
		return nil, err
	}
	return &Listing{Page: page, Votes: votes}, nil
}

func (s *Service) Read(ctx context.Context, viewer auth.Identity, id uint) (*Details, error) {
	if err := s.repo.AddView(ctx, id); err != nil {
		return nil, err
	}
	return s.details(ctx, viewer, id)
}

func (s *Service) Create(ctx context.Context, actor auth.Identity, gameID uint, req dto.CreateGuideRequest) (*Details, error) {
	if _, err := s.games.GetByID(ctx, gameID); err != nil {
		return nil, err
	}
	owns, err := s.repo.OwnsGame(ctx, actor.UserID, gameID)
	if err != nil {
		return nil, err
	}
	if !owns {
		return nil, ErrNotOwner
	}
	g := &Guide{AuthorID: actor.UserID, GameID: gameID, Title: req.Title, Category: Category(req.Category)}
	if err := s.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	return s.details(ctx, actor, g.ID)
}

func (s *Service) Update(ctx context.Context, actor auth.Identity, id uint, req dto.UpdateGuideRequest) (*Details, error) {
	g, err := s.authored(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	g.Title = req.Title
	g.Category = Category(req.Category)
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	return s.details(ctx, actor, id)
}

func (s *Service) Delete(ctx context.Context, actor auth.Identity, id uint) error {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if g.AuthorID != actor.UserID && !isAdministrator(actor) {
		return ErrNotAuthor
	}
	keys, err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	s.deleteObjects(ctx, keys...)
	return nil
}

func (s *Service) CreateSection(ctx context.Context, actor auth.Identity, guideID uint, req dto.CreateSectionRequest) (*Section, error) {
	if _, err := s.authored(ctx, actor, guideID); err != nil {
		return nil, err
	}
	var position int
	if req.Position != nil {
		position = *req.Position
	} else {
		next, err := s.repo.NextSectionPosition(ctx, guideID)
		if err != nil {
			return nil, err
		}
		position = next
	}
	sec := &Section{GuideID: guideID, Position: position, Title: req.Title, Body: req.Body}
	if err := s.repo.CreateSection(ctx, sec); err != nil {
		return nil, err
	}
	sec.Images = []Image{}
	return sec, nil
}

func (s *Service) UpdateSection(ctx context.Context, actor auth.Identity, guideID, sectionID uint, req dto.UpdateSectionRequest) (*Section, error) {
	sec, err := s.section(ctx, actor, guideID, sectionID)
	if err != nil {
		return nil, err
	}
	sec.Title = req.Title
	sec.Body = req.Body
	sec.Position = *req.Position
	if err := s.repo.UpdateSection(ctx, sec); err != nil {
		return nil, err
	}
	return sec, nil
}

func (s *Service) DeleteSection(ctx context.Context, actor auth.Identity, guideID, sectionID uint) error {
	sec, err := s.section(ctx, actor, guideID, sectionID)
	if err != nil {
		return err
	}
	keys, err := s.repo.DeleteSection(ctx, sec.ID)
	if err != nil {
		return err
	}
	s.deleteObjects(ctx, keys...)
	return nil
}

func (s *Service) CheckSection(ctx context.Context, actor auth.Identity, guideID, sectionID uint) error {
	_, err := s.section(ctx, actor, guideID, sectionID)
	return err
}

func (s *Service) AddImage(ctx context.Context, actor auth.Identity, guideID, sectionID uint, up storage.Upload) (*Image, error) {
	sec, err := s.section(ctx, actor, guideID, sectionID)
	if err != nil {
		return nil, err
	}
	ext, ok := imageExtensions[up.ContentType]
	if !ok {
		return nil, apperr.Validation(map[string]string{"image": "must be a JPEG, PNG, WebP or GIF image"})
	}
	position, err := s.repo.NextImagePosition(ctx, sec.ID)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("guides/%d/%s%s", guideID, randomName(), ext)
	if err := s.images.Put(ctx, key, up.Body, up.Size, up.ContentType); err != nil {
		return nil, err
	}
	img := &Image{SectionID: sec.ID, Position: position, Object: storage.Object{ObjectKey: key, ContentType: up.ContentType, Size: up.Size}}
	if err := s.repo.CreateImage(ctx, img); err != nil {
		s.deleteObjects(ctx, key)
		return nil, err
	}
	return img, nil
}

func (s *Service) MoveImage(ctx context.Context, actor auth.Identity, guideID, sectionID, imageID uint, req dto.MoveImageRequest) (*Image, error) {
	img, err := s.image(ctx, actor, guideID, sectionID, imageID)
	if err != nil {
		return nil, err
	}
	img.Position = *req.Position
	if err := s.repo.MoveImage(ctx, img); err != nil {
		return nil, err
	}
	return img, nil
}

func (s *Service) DeleteImage(ctx context.Context, actor auth.Identity, guideID, sectionID, imageID uint) error {
	img, err := s.image(ctx, actor, guideID, sectionID, imageID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteImage(ctx, img.ID); err != nil {
		return err
	}
	s.deleteObjects(ctx, img.ObjectKey)
	return nil
}

func (s *Service) Vote(ctx context.Context, actor auth.Identity, guideID uint, req dto.VoteRequest) (Votes, error) {
	g, err := s.repo.GetByID(ctx, guideID)
	if err != nil {
		return Votes{}, err
	}
	if g.AuthorID == actor.UserID {
		return Votes{}, ErrOwnGuide
	}
	if err := s.repo.SaveVote(ctx, &Vote{GuideID: guideID, UserID: actor.UserID, Helpful: *req.Helpful}); err != nil {
		return Votes{}, err
	}
	votes, err := s.repo.Votes(ctx, []uint{guideID}, actor.UserID)
	if err != nil {
		return Votes{}, err
	}
	return votes[guideID], nil
}

func (s *Service) Unvote(ctx context.Context, actor auth.Identity, guideID uint) error {
	if _, err := s.repo.GetByID(ctx, guideID); err != nil {
		return err
	}
	return s.repo.DeleteVote(ctx, guideID, actor.UserID)
}

func (s *Service) details(ctx context.Context, viewer auth.Identity, id uint) (*Details, error) {
	g, err := s.repo.GetDetails(ctx, id)
	if err != nil {
		return nil, err
	}
	votes, err := s.repo.Votes(ctx, []uint{id}, viewer.UserID)
	if err != nil {
		return nil, err
	}
	return &Details{Guide: g, Votes: votes[id]}, nil
}

func (s *Service) authored(ctx context.Context, actor auth.Identity, id uint) (*Guide, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if g.AuthorID != actor.UserID {
		return nil, ErrNotAuthor
	}
	return g, nil
}

func (s *Service) section(ctx context.Context, actor auth.Identity, guideID, sectionID uint) (*Section, error) {
	if _, err := s.authored(ctx, actor, guideID); err != nil {
		return nil, err
	}
	return s.repo.GetSection(ctx, guideID, sectionID)
}

func (s *Service) image(ctx context.Context, actor auth.Identity, guideID, sectionID, imageID uint) (*Image, error) {
	sec, err := s.section(ctx, actor, guideID, sectionID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetImage(ctx, sec.ID, imageID)
}

func (s *Service) deleteObjects(ctx context.Context, keys ...string) {
	for _, key := range keys {
		if err := s.images.Delete(context.WithoutCancel(ctx), key); err != nil {
			slog.WarnContext(ctx, "delete stored object", "key", key, "error", err)
		}
	}
}

func randomName() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func isAdministrator(actor auth.Identity) bool {
	return actor.Role == string(user.RoleAdministrator)
}

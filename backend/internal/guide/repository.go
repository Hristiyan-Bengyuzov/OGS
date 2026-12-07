package guide

import (
	"context"

	"ogs/internal/platform/crud"
)

type Votes struct {
	Helpful    int64
	NotHelpful int64
	Mine       *bool
}

type Repository interface {
	ListByGame(ctx context.Context, gameID uint, category Category, opts crud.ListOptions) (crud.Page[Guide], error)
	GetByID(ctx context.Context, id uint) (*Guide, error)
	GetDetails(ctx context.Context, id uint) (*Guide, error)
	AddView(ctx context.Context, id uint) error
	Votes(ctx context.Context, guideIDs []uint, viewerID uint) (map[uint]Votes, error)
	OwnsGame(ctx context.Context, userID, gameID uint) (bool, error)
	Create(ctx context.Context, g *Guide) error
	Update(ctx context.Context, g *Guide) error
	Delete(ctx context.Context, id uint) (imageKeys []string, err error)
	GetSection(ctx context.Context, guideID, sectionID uint) (*Section, error)
	NextSectionPosition(ctx context.Context, guideID uint) (int, error)
	CreateSection(ctx context.Context, s *Section) error
	UpdateSection(ctx context.Context, s *Section) error
	DeleteSection(ctx context.Context, id uint) (imageKeys []string, err error)
	GetImage(ctx context.Context, sectionID, imageID uint) (*Image, error)
	NextImagePosition(ctx context.Context, sectionID uint) (int, error)
	CreateImage(ctx context.Context, img *Image) error
	MoveImage(ctx context.Context, img *Image) error
	DeleteImage(ctx context.Context, id uint) error
	SaveVote(ctx context.Context, v *Vote) error
	DeleteVote(ctx context.Context, guideID, userID uint) error
}

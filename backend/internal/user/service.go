package user

import (
	"context"
	"errors"
	"strings"
	"time"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/platform/validation"
	"ogs/internal/user/dto"
)

type Tokens interface {
	Issue(userID uint) (auth.Token, error)
	Revoke(ctx context.Context, tokenID string, expiresAt time.Time) error
}

type Service struct {
	repo   Repository
	tokens Tokens
}

func NewService(repo Repository, tokens Tokens) *Service {
	return &Service{repo: repo, tokens: tokens}
}

func (s *Service) Register(ctx context.Context, req dto.RegisterRequest) (*User, error) {
	return s.create(ctx, req.Email, req.Password, req.FirstName, req.LastName, RoleCustomer)
}

func (s *Service) Login(ctx context.Context, req dto.LoginRequest) (*User, auth.Token, error) {
	u, err := s.repo.GetByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, ErrNotFound) {
		auth.CheckPassword("", req.Password)
		return nil, auth.Token{}, ErrInvalidCredentials
	}
	if err != nil {
		return nil, auth.Token{}, err
	}
	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		return nil, auth.Token{}, ErrInvalidCredentials
	}
	token, err := s.tokens.Issue(u.ID)
	if err != nil {
		return nil, auth.Token{}, err
	}
	return u, token, nil
}

func (s *Service) Logout(ctx context.Context, actor auth.Identity) error {
	return s.tokens.Revoke(ctx, actor.TokenID, actor.ExpiresAt)
}

func (s *Service) Role(ctx context.Context, userID uint) (string, error) {
	u, err := s.repo.GetByID(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return "", auth.ErrInvalidToken
	}
	if err != nil {
		return "", err
	}
	return string(u.Role), nil
}

func (s *Service) List(ctx context.Context, filter dto.UserFilter, opts crud.ListOptions) (crud.Page[User], error) {
	return s.repo.ListFiltered(ctx, Filter{
		Email:     filter.Email,
		FirstName: filter.FirstName,
		LastName:  filter.LastName,
		Role:      Role(filter.Role),
	}, opts)
}

func (s *Service) GetByID(ctx context.Context, actor auth.Identity, id uint) (*User, error) {
	if err := authorizeAccount(actor, id); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.CreateUserRequest) (*User, error) {
	return s.create(ctx, req.Email, req.Password, req.FirstName, req.LastName, Role(req.Role))
}

func (s *Service) SeedAdministrator(ctx context.Context, req dto.CreateUserRequest) (*User, error) {
	req.Role = string(RoleAdministrator)
	if err := validation.Struct(&req); err != nil {
		return nil, err
	}
	n, err := s.repo.CountByRole(ctx, RoleAdministrator)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, nil
	}
	return s.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, actor auth.Identity, id uint, req dto.UpdateUserRequest) (*User, error) {
	if err := authorizeAccount(actor, id); err != nil {
		return nil, err
	}
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if role := Role(req.Role); role != "" && role != u.Role {
		if !isAdministrator(actor) {
			return nil, ErrRoleChange
		}
		if u.Role == RoleAdministrator {
			if err := s.ensureAnotherAdministrator(ctx); err != nil {
				return nil, err
			}
		}
		u.Role = role
	}
	if req.Password != "" {
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = hash
	}
	u.Email = normalizeEmail(req.Email)
	u.FirstName = req.FirstName
	u.LastName = req.LastName

	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) Delete(ctx context.Context, actor auth.Identity, id uint) error {
	if err := authorizeAccount(actor, id); err != nil {
		return err
	}
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if u.Role == RoleAdministrator {
		if err := s.ensureAnotherAdministrator(ctx); err != nil {
			return err
		}
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) create(ctx context.Context, email, password, firstName, lastName string, role Role) (*User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &User{
		Email:        normalizeEmail(email),
		PasswordHash: hash,
		FirstName:    firstName,
		LastName:     lastName,
		Role:         role,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) ensureAnotherAdministrator(ctx context.Context) error {
	n, err := s.repo.CountByRole(ctx, RoleAdministrator)
	if err != nil {
		return err
	}
	if n <= 1 {
		return ErrLastAdministrator
	}
	return nil
}

func authorizeAccount(actor auth.Identity, id uint) error {
	if actor.UserID != id && !isAdministrator(actor) {
		return ErrNotOwnAccount
	}
	return nil
}

func isAdministrator(actor auth.Identity) bool {
	return actor.Role == string(RoleAdministrator)
}

func normalizeEmail(email string) string {
	return strings.ToLower(email)
}

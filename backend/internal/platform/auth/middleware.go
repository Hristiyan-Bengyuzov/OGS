package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"ogs/internal/platform/apperr"
	"ogs/internal/platform/httpx"
)

var (
	ErrUnauthenticated = apperr.Unauthorized("authentication required")
	ErrInvalidToken    = apperr.Unauthorized("invalid or expired token")
	ErrForbidden       = apperr.Forbidden("you do not have permission to perform this action")
)

type Identity struct {
	UserID    uint
	Role      string
	TokenID   string
	ExpiresAt time.Time
}

type Users interface {
	Role(ctx context.Context, userID uint) (string, error)
}

type contextKey struct{}

type invalidTokenKey struct{}

func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(contextKey{}).(Identity)
	return id, ok
}

func Authenticate(tokens *Tokens, users Users) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				next.ServeHTTP(w, r)
				return
			}
			id, err := identify(r.Context(), tokens, users, header)
			if errors.Is(err, ErrInvalidToken) {
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), invalidTokenKey{}, true)))
				return
			}
			if err != nil {
				httpx.Error(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithIdentity(r.Context(), id)))
		})
	}
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := FromContext(r.Context()); !ok {
			unauthenticated(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := FromContext(r.Context())
			if !ok {
				unauthenticated(w, r)
				return
			}
			if !slices.Contains(roles, id.Role) {
				httpx.Error(w, r, ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func identify(ctx context.Context, tokens *Tokens, users Users, header string) (Identity, error) {
	scheme, value, ok := strings.Cut(header, " ")
	value = strings.TrimSpace(value)
	if !ok || !strings.EqualFold(scheme, "Bearer") || value == "" {
		return Identity{}, ErrInvalidToken
	}
	claims, err := tokens.Parse(ctx, value)
	if err != nil {
		return Identity{}, err
	}
	role, err := users.Role(ctx, claims.UserID)
	if err != nil {
		return Identity{}, err
	}
	return Identity{UserID: claims.UserID, Role: role, TokenID: claims.TokenID, ExpiresAt: claims.ExpiresAt}, nil
}

func unauthenticated(w http.ResponseWriter, r *http.Request) {
	err := ErrUnauthenticated
	if invalid, _ := r.Context().Value(invalidTokenKey{}).(bool); invalid {
		err = ErrInvalidToken
	}
	w.Header().Set("WWW-Authenticate", `Bearer realm="ogs"`)
	httpx.Error(w, r, err)
}

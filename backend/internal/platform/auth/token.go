package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const MinSecretLength = 32

type Token struct {
	Value     string
	ExpiresAt time.Time
}

type Claims struct {
	UserID    uint
	TokenID   string
	ExpiresAt time.Time
}

type Revocations interface {
	Revoke(ctx context.Context, tokenID string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, tokenID string) (bool, error)
}

type Tokens struct {
	secret  []byte
	ttl     time.Duration
	mu      sync.Mutex
	revoked map[string]time.Time
}

func NewTokens(secret string, ttl time.Duration) (*Tokens, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("jwt secret must be at least %d characters", MinSecretLength)
	}
	if ttl <= 0 {
		return nil, errors.New("jwt ttl must be positive")
	}
	return &Tokens{secret: []byte(secret), ttl: ttl, revoked: map[string]time.Time{}}, nil
}

func (t *Tokens) Issue(userID uint) (Token, error) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return Token{}, fmt.Errorf("generate token id: %w", err)
	}
	now := time.Now()
	expiresAt := now.Add(t.ttl).Truncate(time.Second)
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatUint(uint64(userID), 10),
		ID:        hex.EncodeToString(id),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	value, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return Token{}, fmt.Errorf("sign token: %w", err)
	}
	return Token{Value: value, ExpiresAt: expiresAt}, nil
}

func (t *Tokens) Parse(value string) (Claims, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(value, &claims, func(*jwt.Token) (any, error) {
		return t.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || claims.ID == "" {
		return Claims{}, ErrInvalidToken
	}
	userID, err := strconv.ParseUint(claims.Subject, 10, 0)
	if err != nil || userID == 0 {
		return Claims{}, ErrInvalidToken
	}
	if t.isRevoked(claims.ID) {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: uint(userID), TokenID: claims.ID, ExpiresAt: claims.ExpiresAt.Time}, nil
}

func (t *Tokens) Revoke(tokenID string, expiresAt time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	for id, exp := range t.revoked {
		if now.After(exp) {
			delete(t.revoked, id)
		}
	}
	if now.Before(expiresAt) {
		t.revoked[tokenID] = expiresAt
	}
}

func (t *Tokens) isRevoked(tokenID string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.revoked[tokenID]
	return ok
}

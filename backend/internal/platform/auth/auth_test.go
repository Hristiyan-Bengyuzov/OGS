package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testSecret = "0123456789abcdef0123456789abcdef"

type memoryRevocations struct {
	ids map[string]time.Time
	err error
}

func (m *memoryRevocations) Revoke(_ context.Context, id string, expiresAt time.Time) error {
	m.ids[id] = expiresAt
	return m.err
}

func (m *memoryRevocations) IsRevoked(_ context.Context, id string) (bool, error) {
	_, ok := m.ids[id]
	return ok, m.err
}

type fixedRole struct {
	role string
	err  error
}

func (f fixedRole) Role(context.Context, uint) (string, error) {
	return f.role, f.err
}

func newTestTokens(t *testing.T, secret string, revocations Revocations) *Tokens {
	t.Helper()
	tokens, err := NewTokens(secret, time.Hour, revocations)
	if err != nil {
		t.Fatal(err)
	}
	return tokens
}

func issue(t *testing.T, tokens *Tokens) string {
	t.Helper()
	token, err := tokens.Issue(7)
	if err != nil {
		t.Fatal(err)
	}
	return token.Value
}

func TestNewTokensRejectsWeakSettings(t *testing.T) {
	if _, err := NewTokens("short", time.Hour, nil); err == nil {
		t.Error("a short secret was accepted")
	}
	if _, err := NewTokens(testSecret, 0, nil); err == nil {
		t.Error("a zero lifetime was accepted")
	}
}

func TestParseReturnsTheIssuedUser(t *testing.T) {
	tokens := newTestTokens(t, testSecret, &memoryRevocations{ids: map[string]time.Time{}})
	claims, err := tokens.Parse(t.Context(), issue(t, tokens))
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 7 || claims.TokenID == "" {
		t.Errorf("got claims %+v", claims)
	}
}

func TestParseRejectsBadTokens(t *testing.T) {
	revocations := &memoryRevocations{ids: map[string]time.Time{}}
	tokens := newTestTokens(t, testSecret, revocations)
	other := newTestTokens(t, strings.Repeat("x", MinSecretLength), revocations)
	expired := &Tokens{secret: []byte(testSecret), ttl: -time.Hour, revocations: revocations}

	for name, value := range map[string]string{
		"empty":        "",
		"not a token":  "abc",
		"other secret": issue(t, other),
		"expired":      issue(t, expired),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := tokens.Parse(t.Context(), value); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("got error %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestLogoutIsSeenByEveryInstance(t *testing.T) {
	shared := &memoryRevocations{ids: map[string]time.Time{}}
	first, second := newTestTokens(t, testSecret, shared), newTestTokens(t, testSecret, shared)
	value := issue(t, first)

	claims, err := second.Parse(t.Context(), value)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Revoke(t.Context(), claims.TokenID, claims.ExpiresAt); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Parse(t.Context(), value); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("got error %v, want ErrInvalidToken", err)
	}
}

func TestProtectedRoutes(t *testing.T) {
	working := &memoryRevocations{ids: map[string]time.Time{}}
	broken := &memoryRevocations{ids: map[string]time.Time{}, err: errors.New("database is down")}

	for name, tc := range map[string]struct {
		revocations *memoryRevocations
		users       fixedRole
		header      func(token string) string
		want        int
	}{
		"right role":       {working, fixedRole{role: "administrator"}, func(v string) string { return "Bearer " + v }, http.StatusOK},
		"wrong role":       {working, fixedRole{role: "customer"}, func(v string) string { return "Bearer " + v }, http.StatusForbidden},
		"no token":         {working, fixedRole{role: "administrator"}, func(string) string { return "" }, http.StatusUnauthorized},
		"other scheme":     {working, fixedRole{role: "administrator"}, func(v string) string { return "Basic " + v }, http.StatusUnauthorized},
		"deleted user":     {working, fixedRole{err: ErrInvalidToken}, func(v string) string { return "Bearer " + v }, http.StatusUnauthorized},
		"revocations down": {broken, fixedRole{role: "administrator"}, func(v string) string { return "Bearer " + v }, http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			tokens := newTestTokens(t, testSecret, tc.revocations)
			ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
			handler := Authenticate(tokens, tc.users)(RequireRole("administrator")(ok))

			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if header := tc.header(issue(t, tokens)); header != "" {
				r.Header.Set("Authorization", header)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Errorf("got status %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestPasswords(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "correct horse") {
		t.Error("the right password was rejected")
	}
	if CheckPassword(hash, "wrong") || CheckPassword("", "ogs-dummy-password") {
		t.Error("a wrong password was accepted")
	}
	if _, err := HashPassword(strings.Repeat("a", maxPasswordBytes+1)); err == nil {
		t.Error("a password that bcrypt cannot hash was accepted")
	}
}

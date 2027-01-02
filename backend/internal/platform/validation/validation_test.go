package validation

import (
	"errors"
	"testing"

	"ogs/internal/platform/apperr"
)

type page struct {
	Address string `json:"address" validate:"omitempty,http_url,max=40"`
}

func TestWebAddresses(t *testing.T) {
	const notWeb = "must be a web address starting with http:// or https://"
	for name, tc := range map[string]struct{ address, want string }{
		"empty":                 {"", ""},
		"http":                  {"http://example.com", ""},
		"https":                 {"https://example.com/a?b=c#d", ""},
		"upper case https":      {"HTTPS://Example.com", ""},
		"port":                  {"http://localhost:9000/logo.png", ""},
		"javascript":            {"javascript:alert(1)", notWeb},
		"upper case javascript": {"JavaScript:alert(1)", notWeb},
		"javascript with host":  {"javascript://example.com/%0aalert(1)", notWeb},
		"data":                  {"data:text/html,<b>hi</b>", notWeb},
		"ftp":                   {"ftp://example.com/logo.png", notWeb},
		"file":                  {"file:///etc/passwd", notWeb},
		"no scheme":             {"www.example.com", notWeb},
		"scheme relative":       {"//example.com", notWeb},
		"no host":               {"https://", notWeb},
		"no slashes":            {"https:example.com", notWeb},
		"path without host":     {"https:///logo.png", notWeb},
		"too long":              {"https://example.com/12345678901234567890123", "must be at most 40 characters"},
	} {
		t.Run(name, func(t *testing.T) {
			err := Struct(page{Address: tc.address})
			if tc.want == "" {
				if err != nil {
					t.Fatalf("got error %v for %q", err, tc.address)
				}
				return
			}
			var appErr *apperr.Error
			if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalid {
				t.Fatalf("got error %v for %q, want an invalid request", err, tc.address)
			}
			if got := appErr.Fields["address"]; got != tc.want {
				t.Errorf("got message %q for %q, want %q", got, tc.address, tc.want)
			}
		})
	}
}

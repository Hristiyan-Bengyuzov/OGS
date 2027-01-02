package dto

import (
	"errors"
	"testing"

	"ogs/internal/platform/apperr"
	"ogs/internal/platform/validation"
)

func TestPublisherAddresses(t *testing.T) {
	const script = "javascript:alert(1)"
	for name, req := range map[string]any{
		"create": CreatePublisherRequest{Name: "Valve", Website: script, LogoURL: script},
		"update": UpdatePublisherRequest{Name: "Valve", Website: script, LogoURL: script},
	} {
		t.Run(name, func(t *testing.T) {
			var appErr *apperr.Error
			if err := validation.Struct(req); !errors.As(err, &appErr) {
				t.Fatalf("got error %v, want an invalid request", err)
			}
			for _, field := range []string{"website", "logoUrl"} {
				if appErr.Fields[field] == "" {
					t.Errorf("%s accepted %q", field, script)
				}
			}
		})
	}
	for name, req := range map[string]any{
		"create":            CreatePublisherRequest{Name: "Valve", Website: "https://www.valvesoftware.com", LogoURL: "http://example.com/valve.png"},
		"update":            UpdatePublisherRequest{Name: "Valve", Website: "https://www.valvesoftware.com", LogoURL: "http://example.com/valve.png"},
		"without addresses": CreatePublisherRequest{Name: "Valve"},
	} {
		t.Run(name+" accepted", func(t *testing.T) {
			if err := validation.Struct(req); err != nil {
				t.Errorf("got error %v", err)
			}
		})
	}
}

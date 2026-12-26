package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
)

type body struct {
	Name string `json:"name" validate:"required,max=5"`
}

type query struct {
	Search string `query:"search" validate:"max=5"`
	Min    *int64 `query:"min" validate:"omitempty,min=0"`
}

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalid {
		t.Fatalf("got error %v, want an invalid request", err)
	}
	return appErr.Fields
}

func TestDecodeTrimsAndValidates(t *testing.T) {
	var dst body
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"  Ana "}`))
	if err := Decode(httptest.NewRecorder(), r, &dst); err != nil {
		t.Fatal(err)
	}
	if dst.Name != "Ana" {
		t.Errorf("got name %q", dst.Name)
	}
}

func TestDecodeRejectsBadBodies(t *testing.T) {
	for name, tc := range map[string]struct{ json, field string }{
		"empty":         {``, ""},
		"not json":      {`{`, ""},
		"two objects":   {`{"name":"a"}{}`, ""},
		"blank name":    {`{"name":"  "}`, "name"},
		"too long":      {`{"name":"abcdef"}`, "name"},
		"wrong type":    {`{"name":1}`, "name"},
		"unknown field": {`{"name":"a","role":"administrator"}`, "role"},
	} {
		t.Run(name, func(t *testing.T) {
			var dst body
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.json))
			fields := fieldsOf(t, Decode(httptest.NewRecorder(), r, &dst))
			if tc.field != "" && fields[tc.field] == "" {
				t.Errorf("field %q is not reported in %v", tc.field, fields)
			}
		})
	}
}

func TestDecodeQuery(t *testing.T) {
	var dst query
	if err := DecodeQuery(httptest.NewRequest(http.MethodGet, "/?search=rpg&min=0", nil), &dst); err != nil {
		t.Fatal(err)
	}
	if dst.Search != "rpg" || dst.Min == nil || *dst.Min != 0 {
		t.Errorf("got %+v", dst)
	}

	fields := fieldsOf(t, DecodeQuery(httptest.NewRequest(http.MethodGet, "/?search=toolong&min=x", nil), &query{}))
	if fields["search"] == "" || fields["min"] == "" {
		t.Errorf("both problems should be reported, got %v", fields)
	}
}

func TestParseListOptions(t *testing.T) {
	opts, err := ParseListOptions(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	if opts.Limit != crud.DefaultLimit || opts.Offset != 0 || opts.Order != crud.Asc {
		t.Errorf("got defaults %+v", opts)
	}

	_, err = ParseListOptions(httptest.NewRequest(http.MethodGet, "/?limit=0&offset=-1&order=up", nil))
	if fields := fieldsOf(t, err); len(fields) != 3 {
		t.Errorf("got %v, want three problems", fields)
	}
}

func TestErrorHidesInternalDetails(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	w := httptest.NewRecorder()
	Error(w, r, errors.New("password=secret"))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "secret") {
		t.Errorf("got %d %s", w.Code, w.Body)
	}

	w = httptest.NewRecorder()
	Error(w, r, apperr.Conflict("taken"))
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "taken") {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
}

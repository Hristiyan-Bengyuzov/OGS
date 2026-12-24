package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
	"ogs/internal/platform/validation"

	"github.com/go-chi/chi/v5"
)

const maxBodyBytes = 1 << 20

type ErrorResponse struct {
	Error  string            `json:"error" example:"validation failed"`
	Fields map[string]string `json:"fields,omitempty"`
} // @name ErrorResponse

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "error", err)
	}
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		JSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
		return
	}
	JSON(w, status(appErr.Kind), ErrorResponse{Error: appErr.Message, Fields: appErr.Fields})
}

func status(kind apperr.Kind) int {
	switch kind {
	case apperr.KindInvalid:
		return http.StatusBadRequest
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperr.Invalid("request body must contain a single JSON object", nil)
	}
	trimStrings(reflect.ValueOf(dst))
	return validation.Struct(dst)
}

func decodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	var maxErr *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		return apperr.Invalid("request body is required", nil)
	case errors.As(err, &typeErr) && typeErr.Field != "":
		return apperr.Validation(map[string]string{typeErr.Field: "must be " + jsonType(typeErr.Type.Kind())})
	case errors.As(err, &maxErr):
		return apperr.Invalid("request body must be at most "+strconv.FormatInt(maxErr.Limit/1024, 10)+" KB", nil)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return apperr.Validation(map[string]string{field: "is not allowed"})
	default:
		return apperr.Invalid("request body is not valid JSON", nil)
	}
}

func jsonType(kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Slice, reflect.Array:
		return "an array"
	case reflect.Map, reflect.Struct:
		return "an object"
	default:
		return "a number"
	}
}

func ParamID(r *http.Request, name string) (uint, error) {
	id, err := strconv.ParseUint(chi.URLParam(r, name), 10, 0)
	if err != nil || id == 0 {
		return 0, apperr.Invalid(name+" must be a positive integer", nil)
	}
	return uint(id), nil
}

func ParseListOptions(r *http.Request) (crud.ListOptions, error) {
	q := r.URL.Query()
	opts := crud.ListOptions{
		Limit:   crud.DefaultLimit,
		OrderBy: q.Get("orderBy"),
		Order:   crud.Asc,
	}
	fields := map[string]string{}

	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > crud.MaxLimit {
			fields["limit"] = "must be between 1 and " + strconv.Itoa(crud.MaxLimit)
		}
		opts.Limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			fields["offset"] = "must be 0 or greater"
		}
		opts.Offset = n
	}
	if v := q.Get("order"); v != "" {
		opts.Order = crud.SortOrder(v)
		if opts.Order != crud.Asc && opts.Order != crud.Desc {
			fields["order"] = "must be one of: asc, desc"
		}
	}

	if len(fields) > 0 {
		return crud.ListOptions{}, apperr.Validation(fields)
	}
	return opts, nil
}

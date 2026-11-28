package httpx

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"ogs/internal/platform/apperr"
)

const (
	multipartMemory   = 1 << 20
	multipartOverhead = 1 << 20
	sniffBytes        = 512
)

var errInvalidMultipart = apperr.Invalid("request body is not a valid multipart form", nil)

type File struct {
	multipart.File
	Name        string
	Size        int64
	ContentType string
	form        *multipart.Form
}

func (f *File) Close() error {
	err := f.File.Close()
	if f.form != nil {
		err = errors.Join(err, f.form.RemoveAll())
	}
	return err
}

func FormFile(w http.ResponseWriter, r *http.Request, field string, maxBytes int64) (*File, error) {
	if err := limitUpload(w, r, field, maxBytes); err != nil {
		return nil, err
	}
	if err := r.ParseMultipartForm(multipartMemory); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, tooLarge(field, maxBytes)
		}
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			return nil, fmt.Errorf("store uploaded file: %w", err)
		}
		return nil, errInvalidMultipart
	}

	headers := r.MultipartForm.File[field]
	if len(headers) == 0 {
		r.MultipartForm.RemoveAll()
		return nil, apperr.Validation(map[string]string{field: "is required"})
	}
	if len(headers) > 1 {
		r.MultipartForm.RemoveAll()
		return nil, apperr.Validation(map[string]string{field: "must be a single file"})
	}
	header := headers[0]
	if header.Size == 0 {
		r.MultipartForm.RemoveAll()
		return nil, apperr.Validation(map[string]string{field: "must not be empty"})
	}
	if header.Size > maxBytes {
		r.MultipartForm.RemoveAll()
		return nil, tooLarge(field, maxBytes)
	}

	file, err := header.Open()
	if err != nil {
		r.MultipartForm.RemoveAll()
		return nil, fmt.Errorf("open uploaded file: %w", err)
	}
	f := &File{
		File: file,
		Name: baseName(header.Filename),
		Size: header.Size,
		form: r.MultipartForm,
	}

	head := make([]byte, sniffBytes)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		f.Close()
		return nil, fmt.Errorf("read uploaded file: %w", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil, fmt.Errorf("rewind uploaded file: %w", err)
	}
	f.ContentType = http.DetectContentType(head[:n])
	return f, nil
}

func limitUpload(w http.ResponseWriter, r *http.Request, field string, maxBytes int64) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		return apperr.Invalid("request body must be multipart/form-data", nil)
	}
	if r.ContentLength > maxBytes+multipartOverhead {
		return tooLarge(field, maxBytes)
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+multipartOverhead)
	return nil
}

func baseName(name string) string {
	return filepath.Base(strings.ReplaceAll(name, `\`, "/"))
}

func tooLarge(field string, maxBytes int64) error {
	return apperr.Validation(map[string]string{field: "must be at most " + formatBytes(maxBytes)})
}

func formatBytes(n int64) string {
	switch {
	case n >= 1<<30 && n%(1<<30) == 0:
		return fmt.Sprintf("%d GB", n>>30)
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MB", n>>20)
	case n >= 1<<10 && n%(1<<10) == 0:
		return fmt.Sprintf("%d KB", n>>10)
	default:
		return fmt.Sprintf("%d bytes", n)
	}
}

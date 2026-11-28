package httpx

import (
	"bufio"
	"errors"
	"io"
	"mime/multipart"
	"net/http"

	"ogs/internal/platform/apperr"
)

type FileStream struct {
	Name        string
	ContentType string
	part        *multipart.Part
	body        *bufio.Reader
	field       string
	maxBytes    int64
	read        int64
}

func StreamFile(w http.ResponseWriter, r *http.Request, field string, maxBytes int64) (*FileStream, error) {
	if err := limitUpload(w, r, field, maxBytes); err != nil {
		return nil, err
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, errInvalidMultipart
	}

	part, err := nextFilePart(mr, field, maxBytes)
	if err != nil {
		return nil, err
	}

	body := bufio.NewReaderSize(part, sniffBytes)
	head, err := body.Peek(sniffBytes)
	if err != nil && err != io.EOF {
		part.Close()
		return nil, readError(err, field, maxBytes)
	}
	if len(head) == 0 {
		part.Close()
		return nil, apperr.Validation(map[string]string{field: "must not be empty"})
	}

	return &FileStream{
		Name:        baseName(part.FileName()),
		ContentType: http.DetectContentType(head),
		part:        part,
		body:        body,
		field:       field,
		maxBytes:    maxBytes,
	}, nil
}

func (s *FileStream) Read(p []byte) (int, error) {
	n, err := s.body.Read(p)
	s.read += int64(n)
	if s.read > s.maxBytes {
		return n, tooLarge(s.field, s.maxBytes)
	}
	if err != nil && err != io.EOF {
		return n, readError(err, s.field, s.maxBytes)
	}
	return n, err
}

func (s *FileStream) Close() error {
	return s.part.Close()
}

func nextFilePart(mr *multipart.Reader, field string, maxBytes int64) (*multipart.Part, error) {
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			return nil, apperr.Validation(map[string]string{field: "is required"})
		}
		if err != nil {
			return nil, readError(err, field, maxBytes)
		}
		if part.FormName() != field {
			part.Close()
			continue
		}
		if part.FileName() == "" {
			part.Close()
			return nil, apperr.Validation(map[string]string{field: "must be a file"})
		}
		return part, nil
	}
}

func readError(err error, field string, maxBytes int64) error {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return tooLarge(field, maxBytes)
	}
	return errInvalidMultipart
}

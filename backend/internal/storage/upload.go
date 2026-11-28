package storage

import "io"

type Upload struct {
	Body        io.Reader
	FileName    string
	Size        int64
	ContentType string
}

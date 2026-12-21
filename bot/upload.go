package bot

import (
	"bytes"
	"io"
	"os"
	"path/filepath"

	api "github.com/tauweb/gotelegrambotapi"
)

func sendPath(path string, send func(io.Reader, string) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return send(f, filepath.Base(path))
}
func upload(r io.Reader, name string) api.Attachment {
	return api.Attachment{Name: "upload", File: api.Upload{Filename: name, Reader: r}}
}

func (c *Context) SendDocumentFile(path string) error { return sendPath(path, c.SendDocumentReader) }
func (c *Context) SendDocumentBytes(data []byte, name string) error {
	return c.SendDocumentReader(bytes.NewReader(data), name)
}

// SendDocumentReader streams a caller-owned reader without closing it.
func (c *Context) SendDocumentReader(r io.Reader, name string) error {
	return c.SendDocument("attach://upload", nil, upload(r, name))
}

func (c *Context) SendPhotoFile(path string) error { return sendPath(path, c.SendPhotoReader) }
func (c *Context) SendPhotoBytes(data []byte, name string) error {
	return c.SendPhotoReader(bytes.NewReader(data), name)
}

// SendPhotoReader streams a caller-owned reader without closing it.
func (c *Context) SendPhotoReader(r io.Reader, name string) error {
	return c.SendPhoto("attach://upload", nil, upload(r, name))
}

func (c *Context) SendVideoFile(path string) error { return sendPath(path, c.SendVideoReader) }
func (c *Context) SendVideoBytes(data []byte, name string) error {
	return c.SendVideoReader(bytes.NewReader(data), name)
}

// SendVideoReader streams a caller-owned reader without closing it.
func (c *Context) SendVideoReader(r io.Reader, name string) error {
	return c.SendVideo("attach://upload", nil, upload(r, name))
}

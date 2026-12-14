package gotelegrambotapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode"
)

const defaultDownloadLimit = 20 << 20

var (
	// ErrDownloadTooLarge indicates that the download exceeded MaxBytes.
	ErrDownloadTooLarge = errors.New("telegrambotapi: download exceeds byte limit")
	// ErrLocalFilePath indicates that a local API server returned an absolute
	// filesystem path. Use GetFile directly to handle it in trusted code.
	ErrLocalFilePath = errors.New("telegrambotapi: getFile returned a local filesystem path")
)

// DownloadOptions configures the limit for an HTTP file download.
type DownloadOptions struct {
	// MaxBytes defaults to 20 MiB when zero. A negative value is invalid.
	MaxBytes int64
}

// DownloadFile resolves fileID with getFile, then streams the file from the
// configured Bot API origin to dst. It never follows redirects or opens local
// paths. The returned byte count may be nonzero on failure; callers decide
// whether to keep or discard a partial destination.
func (c *Client) DownloadFile(ctx context.Context, fileID string, dst io.Writer, options DownloadOptions) (int64, error) {
	info, err := c.DownloadFileWithInfo(ctx, fileID, dst, options)
	return info.BytesWritten, err
}

// DownloadInfo describes a streamed download without exposing its URL.
type DownloadInfo struct {
	BytesWritten int64
	ContentType  string
}

// DownloadFileWithInfo streams a file like DownloadFile and also returns the
// successful HTTP response's Content-Type, which may be empty or generic.
// On error, BytesWritten may report a partial write.
func (c *Client) DownloadFileWithInfo(ctx context.Context, fileID string, dst io.Writer, options DownloadOptions) (DownloadInfo, error) {
	var info DownloadInfo
	n, err := c.downloadFile(ctx, fileID, dst, options, &info)
	info.BytesWritten = n
	return info, err
}

func (c *Client) downloadFile(ctx context.Context, fileID string, dst io.Writer, options DownloadOptions, info *DownloadInfo) (int64, error) {
	const method = "downloadFile"
	if fileID == "" || dst == nil || options.MaxBytes < 0 {
		return 0, errors.New("telegrambotapi: invalid download options")
	}
	limit := options.MaxBytes
	if limit == 0 {
		limit = defaultDownloadLimit
	}
	file, err := c.GetFile(ctx, &GetFileParams{FileID: fileID})
	if err != nil {
		return 0, err
	}
	if file == nil || file.FilePath == nil || *file.FilePath == "" {
		return 0, &ProtocolError{Method: "getFile", StatusCode: http.StatusOK, Reason: "missing file path"}
	}
	relative := *file.FilePath
	if err := validateFilePath(relative); err != nil {
		return 0, err
	}
	if file.FileSize != nil && *file.FileSize > limit {
		return 0, ErrDownloadTooLarge
	}
	target := c.endpoint
	target.Path, target.RawPath = c.filePath+relative, ""
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return 0, errors.New("telegrambotapi: build file download request")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, transportError(ctx, method, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, &ProtocolError{Method: method, StatusCode: res.StatusCode, Reason: "unexpected file HTTP status"}
	}
	info.ContentType = res.Header.Get("Content-Type")
	if res.ContentLength > limit {
		return 0, ErrDownloadTooLarge
	}
	source := downloadReader{ctx: ctx, reader: res.Body}
	n, err := io.Copy(dst, io.LimitReader(source, limit))
	if err != nil || n < limit {
		return n, err
	}
	var probe [1]byte
	_, err = io.ReadFull(source, probe[:])
	switch err {
	case io.EOF:
		return n, nil
	case nil:
		return n, ErrDownloadTooLarge
	default:
		return n, err
	}
}

func validateFilePath(value string) error {
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, "\\") ||
		len(value) >= 3 && value[1] == ':' && (value[2] == '/' || value[2] == '\\') {
		return ErrLocalFilePath
	}
	invalid := func() error {
		return &ProtocolError{Method: "getFile", StatusCode: http.StatusOK, Reason: "invalid relative file path"}
	}
	if strings.ContainsAny(value, "\\:%?#") || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return invalid()
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return invalid()
		}
	}
	return nil
}

type downloadReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r downloadReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, transportError(r.ctx, "downloadFile", err)
	}
	n, err := r.reader.Read(p)
	if err != nil && err != io.EOF {
		return n, transportError(r.ctx, "downloadFile", err)
	}
	return n, err
}

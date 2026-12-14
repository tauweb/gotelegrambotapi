package gotelegrambotapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"regexp"
	"slices"
	"strings"
)

var partNamePattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]*$`)
var quotedFilename = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// Upload is a named file streamed from Reader for one request.
// The caller remains responsible for closing the Reader, if needed.
// Canceling the request stops HTTP I/O but cannot unblock an arbitrary Reader
// stuck in Read; use a cancellable source when reading from a live stream.
type Upload struct {
	Filename string
	Reader   io.Reader
	// ContentType defaults to application/octet-stream.
	ContentType string
}

// CallMultipart invokes a method with form fields and streamed file parts.
// Strings are written directly; other values are JSON encoded. To attach a
// file referenced by a nested object, use "attach://name" in that object and
// a file part named "name". Readers are consumed once and never retried.
func (c *Client) CallMultipart(ctx context.Context, method string, fields map[string]any, files map[string]Upload, result any) error {
	if !methodPattern.MatchString(method) {
		return fmt.Errorf("telegrambotapi: invalid API method name")
	}
	var headers bytes.Buffer
	writer := multipart.NewWriter(&headers)
	for _, name := range sortedPartNames(fields) {
		value := fields[name]
		if !partNamePattern.MatchString(name) {
			return fmt.Errorf("telegrambotapi: invalid multipart field name")
		}
		if _, duplicate := files[name]; duplicate {
			return fmt.Errorf("telegrambotapi: form field and file use the same name %q", name)
		}
		valueText, ok := value.(string)
		if !ok {
			encoded, err := json.Marshal(value)
			if err != nil {
				return fmt.Errorf("telegrambotapi: encode multipart field %q: %w", name, err)
			}
			valueText = string(encoded)
		}
		if err := writer.WriteField(name, valueText); err != nil {
			return err
		}
	}
	readers := make([]io.Reader, 0, len(files)*2+1)
	for _, name := range sortedPartNames(files) {
		file := files[name]
		if !partNamePattern.MatchString(name) || file.Filename == "" ||
			strings.ContainsAny(file.Filename, "\r\n\x00") || file.Reader == nil {
			return fmt.Errorf("telegrambotapi: invalid multipart file part")
		}
		if err := createUploadPart(writer, name, file); err != nil {
			return err
		}
		// Interleave the generated boundary/header bytes with the original file
		// reader. No goroutine or temporary copy of the file is needed.
		readers = append(readers, bytes.NewReader(bytes.Clone(headers.Bytes())), file.Reader)
		headers.Reset()
	}
	if err := writer.Close(); err != nil {
		return err
	}
	readers = append(readers, bytes.NewReader(headers.Bytes()))
	return c.request(ctx, method, writer.FormDataContentType(), io.MultiReader(readers...), result)
}

func createUploadPart(writer *multipart.Writer, name string, file Upload) error {
	if file.ContentType == "" {
		_, err := writer.CreateFormFile(name, file.Filename)
		return err
	}
	mediaType, params, err := mime.ParseMediaType(file.ContentType)
	if err != nil || !strings.Contains(mediaType, "/") || strings.ContainsAny(file.ContentType, "\r\n\x00") {
		return fmt.Errorf("telegrambotapi: invalid multipart content type")
	}
	header := make(textproto.MIMEHeader, 2)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`,
		name, quotedFilename.Replace(file.Filename)))
	header.Set("Content-Type", mime.FormatMediaType(mediaType, params))
	_, err = writer.CreatePart(header)
	return err
}

func sortedPartNames[V any](parts map[string]V) []string {
	names := make([]string, 0, len(parts))
	for name := range parts {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

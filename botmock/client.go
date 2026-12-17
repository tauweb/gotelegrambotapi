// Package botmock runs the real SDK against an in-memory API responder.
package botmock

import (
	"errors"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/tauweb/gotelegrambotapi"
)

// Respond receives a method and request and returns an HTTP status and
// Telegram JSON envelope. It must support concurrent calls if the bot does.
type Respond func(method string, r *http.Request) (int, string)

func (f Respond) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer r.Body.Close()
		defer io.Copy(io.Discard, r.Body)
	}
	status, body := f(path.Base(r.URL.Path), r)
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func New(f Respond) (*gotelegrambotapi.Client, error) {
	if f == nil {
		return nil, errors.New("botmock: missing responder")
	}
	return gotelegrambotapi.New(gotelegrambotapi.Config{Token: "1:mock", HTTPClient: &http.Client{Transport: f}})
}

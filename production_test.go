package gotelegrambotapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestUploadEvents(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		file, _, err := r.FormFile("photo")
		if err != nil {
			t.Error(err)
		} else {
			file.Close()
		}
		return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"ok":false,"error_code":400}`))}, nil
	})
	var event RequestEvent
	var method string
	c, err := New(Config{
		Token:         "1:test",
		HTTPClient:    &http.Client{Transport: transport},
		BeforeRequest: func(m string) { method = m },
		AfterRequest:  func(e RequestEvent) { event = e },
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.SendPhotoUpload(context.Background(), models.NumericChatID(1), Upload{Filename: "pic.jpg", Reader: strings.NewReader("test")})
	if err == nil || method != "sendPhoto" || event.Method != method || !event.Failed || event.StatusCode != 400 || event.ErrorCode != 400 {
		t.Fatal(event, err)
	}
}

func FuzzResponse(f *testing.F) {
	f.Add(`{"ok":true,"result":true}`)
	c, _ := New(Config{Token: "1:test"})
	f.Fuzz(func(t *testing.T, s string) {
		var result json.RawMessage
		err := c.decodeResponse(context.Background(), "test", &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(s))}, &result)
		if err == nil && !json.Valid(result) {
			t.Fatal("invalid result")
		}
	})
}

func FuzzMultipart(f *testing.F) {
	f.Add("photo", "a.jpg")
	f.Add("bad\nname", "bad\rname")
	f.Fuzz(func(t *testing.T, name, filename string) {
		if len(name)+len(filename) > 1024 {
			return
		}
		called := false
		c := fixtureClient(t, func(r *http.Request) (*http.Response, error) {
			called = true
			defer r.Body.Close()
			reader, err := r.MultipartReader()
			if err != nil {
				t.Fatal(err)
			}
			part, err := reader.NextPart()
			if err != nil || part.FormName() != name || len(part.Header) != 2 {
				t.Fatalf("invalid part %v", err)
			}
			_, _ = io.Copy(io.Discard, part)
			if _, err = reader.NextPart(); err != io.EOF {
				t.Fatal(err)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":true}`))}, nil
		})
		if !utf8.ValidString(filename) || strings.IndexFunc(filename, func(r rune) bool { return r < 32 || r == 127 }) >= 0 {
			return
		}
		err := c.CallMultipart(context.Background(), "sendPhoto", nil, map[string]Upload{name: {Filename: filename, Reader: strings.NewReader("data")}}, nil)
		valid := partNamePattern.MatchString(name) && filename != ""
		if valid != called || valid != (err == nil) {
			t.Fatal(err)
		}
	})
}

func FuzzUnknownVariant(f *testing.F) {
	f.Add("future", int64(7))
	f.Fuzz(func(t *testing.T, s string, n int64) {
		raw, _ := json.Marshal(map[string]any{"type": "future_" + s, "id": n})
		var v models.ReactionType
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(v)
		if err != nil || !bytes.Equal(raw, out) || !bytes.Equal(raw, v.RawVariant()) {
			t.Fatal("unknown data lost")
		}
	})
}

func FuzzVariant(f *testing.F) {
	f.Add(`{"type":"future"}`)
	f.Fuzz(func(t *testing.T, s string) {
		var v models.ReactionType
		if json.Unmarshal([]byte(s), &v) == nil {
			if _, err := json.Marshal(v); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func FuzzEntity(f *testing.F) {
	f.Add("a😀", int64(1), int64(2))
	f.Fuzz(func(t *testing.T, s string, o, n int64) {
		v, ok := (models.MessageEntity{Offset: o, Length: n}).TextFrom(s)
		if ok && utf8.ValidString(s) && !utf8.ValidString(v) {
			t.Fatal("split rune")
		}
	})
}

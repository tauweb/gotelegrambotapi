package gotelegrambotapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestDownloadFileLimitsBytesWrittenToDestination(t *testing.T) {
	for _, tc := range []struct {
		name, metadata, body string
		contentLength        int64
		requests             int
		written              string
		tooLarge             bool
	}{
		{"exact", "", "image", -1, 2, "image", false},
		{"short", "", "abc", -1, 2, "abc", false},
		{"chunked", "", "larger", -1, 2, "large", true},
		{"known-header", "", "larger", 6, 2, "", true},
		{"known-metadata", `,"file_size":6`, "", -1, 1, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
				requests++
				switch req.Method {
				case http.MethodPost:
					if req.URL.Path != "/backend/bot"+testToken+"/getFile" {
						t.Fatal("unexpected getFile path")
					}
					return response(http.StatusOK, `{"ok":true,"result":{"file_path":"photos/pic.jpg"`+tc.metadata+`}}`), nil
				case http.MethodGet:
					if req.URL.Host != "fixture.invalid" || req.URL.Path != "/backend/file/bot"+testToken+"/photos/pic.jpg" {
						t.Fatal("download did not use configured API origin")
					}
					res := response(http.StatusOK, tc.body)
					res.ContentLength = tc.contentLength
					res.Header = http.Header{"Content-Type": []string{"image/jpeg"}}
					return res, nil
				default:
					t.Fatal("unexpected request")
					return nil, nil
				}
			})
			var dst strings.Builder
			info, err := c.DownloadFileWithInfo(context.Background(), "file-id", &dst, DownloadOptions{MaxBytes: 5})
			count := info.BytesWritten
			if tc.requests == 2 && info.ContentType != "image/jpeg" || tc.requests == 1 && info.ContentType != "" {
				t.Fatalf("unexpected content type %q", info.ContentType)
			}
			if requests != tc.requests || count != int64(len(tc.written)) || dst.String() != tc.written ||
				tc.tooLarge && !errors.Is(err, ErrDownloadTooLarge) || !tc.tooLarge && err != nil {
				t.Fatalf("requests=%d wrote=%q count=%d error=%v", requests, dst.String(), count, err)
			}
		})
	}
}

func TestDownloadFileRejectsAbsoluteAndUnsafePaths(t *testing.T) {
	for _, path := range []string{"/var/lib/telegram/private", "C:\\private", "https://other.invalid/file", "photos/../file", "photos/%2e%2e/file", "//other.invalid/file"} {
		c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPost {
				t.Fatal("unsafe location caused a download request")
			}
			body, err := json.Marshal(map[string]any{"ok": true, "result": map[string]string{"file_path": path}})
			if err != nil {
				t.Fatal(err)
			}
			return response(http.StatusOK, string(body)), nil
		})
		var dst strings.Builder
		_, err := c.DownloadFile(context.Background(), "file-id", &dst, DownloadOptions{})
		if err == nil || strings.Contains(err.Error(), path) {
			t.Fatalf("invalid path accepted or exposed: %v", err)
		}
		if strings.HasPrefix(path, "/var") && !errors.Is(err, ErrLocalFilePath) {
			t.Fatalf("local path not identified: %v", err)
		}
	}
}

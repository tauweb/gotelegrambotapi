package gotelegrambotapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

const testToken = "12345:fixture-token"

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func fixtureClient(t *testing.T, run roundTripFunc) *Client {
	t.Helper()
	client, err := New(Config{Token: testToken, BaseURL: "https://fixture.invalid/backend/",
		HTTPClient: &http.Client{Transport: run}})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func response(status int, content string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(content))}
}

func TestCallPreservesExplicitZeroAndFalse(t *testing.T) {
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.Header.Get("Content-Type") != "application/json" ||
			req.URL.Path != "/backend/bot"+testToken+"/answerInlineQuery" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil || string(body) != `{"cache_time":0,"is_personal":false}` {
			t.Fatalf("unexpected request body %s: %v", body, err)
		}
		return response(http.StatusOK, `{"ok":true,"result":true}`), nil
	})
	var accepted bool
	err := client.Call(context.Background(), "answerInlineQuery", map[string]any{
		"cache_time": 0, "is_personal": false,
	}, &accepted)
	if err != nil || !accepted {
		t.Fatalf("accepted=%v, error=%v", accepted, err)
	}
}

func TestCallRetainsTelegramErrorParametersWithoutRetry(t *testing.T) {
	calls := 0
	client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		calls++
		return response(http.StatusTooManyRequests, `{"ok":false,"error_code":429,"description":"Too Many Requests",
			"parameters":{"retry_after":45,"migrate_to_chat_id":-1004000000100}}`), nil
	})
	err := client.Call(context.Background(), "sendMessage", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != 429 || apiErr.StatusCode != 429 ||
		apiErr.Parameters.RetryAfter != 45 || apiErr.Parameters.MigrateToChatID != -1004000000100 || calls != 1 {
		t.Fatalf("unexpected error or retry: %v, calls=%d", err, calls)
	}
}

func TestTransportErrorDoesNotExposeToken(t *testing.T) {
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("failed to connect to " + req.URL.String())
	})
	err := client.Call(context.Background(), "getMe", nil, nil)
	var transport *TransportError
	if !errors.As(err, &transport) || strings.Contains(err.Error(), testToken) || errors.Unwrap(transport) != nil {
		t.Fatal("expected a token-free transport error")
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	calls := 0
	client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		calls++
		res := response(http.StatusTemporaryRedirect, "")
		res.Header = http.Header{"Location": []string{"https://other.invalid/"}}
		return res, nil
	})
	if err := client.Call(context.Background(), "getMe", nil, nil); err == nil || calls != 1 {
		t.Fatalf("expected one failed request, got %d: %v", calls, err)
	}
}

func TestMalformedEnvelopeFails(t *testing.T) {
	for _, wire := range []string{`{"result":true}`, `{"ok":true}`, `not JSON`, `{"ok":true,"result":true} {}`} {
		client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
			return response(http.StatusOK, wire), nil
		})
		var protocol *ProtocolError
		if err := client.Call(context.Background(), "getMe", nil, nil); !errors.As(err, &protocol) {
			t.Fatalf("accepted invalid Telegram envelope %q", wire)
		}
	}
}

func TestTransportKeepsCancellationAndDeadlineWithoutURL(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
			return nil, cause
		})
		err := client.Call(context.Background(), "getMe", nil, nil)
		var transport *TransportError
		if !errors.Is(err, cause) || !errors.As(err, &transport) || strings.Contains(err.Error(), testToken) {
			t.Fatalf("unexpected transport error: %v", err)
		}
	}
}

func TestAPIErrorRedactsEchoedTokenAndKeepsRateLimit(t *testing.T) {
	client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		return response(http.StatusTooManyRequests, `{"ok":false,"error_code":429,
			"description":"bot12345:fixture-token and bot12345%3Afixture-token",
			"parameters":{"retry_after":3}}`), nil
	})
	err := client.Call(context.Background(), "getMe", nil, nil)
	var api *APIError
	if !errors.As(err, &api) || strings.Contains(api.Description, "fixture-token") || !IsRateLimited(err) {
		t.Fatalf("unexpected API error: %v", err)
	}
	if delay, ok := RetryAfter(err); !ok || delay != 3*time.Second {
		t.Fatalf("unexpected rate limit delay: %s (%t)", delay, ok)
	}
}

func TestNonJSONHTTP429StillIdentifiesRateLimit(t *testing.T) {
	client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		return response(http.StatusTooManyRequests, "gateway error"), nil
	})
	err := client.Call(context.Background(), "getMe", nil, nil)
	if !IsRateLimited(err) {
		t.Fatalf("missed HTTP rate limit: %v", err)
	}
	if _, ok := RetryAfter(err); ok {
		t.Fatal("invented a Telegram retry delay")
	}
}

func TestMultipartStreamsAttachmentsAndNestedJSON(t *testing.T) {
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		reader, err := req.MultipartReader()
		if err != nil {
			t.Fatal(err)
		}
		got := make(map[string]string)
		for {
			part, err := reader.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(part)
			if err != nil {
				t.Fatal(err)
			}
			got[part.FormName()] = string(data)
			if part.FormName() == "photo" && part.FileName() != "picture.jpg" {
				t.Fatalf("unexpected filename %q", part.FileName())
			}
		}
		if got["chat_id"] != "-1004000000100" || got["disable_notification"] != "false" ||
			got["media"] != `[{"media":"attach://photo","type":"photo"}]` ||
			got["photo"] != "image contents" || got["thumbnail"] != "thumbnail contents" {
			t.Fatalf("unexpected multipart fields %#v", got)
		}
		return response(http.StatusOK, `{"ok":true,"result":[]}`), nil
	})
	err := client.CallMultipart(context.Background(), "sendMediaGroup", map[string]any{
		"chat_id": int64(-1004000000100), "disable_notification": false,
		"media": []map[string]string{{"type": "photo", "media": "attach://photo"}},
	}, map[string]Upload{
		"photo":     {Filename: "picture.jpg", Reader: strings.NewReader("image contents")},
		"thumbnail": {Filename: "thumb.jpg", Reader: strings.NewReader("thumbnail contents")},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
}

// Package telegrambotapi provides a client for the Telegram Bot API.
package gotelegrambotapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
)

const (
	defaultEndpoint = "https://api.telegram.org"
	defaultTimeout  = 2 * time.Minute
)

var (
	tokenPattern  = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)
	methodPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
)

// Config configures a cloud or self-hosted Telegram Bot API client.
type Config struct {
	Token string
	// ParseMode defaults top-level text and caption formatting unless entities or a mode are supplied.
	ParseMode models.ParseMode
	// HTTPTimeout overrides HTTPClient.Timeout on the private client copy when positive.
	HTTPTimeout time.Duration
	// PollTimeout sets the default long poll wait in whole seconds for updates.Poll.
	PollTimeout time.Duration
	// BaseURL defaults to https://api.telegram.org. A path prefix is allowed.
	BaseURL string
	// HTTPClient is optional. Its transport and timeout are reused, but the
	// bot token is never forwarded through an HTTP redirect.
	HTTPClient *http.Client
	// MaxResponseBytes caps JSON response bodies. Zero leaves them unlimited.
	MaxResponseBytes int64
	// Breaker optionally gates Bot API calls. Use one per failure domain.
	Breaker *CircuitBreaker
	// Hooks run synchronously and must support concurrent API calls.
	BeforeRequest func(method string)
	AfterRequest  func(RequestEvent)
}

type RequestEvent struct {
	Method                string
	Duration              time.Duration
	StatusCode, ErrorCode int
	Failed                bool
}

// Client is safe for concurrent calls after construction. It never retries.
type Client struct {
	parseMode        models.ParseMode
	pollTimeout      time.Duration
	endpoint         url.URL
	botPath          string
	filePath         string
	http             *http.Client
	redact           *strings.Replacer
	before           func(string)
	after            func(RequestEvent)
	maxResponseBytes int64
	breaker          *CircuitBreaker
}

// New validates configuration without making a network request.
func New(config Config) (*Client, error) {
	if config.ParseMode != "" {
		if _, err := config.ParseMode.MarshalJSON(); err != nil {
			return nil, err
		}
	}
	if config.HTTPTimeout < 0 || config.PollTimeout < 0 || config.PollTimeout%time.Second != 0 {
		return nil, errors.New("telegrambotapi: invalid timeout (poll timeout must be whole seconds)")
	}
	if config.MaxResponseBytes < 0 {
		return nil, errors.New("telegrambotapi: negative response limit")
	}
	if !tokenPattern.MatchString(config.Token) {
		return nil, errors.New("telegrambotapi: invalid bot token format")
	}
	base := config.BaseURL
	if base == "" {
		base = defaultEndpoint
	}
	endpoint, err := url.Parse(base)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
		endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" ||
		(endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return nil, errors.New("telegrambotapi: invalid API base URL")
	}
	httpClient := http.Client{Timeout: defaultTimeout}
	if config.HTTPClient != nil {
		httpClient = *config.HTTPClient
	}
	if config.HTTPTimeout > 0 {
		httpClient.Timeout = config.HTTPTimeout
	}
	if config.PollTimeout > 0 && httpClient.Timeout > 0 && config.PollTimeout >= httpClient.Timeout {
		return nil, errors.New("telegrambotapi: HTTP timeout must exceed poll timeout")
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	prefix := strings.TrimRight(endpoint.Path, "/")
	return &Client{
		parseMode: config.ParseMode, pollTimeout: config.PollTimeout, endpoint: *endpoint,
		botPath:          prefix + "/bot" + config.Token + "/",
		filePath:         prefix + "/file/bot" + config.Token + "/",
		http:             &httpClient,
		maxResponseBytes: config.MaxResponseBytes,
		breaker:          config.Breaker,
		before:           config.BeforeRequest, after: config.AfterRequest,
		redact: strings.NewReplacer(config.Token, "[redacted]",
			url.QueryEscape(config.Token), "[redacted]",
			strings.ReplaceAll(config.Token, ":", "%3a"), "[redacted]"),
	}, nil
}

// Call invokes any Bot API method with JSON parameters. Explicit zero and
// false values are preserved when supplied in a map or a non-omitempty field.
// Result, when non-nil, must be a pointer accepted by json.Unmarshal.
func (c *Client) Call(ctx context.Context, method string, params any, result any) error {
	if !methodPattern.MatchString(method) {
		return errors.New("telegrambotapi: invalid API method name")
	}
	if params == nil {
		params = struct{}{}
	}
	payload, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("telegrambotapi: encode %s parameters: %w", method, err)
	}
	return c.request(ctx, method, "application/json", bytes.NewReader(payload), result)
}

func (c *Client) request(ctx context.Context, method, contentType string, body io.Reader, result any) (failure error) {
	if err := ctx.Err(); err != nil {
		return transportError(ctx, method, err)
	}
	target := c.endpoint
	target.Path, target.RawPath = c.botPath+method, ""
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), body)
	if err != nil {
		return fmt.Errorf("telegrambotapi: build %s request", method)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	event := RequestEvent{Method: method}
	if c.breaker != nil {
		generation, ok := c.breaker.admit()
		if !ok {
			return ErrCircuitOpen
		}
		defer func() { c.breaker.finish(generation, ctx.Err(), event.StatusCode, failure) }()
	}
	if c.before != nil {
		c.before(method)
	}
	if c.after != nil {
		start := time.Now()
		defer func() {
			event.Duration = time.Since(start)
			event.Failed = failure != nil
			var api *APIError
			if errors.As(failure, &api) {
				event.ErrorCode = api.ErrorCode
			}
			c.after(event)
		}()
	}
	res, err := c.http.Do(req)
	if err != nil {
		return transportError(ctx, method, err)
	}
	defer res.Body.Close()
	event.StatusCode = res.StatusCode
	if c.maxResponseBytes > 0 {
		if res.ContentLength > c.maxResponseBytes {
			return ErrResponseTooLarge
		}
		res.Body = http.MaxBytesReader(nil, res.Body, c.maxResponseBytes)
	}
	return c.decodeResponse(ctx, method, res, result)
}

// PollTimeout returns the configured long poll wait, or zero for the poller's default.
func (c *Client) PollTimeout() time.Duration { return c.pollTimeout }

// HTTPTimeout returns the effective HTTP timeout. Zero means no limit.
func (c *Client) HTTPTimeout() time.Duration { return c.http.Timeout }

// DefaultParseMode returns the configured formatting mode.
func (c *Client) DefaultParseMode() models.ParseMode { return c.parseMode }

// WithoutParseMode returns a shallow client copy with automatic formatting disabled.
func (c *Client) WithoutParseMode() *Client { plain := *c; plain.parseMode = ""; return &plain }

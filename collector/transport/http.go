// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

const defaultHTTPTimeout = 30 * time.Second

// MaxRetryAfter bounds provider retry guidance so a hostile or misconfigured
// Retry-After header cannot park a claim for an unbounded time.
const MaxRetryAfter = 24 * time.Hour

// ErrResponseTooLarge marks a response body that exceeded
// JSONRequest.MaxResponseBytes. ClassifyProviderFailure treats it as terminal:
// retrying downloads up to the cap again and fails the same way.
var ErrResponseTooLarge = errors.New("response body exceeds size cap")

// ErrStatusHandled lets a caller mark a non-2xx response as provider-specific
// partial coverage instead of a request failure.
var ErrStatusHandled = errors.New("collector status handled")

// HTTPDoer is the subset of http.Client used by SDK request helpers.
type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// HTTPError carries bounded HTTP provider failure details. Operation names
// the bounded provider endpoint token for the call that failed (for example
// "search_issues"). It must stay a short [a-z0-9_] identifier set by the
// caller from the endpoint vocabulary in the package README: it never carries
// a URL path, query string, request-specific ID, or credential. Empty means
// the call site supplied no token and claim handling falls back to its stage
// operation.
type HTTPError struct {
	Provider        string
	StatusCode      int
	Message         string
	RetryAfter      time.Duration
	RateLimitReason string
	Operation       string
	Cause           error
}

// Error returns a bounded HTTP failure string without provider response bodies.
func (e HTTPError) Error() string {
	provider := strings.TrimSpace(e.Provider)
	if provider == "" {
		provider = "collector"
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("%s request failed with status %d", provider, e.StatusCode)
	}
	message := strings.TrimSpace(e.Message)
	if message == "" {
		message = "request failed"
	}
	return provider + " " + message
}

// Unwrap returns the underlying transport, encode, or decode cause.
func (e HTTPError) Unwrap() error {
	return e.Cause
}

// RetryAfterDelay returns provider retry guidance parsed from Retry-After.
func (e HTTPError) RetryAfterDelay() time.Duration {
	return e.RetryAfter
}

// JSONRequest configures one bounded JSON HTTP request. Operation is the
// bounded endpoint token for this call (for example "search_issues"); DoJSON
// stamps it onto every HTTPError the call returns, including errors built by
// a custom StatusError hook that leave Operation empty. Endpoint stays the
// raw URL path and is never used as the token: paths can carry
// request-specific IDs that must not reach status rows.
type JSONRequest struct {
	Provider    string
	Method      string
	BaseURL     *url.URL
	PathPrefix  string
	Endpoint    string
	Operation   string
	Query       url.Values
	Body        any
	Out         any
	Client      HTTPDoer
	Headers     func(*http.Request)
	MaxRetries  int
	RetryStatus func(int) bool
	OnRetry     func(*http.Response, int)
	StatusError func(*http.Response) error
	Decode      func(io.Reader) error
	// MaxResponseBytes caps one response body read by Out or Decode. Zero keeps
	// the legacy unbounded read; set it so a hostile or misbehaving endpoint
	// cannot make the process allocate without bound. A body past the cap fails
	// the request with ErrResponseTooLarge.
	MaxResponseBytes int64
	// MaxRetryAfter optionally lowers the Retry-After clamp below MaxRetryAfter
	// (24h). Values <= 0 keep MaxRetryAfter; values > MaxRetryAfter are clamped
	// to MaxRetryAfter.
	MaxRetryAfter time.Duration
}

// ErrInvalidBaseURL marks a base URL that net/url could not parse. It is the
// wrapped cause of that ParseBaseURL error, so a caller matches it with
// errors.Is. It stands in for the *url.Error, which quotes the whole input.
var ErrInvalidBaseURL = errors.New("malformed URL")

// ParseBaseURL validates a provider base URL: http or https, a host, and no
// embedded credentials. No error it returns quotes the input, because a
// base_url may carry a credential and net/url copies the offending value into
// its messages. A parse failure wraps ErrInvalidBaseURL instead.
func ParseBaseURL(provider string, rawURL string) (*url.URL, error) {
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(rawURL), "/"))
	if err != nil {
		return nil, fmt.Errorf("parse %s base_url: %w", strings.TrimSpace(provider), ErrInvalidBaseURL)
	}
	if base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("%s base_url must include scheme and host", strings.TrimSpace(provider))
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, fmt.Errorf("%s base_url must use http or https", strings.TrimSpace(provider))
	}
	if base.User != nil {
		return nil, fmt.Errorf("%s base_url must not include credentials", strings.TrimSpace(provider))
	}
	return base, nil
}

// DefaultHTTPClient returns the default bounded collector HTTP client.
func DefaultHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	return &http.Client{Timeout: timeout}
}

// NoRedirectHTTPClient returns the default bounded client with redirects
// refused: a redirect response comes back as the final response, so a provider
// cannot send a second request to a host the operator did not configure. Pair
// it with StatusPolicy.TerminalRedirects so the 3xx becomes a terminal failure.
func NoRedirectHTTPClient(timeout time.Duration) *http.Client {
	client := DefaultHTTPClient(timeout)
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client
}

// ParseRetryAfter parses a Retry-After seconds or HTTP-date header value. The
// result never exceeds MaxRetryAfter.
func ParseRetryAfter(raw string, now time.Time) time.Duration {
	delay, _ := ParseRetryAfterWithMax(raw, now, 0)
	return delay
}

// ParseRetryAfterWithMax parses a Retry-After delta-seconds or HTTP-date value.
// A valid positive delay is clamped to MaxRetryAfter, or to maxDelay when
// maxDelay is > 0 and smaller than MaxRetryAfter. Blank, unparseable, <= 0,
// and past values return (0, false). Positive integer overflow is treated as
// the effective maximum.
func ParseRetryAfterWithMax(raw string, now time.Time, maxDelay time.Duration) (time.Duration, bool) {
	effectiveMax := retryAfterCeiling(maxDelay)
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	seconds, err := strconv.ParseInt(trimmed, 10, 64)
	if err == nil {
		if seconds <= 0 {
			return 0, false
		}
		maxSeconds := int64(effectiveMax / time.Second)
		if seconds > maxSeconds {
			return effectiveMax, true
		}
		return time.Duration(seconds) * time.Second, true
	}
	if errors.Is(err, strconv.ErrRange) {
		if strings.HasPrefix(trimmed, "-") {
			return 0, false
		}
		return effectiveMax, true
	}
	if now.IsZero() {
		now = time.Now()
	}
	if value, parseErr := http.ParseTime(trimmed); parseErr == nil {
		delay := value.Sub(now)
		if delay <= 0 {
			return 0, false
		}
		if delay > effectiveMax {
			return effectiveMax, true
		}
		return delay, true
	}
	return 0, false
}

func retryAfterCeiling(maxDelay time.Duration) time.Duration {
	if maxDelay <= 0 || maxDelay > MaxRetryAfter {
		return MaxRetryAfter
	}
	return maxDelay
}

// ParseRetryAfterHeader parses a Retry-After header against the current time.
func ParseRetryAfterHeader(raw string) time.Duration {
	return ParseRetryAfter(raw, time.Now())
}

// ParseRetryAfterHeaderWithMax reads Retry-After from h and delegates to
// ParseRetryAfterWithMax. A nil header returns (0, false).
func ParseRetryAfterHeaderWithMax(h http.Header, now time.Time, maxDelay time.Duration) (time.Duration, bool) {
	if h == nil {
		return 0, false
	}
	return ParseRetryAfterWithMax(h.Get("Retry-After"), now, maxDelay)
}

// ShouldRetryStatus reports whether a provider HTTP status is retryable.
func ShouldRetryStatus(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests || statusCode >= http.StatusInternalServerError
}

// DoJSON executes a bounded JSON request with optional retry handling.
func DoJSON(ctx context.Context, request JSONRequest) error {
	method := strings.TrimSpace(request.Method)
	if method == "" {
		method = http.MethodGet
	}
	retryStatus := request.RetryStatus
	if retryStatus == nil {
		retryStatus = ShouldRetryStatus
	}
	client := request.Client
	if client == nil {
		client = http.DefaultClient
	}
	for attempt := 0; ; attempt++ {
		httpRequest, err := buildRequest(ctx, request, method)
		if err != nil {
			return HTTPError{Provider: request.Provider, Message: "build request", Operation: request.Operation, Cause: err}
		}
		response, err := client.Do(httpRequest)
		if err != nil {
			return HTTPError{Provider: request.Provider, Message: "request failed", Operation: request.Operation, Cause: err}
		}
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			if retryStatus(response.StatusCode) && attempt < request.MaxRetries {
				if request.OnRetry != nil {
					request.OnRetry(response, attempt)
				}
				closeBody(response.Body)
				continue
			}
			statusErr := statusError(request, response)
			closeBody(response.Body)
			return withRequestOperation(statusErr, request.Operation)
		}
		err = decodeBody(request, response.Body)
		closeBody(response.Body)
		return err
	}
}

func buildRequest(ctx context.Context, request JSONRequest, method string) (*http.Request, error) {
	if request.BaseURL == nil {
		return nil, fmt.Errorf("base_url is required")
	}
	var body io.Reader
	if request.Body != nil {
		encoded, err := json.Marshal(request.Body)
		if err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}
	reqURL := *request.BaseURL
	reqURL.Path = joinURLPath(reqURL.Path, request.PathPrefix, request.Endpoint)
	reqURL.RawQuery = request.Query.Encode()
	httpRequest, err := http.NewRequestWithContext(ctx, method, reqURL.String(), body)
	if err != nil {
		return nil, err
	}
	httpRequest.Header.Set("Accept", "application/json")
	if request.Body != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}
	if request.Headers != nil {
		request.Headers(httpRequest)
	}
	return httpRequest, nil
}

func joinURLPath(parts ...string) string {
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.Trim(part, "/"); trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	return "/" + path.Join(clean...)
}

func statusError(request JSONRequest, response *http.Response) error {
	if request.StatusError != nil {
		if err := request.StatusError(response); err != nil {
			return err
		}
	}
	return HTTPError{
		Provider:        request.Provider,
		StatusCode:      response.StatusCode,
		Message:         http.StatusText(response.StatusCode),
		RetryAfter:      retryAfterFromResponse(response, request.MaxRetryAfter),
		RateLimitReason: strings.TrimSpace(response.Header.Get("RateLimit-Reason")),
		Operation:       request.Operation,
	}
}

// withRequestOperation stamps the request endpoint token onto a status-hook
// error that left Operation empty. Only a top-level HTTPError is enriched, in
// place semantics: the copy keeps every other field, and a hook-set token
// wins over the request token. Sentinel results (ErrStatusHandled) and
// wrapped chains pass through untouched because DoJSON cannot know which
// layer owns the token there.
func withRequestOperation(err error, operation string) error {
	if operation == "" || err == nil {
		return err
	}
	if errors.Is(err, ErrStatusHandled) {
		return err
	}
	if httpErr, ok := err.(HTTPError); ok && strings.TrimSpace(httpErr.Operation) == "" {
		httpErr.Operation = operation
		return httpErr
	}
	return err
}

func decodeBody(request JSONRequest, body io.Reader) error {
	if request.Decode == nil && request.Out == nil {
		return nil
	}
	// The cap reads one byte past MaxResponseBytes so a body of exactly the cap
	// passes and a longer one is told apart from a decode error. A cap of
	// math.MaxInt64 cannot be exceeded, and adding one would overflow to a
	// negative limit that reads as an empty body, so it is left uncapped.
	var limited *io.LimitedReader
	if request.MaxResponseBytes > 0 && request.MaxResponseBytes < math.MaxInt64 {
		limited = &io.LimitedReader{R: body, N: request.MaxResponseBytes + 1}
		body = limited
	}
	var err error
	if request.Decode != nil {
		err = request.Decode(body)
	} else {
		err = json.NewDecoder(body).Decode(request.Out)
	}
	if limited != nil && limited.N <= 0 {
		err = ErrResponseTooLarge
	}
	if err != nil {
		return HTTPError{Provider: request.Provider, Message: "decode response", Operation: request.Operation, Cause: err}
	}
	return nil
}

func retryAfterFromResponse(response *http.Response, maxDelay time.Duration) time.Duration {
	delay, _ := ParseRetryAfterHeaderWithMax(response.Header, time.Now(), maxDelay)
	return delay
}

func closeBody(body io.Closer) {
	if body != nil {
		_ = body.Close()
	}
}

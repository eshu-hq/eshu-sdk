// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Cassette is one recorded, offline HTTP conversation plus the run inputs a
// pack needs. Exchanges are stateless: every request must match exactly one
// exchange, so replay order never changes the outcome.
type Cassette struct {
	BaseURL         string            `yaml:"base_url" json:"base_url"`
	Config          map[string]any    `yaml:"config" json:"config,omitempty"`
	Env             map[string]string `yaml:"env" json:"env,omitempty"`
	Now             string            `yaml:"now" json:"now,omitempty"`
	WindowStart     string            `yaml:"window_start" json:"window_start,omitempty"`
	WindowEnd       string            `yaml:"window_end" json:"window_end,omitempty"`
	DeadlineSeconds int               `yaml:"deadline_seconds" json:"deadline_seconds,omitempty"`
	ScopeCursor     string            `yaml:"scope_cursor" json:"scope_cursor,omitempty"`
	Exchanges       []Exchange        `yaml:"exchanges" json:"exchanges"`
}

// Exchange is one canned response. Path is the full request path; Query is a
// URL-encoded query string compared as a multiset of name/value pairs (empty
// means the request must carry no query); BodyContains, when set, must be a
// substring of the request body.
type Exchange struct {
	Method       string            `yaml:"method" json:"method"`
	Path         string            `yaml:"path" json:"path"`
	Query        string            `yaml:"query" json:"query,omitempty"`
	BodyContains string            `yaml:"body_contains" json:"body_contains,omitempty"`
	Status       int               `yaml:"status" json:"status,omitempty"`
	Headers      map[string]string `yaml:"headers" json:"headers,omitempty"`
	Body         string            `yaml:"body" json:"body,omitempty"`
}

// errNoExchange is returned by the cassette doer for an unmatched or
// ambiguous request; the engine treats it as a non-transient failure.
var errNoExchange = errors.New("cassette has no unique exchange for request")

type recordedRequest struct {
	method string
	uri    string
	header http.Header
	body   string
}

// cassetteDoer replays a Cassette as a transport.HTTPDoer. When permute is
// set, every JSON or YAML response body is re-serialized with object keys in
// reverse order so the determinism cell can prove key order is irrelevant.
type cassetteDoer struct {
	host      string
	exchanges []Exchange
	permute   bool

	mu        sync.Mutex
	seen      []recordedRequest
	unmatched []string
}

func newCassetteDoer(base *url.URL, exchanges []Exchange, permute bool) *cassetteDoer {
	return &cassetteDoer{host: base.Host, exchanges: exchanges, permute: permute}
}

func (d *cassetteDoer) Do(req *http.Request) (*http.Response, error) {
	var body string
	if req.Body != nil {
		data, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		body = string(data)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen = append(d.seen, recordedRequest{method: req.Method, uri: req.URL.RequestURI(), header: req.Header.Clone(), body: body})
	ex, ok := d.match(req, body)
	if !ok {
		d.unmatched = append(d.unmatched, req.Method+" "+req.URL.Path)
		return nil, errNoExchange
	}
	status := ex.Status
	if status == 0 {
		status = http.StatusOK
	}
	header := http.Header{}
	for _, k := range sortedKeys(ex.Headers) {
		header.Set(k, ex.Headers[k])
	}
	payload := ex.Body
	if d.permute {
		payload = permuteBody(payload)
	}
	return &http.Response{
		StatusCode: status, Header: header, Request: req,
		Body: io.NopCloser(strings.NewReader(payload)), ContentLength: int64(len(payload)),
	}, nil
}

func (d *cassetteDoer) match(req *http.Request, body string) (Exchange, bool) {
	if req.URL.Host != d.host {
		return Exchange{}, false
	}
	var (
		found Exchange
		count int
	)
	for _, ex := range d.exchanges {
		method := ex.Method
		if method == "" {
			method = http.MethodGet
		}
		if method != req.Method || ex.Path != req.URL.Path || !sameQuery(ex.Query, req.URL.RawQuery) {
			continue
		}
		if ex.BodyContains != "" && !strings.Contains(body, ex.BodyContains) {
			continue
		}
		found = ex
		count++
	}
	return found, count == 1
}

func (d *cassetteDoer) requests() []recordedRequest {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.seen)
}

func (d *cassetteDoer) misses() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := slices.Clone(d.unmatched)
	sort.Strings(out)
	return slices.Compact(out)
}

func sameQuery(want, got string) bool {
	w, errW := url.ParseQuery(want)
	g, errG := url.ParseQuery(got)
	if errW != nil || errG != nil || len(w) != len(g) {
		return false
	}
	for k, wv := range w {
		gv := slices.Clone(g[k])
		wv = slices.Clone(wv)
		sort.Strings(gv)
		sort.Strings(wv)
		if !slices.Equal(wv, gv) {
			return false
		}
	}
	return true
}

// permuteBody re-serializes a JSON or YAML document with every object's keys
// in reverse lexical order. Array order is semantic and is preserved. A body
// that is neither is returned unchanged.
func permuteBody(body string) string {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return body
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err == nil {
			var buf bytes.Buffer
			writeReversedJSON(&buf, v)
			return buf.String()
		}
	}
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(body), &node); err != nil {
		return body
	}
	reverseYAML(&node)
	out, err := yaml.Marshal(&node)
	if err != nil {
		return body
	}
	return string(out)
}

func writeReversedJSON(buf *bytes.Buffer, v any) {
	switch typed := v.(type) {
	case map[string]any:
		keys := sortedKeys(typed)
		slices.Reverse(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			name, _ := json.Marshal(k)
			buf.Write(name)
			buf.WriteByte(':')
			writeReversedJSON(buf, typed[k])
		}
		buf.WriteByte('}')
	case []any:
		buf.WriteByte('[')
		for i, item := range typed {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeReversedJSON(buf, item)
		}
		buf.WriteByte(']')
	default:
		data, _ := json.Marshal(typed)
		buf.Write(data)
	}
}

func reverseYAML(node *yaml.Node) {
	if node.Kind == yaml.MappingNode {
		pairs := make([][2]*yaml.Node, 0, len(node.Content)/2)
		for i := 0; i+1 < len(node.Content); i += 2 {
			pairs = append(pairs, [2]*yaml.Node{node.Content[i], node.Content[i+1]})
		}
		sort.SliceStable(pairs, func(i, j int) bool { return pairs[i][0].Value > pairs[j][0].Value })
		node.Content = node.Content[:0]
		for _, p := range pairs {
			node.Content = append(node.Content, p[0], p[1])
		}
	}
	for _, child := range node.Content {
		reverseYAML(child)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func decodeCassette(data []byte) (Cassette, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var c Cassette
	if err := dec.Decode(&c); err != nil {
		return Cassette{}, fmt.Errorf("decode cassette: %w", err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Cassette{}, errors.New("decode cassette: unexpected second document")
	}
	if strings.TrimSpace(c.BaseURL) == "" {
		return Cassette{}, errors.New("cassette base_url is required")
	}
	return c, nil
}

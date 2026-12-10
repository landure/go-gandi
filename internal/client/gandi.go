package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-gandi/go-gandi/config"
	"github.com/go-gandi/go-gandi/types"
	"github.com/peterhellberg/link"
)

const defaultUserAgent = "go-gandi"

// Gandi is the handle used to interact with the Gandi API
type Gandi struct {
	apikey     string
	pat        string
	endpoint   string
	sharingID  string
	debug      bool
	dryRun     bool
	timeout    time.Duration
	httpClient *http.Client
	userAgent  string
	logger     func(string, ...any)
}

// New instantiates a new Gandi client
func New(apikey string, pat string, apiurl string, sharingID string, debug bool, dryRun bool, timeout time.Duration) *Gandi {
	return NewFromConfig(config.Config{
		APIKey:              apikey, //nolint:staticcheck // keep deprecated APIKey for compatibility
		PersonalAccessToken: pat,
		SharingID:           sharingID,
		Debug:               debug,
		DryRun:              dryRun,
		APIURL:              apiurl,
		Timeout:             timeout,
	})
}

// NewFromConfig instantiates a new Gandi client from config.
func NewFromConfig(cfg config.Config) *Gandi {
	apiurl := cfg.APIURL
	if apiurl == "" {
		apiurl = config.APIURL
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = config.Timeout
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	logger := cfg.Logger
	if logger == nil && cfg.Debug {
		logger = log.Printf
	}
	userAgent := cfg.UserAgent
	if userAgent == "" {
		userAgent = defaultUserAgent
	}
	return &Gandi{
		apikey:     cfg.APIKey, //nolint:staticcheck // keep deprecated APIKey for compatibility
		pat:        cfg.PersonalAccessToken,
		endpoint:   apiurl + "/v5/",
		sharingID:  cfg.SharingID,
		debug:      cfg.Debug,
		dryRun:     cfg.DryRun,
		timeout:    timeout,
		httpClient: httpClient,
		userAgent:  userAgent,
		logger:     logger,
	}
}

// SetEndpoint sets the URL to the endpoint. It takes a string defining the subpath under https://api.gandi.net/v5/
func (g *Gandi) SetEndpoint(endpoint string) {
	g.endpoint = g.endpoint + endpoint
}

// GetEndpoint gets the URL of the endpoint.
func (g *Gandi) GetEndpoint() string {
	return g.endpoint
}

// Get issues a GET request. It takes a subpath rooted in the endpoint. Response data is written to the recipient.
// Returns the response headers and any error
func (g *Gandi) Get(path string, params, recipient any) (http.Header, error) {
	return g.GetWithContext(context.Background(), path, params, recipient)
}

// GetWithContext issues a GET request with a context.
func (g *Gandi) GetWithContext(ctx context.Context, path string, params, recipient any) (http.Header, error) {
	return g.askGandi(ctx, http.MethodGet, path, params, recipient)
}

// GetCollection supports pagination on GET requests. It takes a subpath rooted in the endpoint.
// Returns the response headers and any error
func (g *Gandi) GetCollection(path string, params any) (http.Header, []json.RawMessage, error) {
	return g.GetCollectionWithContext(context.Background(), path, params)
}

// GetCollectionWithContext supports pagination on GET requests with a context.
func (g *Gandi) GetCollectionWithContext(ctx context.Context, path string, params any) (http.Header, []json.RawMessage, error) {
	return g.askGandiCollection(ctx, http.MethodGet, path, params)
}

// Post issues a POST request. It takes a subpath rooted in the endpoint. Response data is written to the recipient.
// Returns the response headers and any error
func (g *Gandi) Post(path string, params, recipient any) (http.Header, error) {
	return g.PostWithContext(context.Background(), path, params, recipient)
}

// PostWithContext issues a POST request with a context.
func (g *Gandi) PostWithContext(ctx context.Context, path string, params, recipient any) (http.Header, error) {
	return g.askGandi(ctx, http.MethodPost, path, params, recipient)
}

// Patch issues a PATCH request. It takes a subpath rooted in the endpoint. Response data is written to the recipient.
// Returns the response headers and any error
func (g *Gandi) Patch(path string, params, recipient any) (http.Header, error) {
	return g.PatchWithContext(context.Background(), path, params, recipient)
}

// PatchWithContext issues a PATCH request with a context.
func (g *Gandi) PatchWithContext(ctx context.Context, path string, params, recipient any) (http.Header, error) {
	return g.askGandi(ctx, http.MethodPatch, path, params, recipient)
}

// Delete issues a DELETE request. It takes a subpath rooted in the endpoint. Response data is written to the recipient.
// Returns the response headers and any error
func (g *Gandi) Delete(path string, params, recipient any) (http.Header, error) {
	return g.DeleteWithContext(context.Background(), path, params, recipient)
}

// DeleteWithContext issues a DELETE request with a context.
func (g *Gandi) DeleteWithContext(ctx context.Context, path string, params, recipient any) (http.Header, error) {
	return g.askGandi(ctx, http.MethodDelete, path, params, recipient)
}

// Put issues a PUT request. It takes a subpath rooted in the endpoint. Response data is written to the recipient.
// Returns the response headers and any error
func (g *Gandi) Put(path string, params, recipient any) (http.Header, error) {
	return g.PutWithContext(context.Background(), path, params, recipient)
}

// PutWithContext issues a PUT request with a context.
func (g *Gandi) PutWithContext(ctx context.Context, path string, params, recipient any) (http.Header, error) {
	return g.askGandi(ctx, http.MethodPut, path, params, recipient)
}

func (g *Gandi) askGandi(ctx context.Context, method, path string, params, recipient any) (http.Header, error) {
	header, body, err := g.doAskGandi(ctx, method, path, params, nil)
	if err != nil {
		return nil, err
	}
	if recipient == nil {
		return header, nil
	}
	return header, json.Unmarshal(body, &recipient)
}

// askGandiCollection gets a resource collection even if it is
// paginated: it sends queries until all elements have been retrieved.
// Note this method only works if the API returns a list of objects.
func (g *Gandi) askGandiCollection(ctx context.Context, method, path string, params any) (http.Header, []json.RawMessage, error) {
	var (
		elements []json.RawMessage
		header   http.Header
	)
	nextPath := path
	nextParams := params
	for {
		var partial []json.RawMessage
		respHeader, err := g.askGandi(ctx, method, nextPath, nextParams, &partial)
		if err != nil {
			return nil, nil, err
		}
		header = respHeader
		elements = append(elements, partial...)

		next := ""
		for _, l := range link.Parse(respHeader.Get("Link")) {
			if l.Rel == "next" {
				next = l.URI
				break
			}
		}
		if next == "" {
			break
		}
		nextPath = strings.TrimPrefix(next, g.GetEndpoint())
		nextParams = nil
	}
	return header, elements, nil
}

// GetBytes issues a GET request but does not attempt to parse any response into JSON.
// It returns the response headers, a byteslice of the response, and any error
func (g *Gandi) GetBytes(path string, params any) (http.Header, []byte, error) {
	return g.GetBytesWithContext(context.Background(), path, params)
}

// GetBytesWithContext issues a GET request with a context and returns raw bytes.
func (g *Gandi) GetBytesWithContext(ctx context.Context, path string, params any) (http.Header, []byte, error) {
	headers := [][2]string{{"Accept", "text/plain"}}
	return g.doAskGandi(ctx, http.MethodGet, path, params, headers)
}

func (g *Gandi) buildURL(path string) (string, error) {
	u, err := url.Parse(g.endpoint + path)
	if err != nil {
		return "", fmt.Errorf("parse request URL: %w", err)
	}
	if g.sharingID != "" {
		q := u.Query()
		q.Set("sharing_id", g.sharingID)
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (g *Gandi) newRequest(ctx context.Context, method, requestURL string, p any, extraHeaders [][2]string) (*http.Request, []byte, error) {
	params, err := json.Marshal(p)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal request params: %w", err)
	}
	var (
		body    io.Reader
		reqBody []byte
	)
	if params != nil && string(params) != "null" {
		reqBody = params
		body = bytes.NewReader(params)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, nil, fmt.Errorf("create request: %w", err)
	}
	if g.pat != "" {
		req.Header.Set("Authorization", "Bearer "+g.pat)
	} else if g.apikey != "" {
		req.Header.Set("Authorization", "Apikey "+g.apikey)
	}
	req.Header.Set("Content-Type", "application/json")
	if g.userAgent != "" {
		req.Header.Set("User-Agent", g.userAgent)
	}
	if g.dryRun {
		req.Header.Set("Dry-Run", "1")
	}
	for _, header := range extraHeaders {
		req.Header.Add(header[0], header[1])
	}
	return req, reqBody, nil
}

func (g *Gandi) debugf(format string, args ...any) {
	if g.logger != nil {
		g.logger(format, args...)
	}
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func isTextBody(body []byte) bool {
	return len(body) == 0 || utf8.Valid(body)
}

func curlCommand(req *http.Request, body []byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "curl -X %s", shellQuote(req.Method))
	for k, vs := range req.Header {
		for _, v := range vs {
			fmt.Fprintf(&b, " -H %s", shellQuote(k+": "+v))
		}
	}
	if len(body) > 0 && isTextBody(body) {
		fmt.Fprintf(&b, " -d %s", shellQuote(string(body)))
	}
	fmt.Fprintf(&b, " %s", shellQuote(req.URL.String()))
	return b.String()
}

func decodeResponseError(resp *http.Response, body []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		return nil
	}
	ctype := resp.Header.Get("Content-Type")
	if !strings.Contains(ctype, "application/json") {
		return &types.RequestError{
			Err:        fmt.Errorf("response body is not json for status %d", resp.StatusCode),
			StatusCode: resp.StatusCode,
			Body:       body,
		}
	}
	var message types.StandardResponse
	if err := json.Unmarshal(body, &message); err != nil {
		return &types.RequestError{
			Err:        fmt.Errorf("decode response body: %w", err),
			StatusCode: resp.StatusCode,
			Body:       body,
		}
	}
	var err error
	switch {
	case message.Message != "":
		err = fmt.Errorf("%d: %s", resp.StatusCode, message.Message)
	case len(message.Errors) > 0:
		errs := make([]string, 0, len(message.Errors))
		for _, oneError := range message.Errors {
			errs = append(errs, fmt.Sprintf("%s: %s", oneError.Name, oneError.Description))
		}
		err = fmt.Errorf("%s", strings.Join(errs, ", "))
	default:
		err = fmt.Errorf("%d", resp.StatusCode)
	}
	return &types.RequestError{
		Err:        err,
		StatusCode: resp.StatusCode,
		Body:       body,
		Message:    message.Message,
	}
}

// doAskGandi performs a call to the API. If the HTTP status code of
// the response is not success, the returned error is a RequestError
// (which contains the HTTP StatusCode).
func (g *Gandi) doAskGandi(ctx context.Context, method, path string, p any, extraHeaders [][2]string) (http.Header, []byte, error) {
	requestURL, err := g.buildURL(path)
	if err != nil {
		return nil, nil, err
	}
	req, reqBody, err := g.newRequest(ctx, method, requestURL, p, extraHeaders)
	if err != nil {
		return nil, nil, err
	}
	if g.debug {
		command := curlCommand(req, reqBody)
		if g.logger != nil {
			g.debugf("Request: %s", command)
		} else {
			log.Println("Request:", command)
		}
	}
	httpClient := g.httpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: g.timeout}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response body: %w", err)
	}
	if g.debug {
		var header bytes.Buffer
		for k, e := range resp.Header {
			header.WriteString(fmt.Sprintf("%s: %s ", k, e))
		}
		msg := fmt.Sprintf("Response : [%s] %s", resp.Status, header.String())
		if g.logger != nil {
			g.debugf("%s", msg)
			g.debugf("Response body: %s", string(body))
		} else {
			log.Print(msg)
			log.Printf("Response body: %s", string(body))
		}
	}
	if resp.StatusCode == 204 {
		return resp.Header, []byte("{}"), nil
	}
	if err := decodeResponseError(resp, body); err != nil {
		return resp.Header, body, err
	}
	return resp.Header, body, nil
}

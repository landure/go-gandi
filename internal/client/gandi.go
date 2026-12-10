package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-gandi/go-gandi/config"
	"github.com/go-gandi/go-gandi/types"
	"github.com/peterhellberg/link"
	"moul.io/http2curl"
)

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
}

// New instantiates a new Gandi client
func New(apikey string, pat string, apiurl string, sharingID string, debug bool, dryRun bool, timeout time.Duration) *Gandi {
	if apiurl == "" {
		apiurl = config.APIURL
	}
	endpoint := apiurl + "/v5/"
	if timeout == 0 {
		timeout = config.Timeout
	}
	return &Gandi{
		apikey:     apikey,
		pat:        pat,
		endpoint:   endpoint,
		sharingID:  sharingID,
		debug:      debug,
		dryRun:     dryRun,
		timeout:    timeout,
		httpClient: &http.Client{Timeout: timeout},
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

// doAskGandi performs a call to the API. If the HTTP status code of
// the response is not success, the returned error is a RequestError
// (which contains the HTTP StatusCode).
func (g *Gandi) doAskGandi(ctx context.Context, method, path string, p any, extraHeaders [][2]string) (http.Header, []byte, error) {
	params, err := json.Marshal(p)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal request params: %w", err)
	}
	suffix := ""
	if len(g.sharingID) != 0 {
		suffix += "?sharing_id=" + g.sharingID
	}
	var req *http.Request
	if params != nil && string(params) != "null" {
		req, err = http.NewRequestWithContext(ctx, method, g.endpoint+path+suffix, bytes.NewReader(params))
	} else {
		req, err = http.NewRequestWithContext(ctx, method, g.endpoint+path+suffix, nil)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("create request: %w", err)
	}
	if g.pat != "" {
		req.Header.Add("Authorization", "Bearer "+g.pat)
	} else if g.apikey != "" {
		req.Header.Add("Authorization", "Apikey "+g.apikey)
	}
	req.Header.Add("Content-Type", "application/json")
	if g.dryRun {
		req.Header.Add("Dry-Run", "1")
	}
	for _, header := range extraHeaders {
		req.Header.Add(header[0], header[1])
	}
	if g.debug {
		command, _ := http2curl.GetCurlCommand(req)
		log.Println("Request: ", command)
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
		log.Printf("Response : [%s] %s", resp.Status, header.String())
		log.Printf("Response body: %s", string(body))
	}
	// Delete queries can return a 204 code. In this case, the
	// body is empty. See for instance:
	// https://api.gandi.net/docs/simplehosting/#delete-v5-simplehosting-instances-instance_id
	if resp.StatusCode == 204 {
		return resp.Header, []byte("{}"), nil
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var message types.StandardResponse
		ctype := resp.Header.Get("Content-Type")
		if !strings.Contains(ctype, "application/json") {
			return resp.Header, body, &types.RequestError{
				Err:        fmt.Errorf("response body is not json for status %d", resp.StatusCode),
				StatusCode: resp.StatusCode,
			}
		}

		if err = json.Unmarshal(body, &message); err != nil {
			return resp.Header, body, &types.RequestError{
				Err:        fmt.Errorf("decode response body: %w", err),
				StatusCode: resp.StatusCode,
			}
		}
		if message.Message != "" {
			err = fmt.Errorf("%d: %s", resp.StatusCode, message.Message)
		} else if len(message.Errors) > 0 {
			var errors []string
			for _, oneError := range message.Errors {
				errors = append(errors, fmt.Sprintf("%s: %s", oneError.Name, oneError.Description))
			}
			err = fmt.Errorf("%s", strings.Join(errors, ", "))
		} else {
			err = fmt.Errorf("%d", resp.StatusCode)
		}
		err = &types.RequestError{
			Err:        err,
			StatusCode: resp.StatusCode,
		}
	}
	return resp.Header, body, err
}

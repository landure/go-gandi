package config

import (
	"net/http"
	"time"
)

// Config manages common config for all Gandi API types
type Config struct {
	// APIKey is a deprecated Gandi API key.
	//
	// Deprecated: use PersonalAccessToken instead.
	// See https://api.gandi.net/docs/authentication/.
	APIKey string
	// PersonalAccessToken is a configured token from the Gandi Admin application. Please refer to the Gandi authentication documentation for its creation: https://api.gandi.net/docs/authentication/
	PersonalAccessToken string
	// SharingID is the Organization ID, available from the Organization API
	SharingID string
	// Debug enables verbose debugging of HTTP calls
	Debug bool
	// DryRun prevents the API from making changes. Only certain API calls support it.
	DryRun bool
	// APIURL is the Gandi API URL. By default, it fallbacks to
	// https://api.gandi.net.
	APIURL string
	// Timeout is the timeout for requests against the Gandi API
	Timeout time.Duration
	// HTTPClient is an optional HTTP client used for API requests.
	// When nil, a client with Timeout is created.
	HTTPClient *http.Client
	// UserAgent is an optional User-Agent header value.
	UserAgent string
	// Logger is an optional debug logger. When nil, debug output is disabled.
	Logger func(string, ...any)
}

const (
	// APIURL is the default Config.APIURL value
	APIURL = "https://api.gandi.net"
	// SandboxAPIURL is the URL of the Gandi Sandbox API
	SandboxAPIURL = "https://api.sandbox.gandi.net"
	// Timeout is the default timeout of 5 seconds
	Timeout = 5 * time.Second
)

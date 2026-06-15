// Package zhihu is the library behind the zhihu command line:
// the HTTP client, request shaping, and typed data models for the Zhihu (知乎)
// Q&A platform.
//
// The Android User-Agent trick: the hot-list and suggest endpoints work without
// a login session when the client identifies itself as the Zhihu Android app.
// The Client sets User-Agent and x-app-za on every request.
//
// For gated endpoints (question, answers, answer, article, user, search) the
// caller must supply the z_c0 cookie via Config.Cookie.  The client sends it
// as both a Cookie header and an Authorization Bearer header so the Android-UA
// code path also authenticates.
package zhihu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// defaultAndroidUA is the Zhihu Android app User-Agent.
	// This UA bypasses signing requirements on the hot-list and suggest endpoints.
	defaultAndroidUA = "com.zhihu.android/Futurism/6.1.0 (Android 9; Xiaomi MI 8)"

	// appZAHeader is the x-app-za value required alongside the Android UA.
	appZAHeader = "OS=Android&Release=9&Model=MI+8&VersionName=6.1.0&VersionCode=1000&Width=1080&Height=1920&Installer=GooglePlay&DeviceType=AndroidPhone&Brand=Xiaomi"

	// apiVersion is the x-api-version sent on every request.
	apiVersion = "3.0.40"

	// Host is the primary site this client talks to.
	Host = "zhihu.com"
)

// ErrWalled is returned when an endpoint requires authentication and no cookie
// is configured.
var ErrWalled = errors.New("this command requires a Zhihu session cookie (--cookie / ZHIHU_COOKIE)")

// ErrNotFound is returned when the requested resource does not exist.
var ErrNotFound = errors.New("resource not found")

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	AppZA     string
	Cookie    string // z_c0 value, used as Cookie and Authorization Bearer
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with the Android UA and sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.zhihu.com",
		UserAgent: defaultAndroidUA,
		AppZA:     appZAHeader,
		Rate:      200 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to Zhihu over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("x-api-version", apiVersion)
	if c.cfg.AppZA != "" {
		req.Header.Set("x-app-za", c.cfg.AppZA)
	}
	if c.cfg.Cookie != "" {
		// cookie string may already contain "z_c0=" prefix or be the raw token
		ck := c.cfg.Cookie
		if !strings.HasPrefix(ck, "z_c0=") {
			ck = "z_c0=" + ck
		}
		req.Header.Set("Cookie", ck)
		// extract token value for Bearer (Android path also uses Authorization)
		tok := strings.TrimPrefix(ck, "z_c0=")
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, false, ErrWalled
	case http.StatusNotFound:
		return nil, false, ErrNotFound
	case http.StatusTooManyRequests:
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) getJSON(ctx context.Context, url string, out any) error {
	b, err := c.get(ctx, url)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}

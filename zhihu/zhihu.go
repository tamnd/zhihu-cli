// Package zhihu is the library behind the zhihu command line:
// the HTTP client, request shaping, and the typed data models for the Zhihu
// hot list (热榜) and search suggestions.
//
// The Android User-Agent trick: the hot-list and suggest endpoints work without
// a login session when the client identifies itself as the Zhihu Android app.
// The Client sets both User-Agent and x-app-za on every request.
package zhihu

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strconv"
	"sync"
	"time"
)

const (
	// defaultAndroidUA is the Zhihu Android app User-Agent.
	// This UA bypasses the auth requirement on the hot-list and suggest endpoints.
	defaultAndroidUA = "com.zhihu.android/Futurism/6.1.0 (Android 9; Xiaomi MI 8)"

	// appZAHeader is the x-app-za header value required alongside the Android UA.
	appZAHeader = "OS=Android&Release=9&Model=MI+8&VersionName=6.1.0&VersionCode=1000&Width=1080&Height=1920&Installer=GooglePlay&DeviceType=AndroidPhone&Brand=Xiaomi"

	// Host is the site this client talks to.
	Host = "zhihu.com"
)

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	AppZA     string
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

// Hot fetches the current Zhihu hot list.
// It returns at most limit items (pass 0 for the API default of 50).
func (c *Client) Hot(ctx context.Context, limit int) ([]HotItem, error) {
	n := limit
	if n <= 0 || n > 50 {
		n = 50
	}
	u := fmt.Sprintf("%s/api/v3/feed/topstory/hot-lists/total?limit=%d", c.cfg.BaseURL, n)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp hotListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode hot list: %w", err)
	}
	items := make([]HotItem, 0, len(resp.Data))
	for i, d := range resp.Data {
		id := strconv.FormatInt(d.Target.ID, 10)
		items = append(items, HotItem{
			Rank:    i + 1,
			Title:   d.Target.Title,
			Heat:    d.DetailText,
			Answers: d.Target.AnswerCount,
			URL:     "https://www.zhihu.com/question/" + id,
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Suggest fetches autocomplete suggestions for the given query.
// It returns at most limit items.
func (c *Client) Suggest(ctx context.Context, query string, limit int) ([]Suggestion, error) {
	u := fmt.Sprintf("%s/api/v4/search/suggest?q=%s", c.cfg.BaseURL, neturl.QueryEscape(query))
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp suggestResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode suggest: %w", err)
	}
	items := make([]Suggestion, 0, len(resp.Suggest))
	for i, s := range resp.Suggest {
		if s.Query == "" {
			continue
		}
		items = append(items, Suggestion{Rank: i + 1, Query: s.Query})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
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
	if c.cfg.AppZA != "" {
		req.Header.Set("x-app-za", c.cfg.AppZA)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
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

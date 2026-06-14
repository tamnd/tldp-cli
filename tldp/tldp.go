// Package tldp is the library behind the tldp command line:
// the HTTP client, request shaping, and the typed data models for
// The Linux Documentation Project HOWTOs.
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries
// transient failures (429 and 5xx) that any public site throws under load.
package tldp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const DefaultUserAgent = "tldp-cli/dev (+https://github.com/tamnd/tldp-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://tldp.org",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to tldp.org over HTTP.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get: %w", lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.httpClient.Do(req)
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

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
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
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// howtoRe matches HREF + link text + CITETITLE in the TLDP HOWTO index HTML.
// The (?is) flags make it case-insensitive and dot-matches-newline.
var howtoRe = regexp.MustCompile(`(?is)HREF="\.\./([^"]+)"[^>]*>\s*([^<]+?)\s*</A>.*?<I\s+CLASS="CITETITLE">([^<]+)</I>`)

func parseHOWTOs(html string, limit int) []HOWTO {
	matches := howtoRe.FindAllStringSubmatch(html, -1)
	var out []HOWTO
	rank := 0
	for _, m := range matches {
		href := m[1]
		// Skip navigation links that nest another "../" (would be "../../...")
		if strings.Contains(href, "../") {
			continue
		}
		name := strings.TrimSpace(m[2])
		title := strings.TrimSpace(m[3])
		if name == "" || title == "" {
			continue
		}
		rank++
		if limit > 0 && rank > limit {
			break
		}
		out = append(out, HOWTO{
			Rank:  rank,
			Name:  name,
			Title: title,
			URL:   "https://tldp.org/HOWTO/" + href,
		})
	}
	return out
}

// List fetches all HOWTOs from the TLDP index page.
func (c *Client) List(ctx context.Context, limit int) ([]HOWTO, error) {
	raw, err := c.get(ctx, c.cfg.BaseURL+"/HOWTO/HOWTO-INDEX/howtos.html")
	if err != nil {
		return nil, err
	}
	return parseHOWTOs(string(raw), limit), nil
}

// Search searches HOWTOs by name or title (client-side filtering).
func (c *Client) Search(ctx context.Context, query string, limit int) ([]HOWTO, error) {
	all, err := c.List(ctx, 0)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var out []HOWTO
	rank := 0
	for _, h := range all {
		if strings.Contains(strings.ToLower(h.Name), q) || strings.Contains(strings.ToLower(h.Title), q) {
			rank++
			h.Rank = rank
			out = append(out, h)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

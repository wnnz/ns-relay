package nodeseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/wnnz/ns-relay/internal/sysproxy"
	"github.com/wnnz/ns-relay/internal/vault"
)

const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// Client manages rate-limited, cached HTTP calls to official NodeSeek endpoints.
type Client struct {
	httpClient      *http.Client
	limiter         *rate.Limiter
	vault           *vault.Service
	cache           *TTLCache
	baseURL         string
	rssURL          string
	searchMu        sync.Mutex
	lastSearchAt    time.Time
	searchCooldown  time.Duration
	searchRetryWait time.Duration
}

// ClientOptions configures a NodeSeek relay Client.
type ClientOptions struct {
	BaseURL      string
	RSSURL       string
	ProxyURL     string
	RateLimitRPS float64
	Vault        *vault.Service
}

// NewClient constructs a NodeSeek Client with rate limiting and optional/system proxy transport.
func NewClient(opts ClientOptions) (*Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	proxyFn, err := sysproxy.ProxyFunc(opts.ProxyURL)
	if err != nil {
		return nil, err
	}
	transport.Proxy = proxyFn
	rps := opts.RateLimitRPS
	if rps <= 0 {
		rps = 2
	}
	burst := int(rps) + 2
	if burst < 3 {
		burst = 3
	}

	return &Client{
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   32 * time.Second,
		},
		limiter:         rate.NewLimiter(rate.Limit(rps), burst),
		vault:           opts.Vault,
		cache:           NewTTLCache(),
		baseURL:         strings.TrimRight(opts.BaseURL, "/"),
		rssURL:          opts.RSSURL,
		searchCooldown:  2200 * time.Millisecond,
		searchRetryWait: 2250 * time.Millisecond,
	}, nil
}

// LoadCredentials decrypts the stored NodeSeek browser session if present.
func (c *Client) LoadCredentials(ctx context.Context) (Credentials, bool, map[string]any, error) {
	if c.vault == nil {
		return Credentials{}, false, nil, nil
	}
	var creds Credentials
	ok, meta, err := c.vault.LoadJSON(ctx, vault.KeyNodeSeekCreds, &creds)
	return creds, ok, meta, err
}

// ClearCredentials deletes stored NodeSeek session credentials and flushes cache.
func (c *Client) ClearCredentials(ctx context.Context) error {
	c.cache.Clear()
	if c.vault == nil {
		return nil
	}
	err := c.vault.Delete(ctx, vault.KeyNodeSeekCreds)
	c.cache.Clear()
	return err
}

// doRequest executes a rate-limited request against upstream with optional credentials and headers.
func (c *Client) doRequest(ctx context.Context, method, targetURL string, body []byte, extraHeaders map[string]string, requireAuth bool) ([]byte, http.Header, int, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, nil, 0, err
	}
	creds, bound, _, err := c.LoadCredentials(ctx)
	if err != nil {
		return nil, nil, 0, err
	}
	if requireAuth && (!bound || strings.TrimSpace(creds.Cookie) == "") {
		return nil, nil, 0, newNotBoundError()
	}

	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, targetURL, reader)
	if err != nil {
		return nil, nil, 0, err
	}

	ua := creds.UserAgent
	if ua == "" {
		ua = defaultUserAgent
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if isSameOriginURL(req.URL, c.baseURL) {
		req.Header.Set("Referer", c.baseURL+"/")
		req.Header.Set("Origin", c.baseURL)
		if bound && creds.Cookie != "" {
			req.Header.Set("Cookie", creds.Cookie)
		}
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, 0, newUnavailableError(err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, resp.Header, resp.StatusCode, newUnavailableError(err)
	}

	if isCloudflareChallenge(resp.StatusCode, resp.Header, payload) {
		return payload, resp.Header, resp.StatusCode, newChallengeError()
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return payload, resp.Header, resp.StatusCode, newSessionExpiredError()
	}
	return payload, resp.Header, resp.StatusCode, nil
}

func (c *Client) postJSON(ctx context.Context, path string, payload any, csrfToken string) (map[string]any, error) {
	return c.postJSONWithReferer(ctx, path, "", payload, csrfToken)
}

func (c *Client) postJSONWithReferer(ctx context.Context, path, refererPath string, payload any, csrfToken string) (map[string]any, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{
		"Content-Type":     "application/json",
		"Accept":           "application/json, text/plain, */*",
		"X-Requested-With": "XMLHttpRequest",
	}
	if refererPath != "" {
		headers["Referer"] = c.baseURL + refererPath
	}
	if csrfToken != "" {
		headers["csrf-token"] = csrfToken
	}

	body, _, status, err := c.doRequest(ctx, http.MethodPost, c.baseURL+path, raw, headers, true)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		if status >= 400 {
			return nil, newRejectedError(fmt.Sprintf("上游返回状态码 %d", status))
		}
		return nil, newUnavailableError(err)
	}
	if status == http.StatusForbidden || status == http.StatusUnauthorized {
		return out, newSessionExpiredError()
	}
	return out, nil
}

func isCloudflareChallenge(status int, header http.Header, body []byte) bool {
	if header.Get("cf-mitigated") == "challenge" {
		return true
	}
	if status != http.StatusForbidden && status != http.StatusServiceUnavailable {
		return false
	}
	snippet := strings.ToLower(string(body[:min(len(body), 2048)]))
	return strings.Contains(snippet, "just a moment") ||
		strings.Contains(snippet, "cf-browser-verification") ||
		strings.Contains(snippet, "challenges.cloudflare.com")
}

func isSameOriginURL(target *url.URL, baseRaw string) bool {
	if target == nil || baseRaw == "" {
		return false
	}
	base, err := url.Parse(baseRaw)
	if err != nil || base.Host == "" {
		return false
	}
	return strings.EqualFold(target.Scheme, base.Scheme) && strings.EqualFold(target.Host, base.Host)
}

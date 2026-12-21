package nodeimage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const maxProxyImageBytes = 15 << 20

// ProxyError classifies image proxy validation or upstream failures for thin HTTP handlers.
type ProxyError struct {
	Status  int
	Code    string
	Message string
}

func (e *ProxyError) Error() string { return e.Message }

// ProxiedImage holds a validated upstream image stream ready to relay to the client.
type ProxiedImage struct {
	ContentType string
	Body        io.ReadCloser
}

var (
	proxyClientMu   sync.RWMutex
	proxyHTTPClient = buildProxyHTTPClient(nil)
)

// ConfigureProxy sets an optional upstream HTTP/SOCKS5 proxy for relayed image fetches.
func ConfigureProxy(rawProxyURL string) error {
	trimmed := strings.TrimSpace(rawProxyURL)
	var parsed *url.URL
	if trimmed != "" {
		u, err := url.Parse(trimmed)
		if err != nil {
			return fmt.Errorf("invalid UPSTREAM_PROXY: %w", err)
		}
		parsed = u
	}
	proxyClientMu.Lock()
	proxyHTTPClient = buildProxyHTTPClient(parsed)
	proxyClientMu.Unlock()
	return nil
}

func getProxyHTTPClient() *http.Client {
	proxyClientMu.RLock()
	c := proxyHTTPClient
	proxyClientMu.RUnlock()
	return c
}

func buildProxyHTTPClient(proxyURL *url.URL) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	} else {
		transport.Proxy = nil
		transport.DialContext = safeDialContext
	}
	return &http.Client{
		Timeout:   20 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if _, err := ValidateProxyTarget(req.URL.String()); err != nil {
				return err
			}
			if !isTrustedRefererHost(strings.ToLower(req.URL.Hostname())) {
				req.Header.Del("Referer")
			}
			return nil
		},
	}
}

// FetchProxyImage fetches an external image safely with SSRF protection and NodeSeek/NodeImage referer support.
func FetchProxyImage(ctx context.Context, rawURL string) (*ProxiedImage, error) {
	parsed, err := ValidateProxyTarget(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, &ProxyError{Status: http.StatusBadRequest, Code: "INVALID_IMAGE_URL", Message: err.Error()}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, &ProxyError{Status: http.StatusBadRequest, Code: "INVALID_IMAGE_URL", Message: "无效的图片地址"}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
	hostLower := strings.ToLower(parsed.Hostname())
	if isTrustedRefererHost(hostLower) {
		req.Header.Set("Referer", "https://www.nodeseek.com/")
	}

	resp, err := getProxyHTTPClient().Do(req)
	if err != nil {
		return nil, &ProxyError{Status: http.StatusBadGateway, Code: "IMAGE_PROXY_FAILED", Message: "拉取上游图片失败"}
	}
	if resp.StatusCode >= 400 {
		_ = resp.Body.Close()
		return nil, &ProxyError{Status: resp.StatusCode, Code: "UPSTREAM_STATUS", Message: "上游图片不可用"}
	}

	ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
	if ct != "" && !strings.HasPrefix(ct, "image/") && !strings.HasPrefix(ct, "application/octet-stream") {
		_ = resp.Body.Close()
		return nil, &ProxyError{Status: http.StatusUnsupportedMediaType, Code: "NOT_AN_IMAGE", Message: "目标资源不是图片"}
	}
	if ct == "" {
		ct = "image/png"
	}
	return &ProxiedImage{
		ContentType: ct,
		Body:        &limitedReadCloser{Reader: io.LimitReader(resp.Body, maxProxyImageBytes), Closer: resp.Body},
	}, nil
}

type limitedReadCloser struct {
	io.Reader
	io.Closer
}

// ValidateProxyTarget rejects non-HTTP(S) and private/loopback SSRF targets.
func ValidateProxyTarget(raw string) (*url.URL, error) {
	if raw == "" || len(raw) > 2048 {
		return nil, errors.New("无效的图片地址")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, errors.New("仅支持 http/https 图片地址")
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return nil, errors.New("禁止代理内网地址")
	}
	if ip := net.ParseIP(host); ip != nil && isBlockedIP(ip) {
		return nil, errors.New("禁止代理私网 IP")
	}
	return u, nil
}

func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, errors.New("无法解析目标主机")
	}
	for _, ip := range ips {
		if isBlockedIP(ip.IP) {
			return nil, errors.New("拒绝访问私网地址")
		}
	}
	dialer := net.Dialer{Timeout: 10 * time.Second}
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

func isTrustedRefererHost(hostLower string) bool {
	return hostLower == "nodeseek.com" ||
		strings.HasSuffix(hostLower, ".nodeseek.com") ||
		hostLower == "nodeimage.com" ||
		strings.HasSuffix(hostLower, ".nodeimage.com") ||
		hostLower == "111666.best" ||
		strings.HasSuffix(hostLower, ".111666.best")
}

func isBlockedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		// RFC 6598 Carrier-Grade NAT / Tailscale / cloud metadata (100.64.0.0/10)
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return true
		}
		// RFC 2544 benchmark range (198.18.0.0/15)
		if ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19) {
			return true
		}
	}
	return false
}

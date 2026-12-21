package sysproxy

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

var (
	defaultMu sync.RWMutex
	defaultFn func(*http.Request) (*url.URL, error) = func(req *http.Request) (*url.URL, error) {
		return resolveWithFallback(req, nil)
	}
)

// ProxyFunc builds a proxy selector with priority:
// 1) bypass loopback; 2) explicit UPSTREAM_PROXY; 3) HTTP_PROXY/HTTPS_PROXY env; 4) OS system proxy.
func ProxyFunc(explicitProxy string) (func(*http.Request) (*url.URL, error), error) {
	var parsed *url.URL
	trimmed := strings.TrimSpace(explicitProxy)
	if trimmed != "" {
		u, err := ParseProxyServer(trimmed, "https")
		if err != nil {
			return nil, fmt.Errorf("invalid UPSTREAM_PROXY: %w", err)
		}
		parsed = u
	}
	return func(req *http.Request) (*url.URL, error) {
		return resolveWithFallback(req, parsed)
	}, nil
}

// InstallDefault configures http.DefaultTransport and package-level Resolve to honor
// explicit UPSTREAM_PROXY, env proxies, and Windows system proxy automatically.
func InstallDefault(explicitProxy string) error {
	fn, err := ProxyFunc(explicitProxy)
	if err != nil {
		return err
	}
	defaultMu.Lock()
	defaultFn = fn
	defaultMu.Unlock()

	if tr, ok := http.DefaultTransport.(*http.Transport); ok {
		tr.Proxy = fn
	}
	return nil
}

// Resolve returns the effective proxy URL for req using the installed proxy strategy.
func Resolve(req *http.Request) (*url.URL, error) {
	defaultMu.RLock()
	fn := defaultFn
	defaultMu.RUnlock()
	if fn == nil || req == nil {
		return nil, nil
	}
	return fn(req)
}

// DescribeActive returns a concise human-readable description of the active outbound proxy mode.
func DescribeActive(explicitProxy string) string {
	trimmed := strings.TrimSpace(explicitProxy)
	if trimmed != "" {
		if u, err := ParseProxyServer(trimmed, "https"); err == nil && u != nil {
			return "explicit (" + u.Redacted() + ")"
		}
		return "explicit"
	}
	probe, _ := http.NewRequest(http.MethodGet, "https://www.nodeseek.com/", nil)
	if u, err := http.ProxyFromEnvironment(probe); err == nil && u != nil {
		return "env (" + u.Redacted() + ")"
	}
	if summary := systemProxySummary(); summary != "" {
		return "system (" + summary + ")"
	}
	return "direct"
}

func resolveWithFallback(req *http.Request, explicit *url.URL) (*url.URL, error) {
	if req == nil || req.URL == nil {
		return nil, nil
	}
	if isLoopbackHost(req.URL.Hostname()) {
		return nil, nil
	}
	if explicit != nil {
		return explicit, nil
	}
	if envURL, err := http.ProxyFromEnvironment(req); err == nil && envURL != nil {
		return envURL, nil
	}
	return systemProxyForRequest(req)
}

// ParseProxyServer parses both single proxy strings (127.0.0.1:7890, http://..., socks5://...)
// and Windows per-scheme strings (http=127.0.0.1:7890;https=127.0.0.1:7890;socks=127.0.0.1:7891).
func ParseProxyServer(raw, reqScheme string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	candidate := raw
	if strings.Contains(raw, "=") {
		byScheme := map[string]string{}
		for _, part := range strings.Split(raw, ";") {
			part = strings.TrimSpace(part)
			eq := strings.IndexByte(part, '=')
			if eq <= 0 {
				continue
			}
			k := strings.ToLower(strings.TrimSpace(part[:eq]))
			v := strings.TrimSpace(part[eq+1:])
			if v != "" {
				byScheme[k] = v
			}
		}
		schemeLower := strings.ToLower(strings.TrimSpace(reqScheme))
		switch {
		case byScheme[schemeLower] != "":
			candidate = byScheme[schemeLower]
		case byScheme["https"] != "":
			candidate = byScheme["https"]
		case byScheme["http"] != "":
			candidate = byScheme["http"]
		case byScheme["socks"] != "":
			candidate = "socks5://" + strings.TrimPrefix(strings.TrimPrefix(byScheme["socks"], "socks://"), "socks5://")
		default:
			return nil, nil
		}
	}

	if !strings.Contains(candidate, "://") {
		candidate = "http://" + candidate
	}
	u, err := url.Parse(candidate)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("malformed proxy address %q", raw)
	}
	return u, nil
}

// ShouldBypass checks whether host matches loopback or Windows ProxyOverride wildcard rules.
func ShouldBypass(host, overrideList string) bool {
	hostLower := strings.ToLower(strings.TrimSpace(host))
	if hostLower == "" || isLoopbackHost(hostLower) {
		return true
	}
	if strings.TrimSpace(overrideList) == "" {
		return false
	}
	for _, entry := range strings.Split(overrideList, ";") {
		pat := strings.ToLower(strings.TrimSpace(entry))
		if pat == "" {
			continue
		}
		if pat == "<local>" {
			if !strings.Contains(hostLower, ".") {
				return true
			}
			continue
		}
		if matchSimpleWildcard(pat, hostLower) {
			return true
		}
	}
	return false
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" || h == "127.0.0.1" || h == "::1" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func matchSimpleWildcard(pattern, value string) bool {
	if pattern == "*" || pattern == value {
		return true
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") && len(pattern) > 2 {
		return strings.Contains(value, pattern[1:len(pattern)-1])
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(value, pattern[1:])
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(value, pattern[:len(pattern)-1])
	}
	return false
}

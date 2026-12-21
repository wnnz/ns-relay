//go:build windows

package sysproxy

import (
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

const internetSettingsPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

type winProxySnapshot struct {
	enabled  bool
	server   string
	override string
	at       time.Time
}

var (
	winProxyMu    sync.Mutex
	winProxyCache winProxySnapshot
)

func readWindowsProxy() winProxySnapshot {
	winProxyMu.Lock()
	defer winProxyMu.Unlock()

	if time.Since(winProxyCache.at) < 2*time.Second {
		return winProxyCache
	}
	snap := winProxySnapshot{at: time.Now()}
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsPath, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if en, _, err := k.GetIntegerValue("ProxyEnable"); err == nil && en == 1 {
			snap.enabled = true
		}
		if srv, _, err := k.GetStringValue("ProxyServer"); err == nil {
			snap.server = srv
		}
		if ov, _, err := k.GetStringValue("ProxyOverride"); err == nil {
			snap.override = ov
		}
	}
	winProxyCache = snap
	return snap
}

func systemProxyForRequest(req *http.Request) (*url.URL, error) {
	if req == nil || req.URL == nil {
		return nil, nil
	}
	snap := readWindowsProxy()
	if !snap.enabled || snap.server == "" {
		return nil, nil
	}
	if ShouldBypass(req.URL.Hostname(), snap.override) {
		return nil, nil
	}
	return ParseProxyServer(snap.server, req.URL.Scheme)
}

func systemProxySummary() string {
	snap := readWindowsProxy()
	if !snap.enabled || snap.server == "" {
		return ""
	}
	if u, err := ParseProxyServer(snap.server, "https"); err == nil && u != nil {
		return u.Redacted()
	}
	return snap.server
}

//go:build !windows

package sysproxy

import (
	"net/http"
	"net/url"
)

func systemProxyForRequest(_ *http.Request) (*url.URL, error) {
	return nil, nil
}

func systemProxySummary() string {
	return ""
}

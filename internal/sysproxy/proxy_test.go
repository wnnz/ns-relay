package sysproxy

import (
	"net/http"
	"testing"
)

func TestParseProxyServerFormats(t *testing.T) {
	u, err := ParseProxyServer("127.0.0.1:7890", "https")
	if err != nil || u == nil || u.String() != "http://127.0.0.1:7890" {
		t.Fatalf("unexpected host:port parse: u=%v err=%v", u, err)
	}

	u, err = ParseProxyServer("socks5://127.0.0.1:7891", "https")
	if err != nil || u == nil || u.String() != "socks5://127.0.0.1:7891" {
		t.Fatalf("unexpected socks5 parse: u=%v err=%v", u, err)
	}

	u, err = ParseProxyServer("http=127.0.0.1:7890;https=127.0.0.1:7892;socks=127.0.0.1:7891", "https")
	if err != nil || u == nil || u.String() != "http://127.0.0.1:7892" {
		t.Fatalf("unexpected multi-scheme parse: u=%v err=%v", u, err)
	}

	u, err = ParseProxyServer("socks=127.0.0.1:1080", "https")
	if err != nil || u == nil || u.String() != "socks5://127.0.0.1:1080" {
		t.Fatalf("unexpected socks-only parse: u=%v err=%v", u, err)
	}
}

func TestShouldBypassAndLoopbackSafety(t *testing.T) {
	ov := "localhost;127.*;192.168.*;*.local;<local>"
	for _, host := range []string{"localhost", "127.0.0.1", "::1", "192.168.1.5", "nas.local", "intranet"} {
		if !ShouldBypass(host, ov) {
			t.Fatalf("expected %q to bypass proxy", host)
		}
	}
	if ShouldBypass("www.nodeseek.com", ov) {
		t.Fatal("expected www.nodeseek.com NOT to bypass proxy")
	}

	fn, err := ProxyFunc("http://127.0.0.1:7890")
	if err != nil {
		t.Fatalf("ProxyFunc failed: %v", err)
	}
	localReq, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:18080/test", nil)
	if got, err := fn(localReq); err != nil || got != nil {
		t.Fatalf("expected loopback request to bypass explicit proxy, got=%v err=%v", got, err)
	}
	extReq, _ := http.NewRequest(http.MethodGet, "https://www.nodeseek.com/", nil)
	if got, err := fn(extReq); err != nil || got == nil || got.Host != "127.0.0.1:7890" {
		t.Fatalf("expected external request to use explicit proxy, got=%v err=%v", got, err)
	}
}

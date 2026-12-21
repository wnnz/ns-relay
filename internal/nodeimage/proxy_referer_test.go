package nodeimage

import "testing"

func TestIsTrustedRefererHostForBenchmarkImages(t *testing.T) {
	trusted := []string{
		"nodeseek.com",
		"www.nodeseek.com",
		"nodeimage.com",
		"cdn.nodeimage.com",
		"111666.best",
		"i.111666.best",
	}
	for _, host := range trusted {
		if !isTrustedRefererHost(host) {
			t.Fatalf("expected %q to be trusted for NodeSeek referer", host)
		}
	}

	untrusted := []string{
		"tcpquality.ibsgss.uk",
		"evil-111666.best",
		"example.com",
	}
	for _, host := range untrusted {
		if isTrustedRefererHost(host) {
			t.Fatalf("expected %q NOT to receive NodeSeek referer", host)
		}
	}
}

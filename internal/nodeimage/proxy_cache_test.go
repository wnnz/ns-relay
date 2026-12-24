package nodeimage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFetchProxyImageCachedSingleflightAndETag(t *testing.T) {
	origDirect := directSafeClient
	origProxied := proxiedClient
	t.Cleanup(func() {
		directSafeClient = origDirect
		proxiedClient = origProxied
	})

	var upstreamHits atomic.Int32
	payload := []byte("\x89PNG\r\n\x1a\nfake-avatar-bytes")
	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			upstreamHits.Add(1)
			time.Sleep(25 * time.Millisecond)
			h := make(http.Header)
			h.Set("Content-Type", "image/png")
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     h,
				Body:       io.NopCloser(bytes.NewReader(payload)),
			}, nil
		}),
	}
	directSafeClient = mockClient
	proxiedClient = mockClient

	target := "https://www.nodeseek.com/avatar/999991.png"
	const workers = 10
	var wg sync.WaitGroup
	etags := make([]string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			img, err := FetchProxyImageCached(context.Background(), target)
			if err != nil {
				t.Errorf("worker %d failed: %v", idx, err)
				return
			}
			defer img.Body.Close()
			got, _ := io.ReadAll(img.Body)
			if !bytes.Equal(got, payload) {
				t.Errorf("worker %d payload mismatch", idx)
			}
			etags[idx] = img.ETag
		}(i)
	}
	wg.Wait()

	if got := upstreamHits.Load(); got != 1 {
		t.Fatalf("expected singleflight to hit upstream once, got %d", got)
	}
	if etags[0] == "" {
		t.Fatal("expected non-empty ETag for cached small avatar")
	}

	// Subsequent call must hit memory cache without calling upstream again.
	img2, err := FetchProxyImageCached(context.Background(), target)
	if err != nil {
		t.Fatalf("cached fetch failed: %v", err)
	}
	_ = img2.Body.Close()
	if got := upstreamHits.Load(); got != 1 {
		t.Fatalf("expected cached hit without upstream call, got %d", got)
	}
}

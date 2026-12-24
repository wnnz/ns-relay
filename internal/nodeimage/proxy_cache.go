package nodeimage

import (
	"bytes"
	"container/list"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	maxCachedAssetBytes = 256 << 10
	maxCacheTotalBytes  = 24 << 20
	maxCacheItems       = 320
	proxyCacheTTL       = 30 * time.Minute
)

type cachedAsset struct {
	key         string
	contentType string
	etag        string
	data        []byte
	expiresAt   time.Time
}

type assetLRUCache struct {
	mu         sync.Mutex
	ll         *list.List
	items      map[string]*list.Element
	totalBytes int
}

func newAssetLRUCache() *assetLRUCache {
	return &assetLRUCache{
		ll:    list.New(),
		items: make(map[string]*list.Element),
	}
}

func (c *assetLRUCache) get(key string) (cachedAsset, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return cachedAsset{}, false
	}
	entry := el.Value.(*cachedAsset)
	if time.Now().After(entry.expiresAt) {
		c.removeElement(el)
		return cachedAsset{}, false
	}
	c.ll.MoveToFront(el)
	return *entry, true
}

func (c *assetLRUCache) put(asset cachedAsset) {
	size := len(asset.data)
	if size == 0 || size > maxCachedAssetBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, ok := c.items[asset.key]; ok {
		c.removeElement(existing)
	}
	for (c.ll.Len() >= maxCacheItems || c.totalBytes+size > maxCacheTotalBytes) && c.ll.Len() > 0 {
		back := c.ll.Back()
		if back == nil {
			break
		}
		c.removeElement(back)
	}
	cp := asset
	el := c.ll.PushFront(&cp)
	c.items[asset.key] = el
	c.totalBytes += size
}

func (c *assetLRUCache) removeElement(el *list.Element) {
	c.ll.Remove(el)
	entry := el.Value.(*cachedAsset)
	delete(c.items, entry.key)
	c.totalBytes -= len(entry.data)
}

var (
	proxyLRU   = newAssetLRUCache()
	proxyGroup singleflight.Group
)

func computeWeakETag(data []byte) string {
	sum := sha1.Sum(data)
	return `W/"` + hex.EncodeToString(sum[:10]) + `"`
}

func isLikelySmallAsset(rawURL string) bool {
	lower := strings.ToLower(rawURL)
	return strings.Contains(lower, "/avatar/") || strings.Contains(lower, "/static/image/sticker/")
}

// FetchProxyImageCached deduplicates concurrent avatar/sticker fetches via singleflight
// and caches small images (<= 256 KB) in a bounded LRU memory cache with ETag support.
func FetchProxyImageCached(ctx context.Context, rawURL string) (*ProxiedImage, error) {
	key := strings.TrimSpace(rawURL)
	if hit, ok := proxyLRU.get(key); ok {
		return &ProxiedImage{
			ContentType: hit.contentType,
			ETag:        hit.etag,
			Body:        io.NopCloser(bytes.NewReader(hit.data)),
		}, nil
	}

	if isLikelySmallAsset(key) {
		v, err, _ := proxyGroup.Do(key, func() (any, error) {
			if hit, ok := proxyLRU.get(key); ok {
				return hit, nil
			}
			fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
			defer cancel()
			return fetchAndMaybeCache(fetchCtx, key)
		})
		if err != nil {
			return nil, err
		}
		res := v.(fetchOutcome)
		if res.cached != nil {
			return &ProxiedImage{
				ContentType: res.cached.contentType,
				ETag:        res.cached.etag,
				Body:        io.NopCloser(bytes.NewReader(res.cached.data)),
			}, nil
		}
		return res.stream, nil
	}

	out, err := fetchAndMaybeCache(ctx, key)
	if err != nil {
		return nil, err
	}
	if out.cached != nil {
		return &ProxiedImage{
			ContentType: out.cached.contentType,
			ETag:        out.cached.etag,
			Body:        io.NopCloser(bytes.NewReader(out.cached.data)),
		}, nil
	}
	return out.stream, nil
}

type fetchOutcome struct {
	cached *cachedAsset
	stream *ProxiedImage
}

func fetchAndMaybeCache(ctx context.Context, rawURL string) (fetchOutcome, error) {
	upstream, err := FetchProxyImage(ctx, rawURL)
	if err != nil {
		return fetchOutcome{}, err
	}
	probe, readErr := io.ReadAll(io.LimitReader(upstream.Body, maxCachedAssetBytes+1))
	if readErr != nil {
		_ = upstream.Body.Close()
		return fetchOutcome{}, &ProxyError{Status: 502, Code: "IMAGE_PROXY_FAILED", Message: "读取上游图片失败"}
	}
	if len(probe) <= maxCachedAssetBytes {
		_ = upstream.Body.Close()
		asset := cachedAsset{
			key:         rawURL,
			contentType: upstream.ContentType,
			etag:        computeWeakETag(probe),
			data:        probe,
			expiresAt:   time.Now().Add(proxyCacheTTL),
		}
		proxyLRU.put(asset)
		return fetchOutcome{cached: &asset}, nil
	}
	combined := &combinedReadCloser{
		Reader: io.MultiReader(bytes.NewReader(probe), upstream.Body),
		Closer: upstream.Body,
	}
	return fetchOutcome{
		stream: &ProxiedImage{
			ContentType: upstream.ContentType,
			Body:        combined,
		},
	}, nil
}

type combinedReadCloser struct {
	io.Reader
	io.Closer
}

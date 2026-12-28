package nodeimage

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// minimal valid 1x1 PNG header bytes for MIME detection
var samplePNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
}

func TestValidateImage(t *testing.T) {
	name, mime, err := ValidateImage("screenshot.png", samplePNG)
	if err != nil {
		t.Fatalf("expected valid PNG, got error: %v", err)
	}
	if name != "screenshot.png" || mime != "image/png" {
		t.Fatalf("got name=%q mime=%q", name, mime)
	}

	if _, _, err := ValidateImage("bad.txt", []byte("plain text file")); err == nil {
		t.Fatal("expected plain text to fail validation")
	}
}

func TestUploadToMockNodeImage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/upload" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("X-API-Key") != "test-api-key-12345" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if _, _, err := r.FormFile("image"); err != nil {
			t.Fatalf("missing image form field: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"image_id": "img001",
			"filename": "img001.png",
			"size":     len(samplePNG),
			"links": map[string]string{
				"direct":   "https://cdn.nodeimage.com/i/img001.png",
				"markdown": "![screenshot](https://cdn.nodeimage.com/i/img001.png)",
			},
		})
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-api-key-12345", nil)
	res, err := client.Upload(context.Background(), "screenshot.png", samplePNG)
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}
	if res.DirectURL != "https://cdn.nodeimage.com/i/img001.png" || res.Markdown == "" {
		t.Fatalf("unexpected upload result: %+v", res)
	}
}

func TestListImagesNormalizesNestedLinksAndFilename(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/images" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"images": []map[string]any{
				{
					"image_id": "abc123",
					"filename": "abc123.webp",
					"links": map[string]string{
						"direct":   "https://cdn.nodeimage.com/i/abc123.webp",
						"markdown": "![abc123](https://cdn.nodeimage.com/i/abc123.webp)",
					},
				},
				{
					"filename": "GdBoKJ88.png",
				},
			},
		})
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-api-key-12345", nil)
	items, err := client.ListImages(context.Background())
	if err != nil {
		t.Fatalf("ListImages failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 images, got %d", len(items))
	}
	if items[0].ID != "abc123" || items[0].URL != "https://cdn.nodeimage.com/i/abc123.webp" {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	if items[1].ID != "GdBoKJ88" || items[1].URL != "https://cdn.nodeimage.com/i/GdBoKJ88.png" {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}
}

func TestProxiedBlockedIPAllowsFakeIPButBlocksPrivateAndMetadata(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.0.0.5", "172.16.1.2", "192.168.1.1", "169.254.169.254", "100.64.0.1", "::1"}
	for _, raw := range blocked {
		ip := net.ParseIP(raw)
		if !isProxiedBlockedIP(ip) || !isBlockedIP(ip) {
			t.Fatalf("expected %s to be blocked in both direct and proxied modes", raw)
		}
	}
	fakeIP := net.ParseIP("198.18.0.1")
	if isProxiedBlockedIP(fakeIP) {
		t.Fatal("expected TUN fake-ip 198.18.0.1 to be permitted in proxied mode")
	}
	if !isBlockedIP(fakeIP) {
		t.Fatal("expected 198.18.0.1 to remain blocked in direct mode")
	}
}

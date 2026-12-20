package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/storage/memory"
	"github.com/wnnz/ns-relay/internal/vault"
)

func TestSemverAndChecksum(t *testing.T) {
	if !IsNewer("v1.0.0", "v1.0.1") {
		t.Fatal("expected v1.0.1 > v1.0.0")
	}
	if !IsNewer("dev", "v1.0.0") {
		t.Fatal("expected release > dev")
	}
	if IsNewer("v1.2.3", "v1.2.3") {
		t.Fatal("same version must not be newer")
	}
	if IsNewer("v2.0.0", "v1.9.9") {
		t.Fatal("older version must not be newer")
	}
	if !IsNewer("v1.2.0-rc.1", "v1.2.0") {
		t.Fatal("stable release must be newer than prerelease")
	}
	if !IsNewer("v1.2.0-rc.2", "v1.2.0-rc.10") {
		t.Fatal("numeric prerelease rc.10 must be newer than rc.2")
	}
	if IsNewer("v1.2.0-rc.10", "v1.2.0-rc.2") {
		t.Fatal("numeric prerelease rc.2 must not be newer than rc.10")
	}

	wantHash := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	got, ok := ParseChecksum(wantHash+"  nsrelay-linux-amd64\n", "nsrelay-linux-amd64")
	if !ok || got != wantHash {
		t.Fatalf("expected checksum match, got ok=%v hash=%q", ok, got)
	}
}

func TestCheckAndApplyBinaryWithSHA256(t *testing.T) {
	newPayload := []byte("nsrelay-v1.2.0-binary-content")
	sum := sha256.Sum256(newPayload)
	validHex := hex.EncodeToString(sum[:])
	assetName := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)

	badChecksum := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/wnnz/ns-relay/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v1.2.0",
				"name":         "NSRelay v1.2.0",
				"body":         "Release notes",
				"html_url":     "https://github.com/wnnz/ns-relay/releases/tag/v1.2.0",
				"published_at": "2026-12-20T08:00:00Z",
				"assets": []map[string]any{
					{"name": assetName, "browser_download_url": srv.URL + "/dl/" + assetName},
					{"name": "checksums.txt", "browser_download_url": srv.URL + "/dl/checksums.txt"},
				},
			})
		case "/dl/" + assetName:
			_, _ = w.Write(newPayload)
		case "/dl/checksums.txt":
			h := validHex
			if badChecksum {
				h = "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
			}
			_, _ = w.Write([]byte(h + "  " + assetName + "\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, assetName)
	if err := os.WriteFile(target, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	cipher, _ := crypto.NewCipher("test-secret-key-for-updater")
	vaultSvc := vault.NewService(memory.New(), cipher)

	svc := NewService(Options{
		Repo:           "wnnz/ns-relay",
		APIBase:        srv.URL,
		Vault:          vaultSvc,
		CurrentVersion: "v1.1.0",
		TargetPath:     target,
		ModeOverride:   ModeBinary,
	})

	st, err := svc.CheckNow(context.Background(), true)
	if err != nil {
		t.Fatalf("CheckNow failed: %v", err)
	}
	if !st.UpdateAvailable || st.Latest == nil || st.Latest.Tag != "v1.2.0" {
		t.Fatalf("unexpected status: %+v", st)
	}

	// Bad checksum must reject replacement and preserve old binary.
	badChecksum = true
	if _, err := svc.ApplyNow(context.Background()); err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if raw, _ := os.ReadFile(target); string(raw) != "old-binary" {
		t.Fatalf("old binary corrupted after failed checksum: %q", string(raw))
	}

	// Valid checksum replaces atomically.
	badChecksum = false
	res, err := svc.ApplyNow(context.Background())
	if err != nil {
		t.Fatalf("ApplyNow failed: %v", err)
	}
	if !res.Applied || res.Version != "v1.2.0" {
		t.Fatalf("unexpected apply result: %+v", res)
	}
	if raw, _ := os.ReadFile(target); string(raw) != string(newPayload) {
		t.Fatalf("expected replaced binary, got %q", string(raw))
	}
}

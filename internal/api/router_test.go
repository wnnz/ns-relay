package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wnnz/ns-relay/internal/auth"
	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/nodeimage"
	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage/memory"
	"github.com/wnnz/ns-relay/internal/vault"
)

func TestGateAuthAndProtectedRoutes(t *testing.T) {
	store := memory.New()
	cipher, err := crypto.NewCipher("test-master-secret")
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}
	v := vault.NewService(store, cipher)
	ns, err := nodeseek.NewClient(nodeseek.ClientOptions{
		BaseURL: "https://www.nodeseek.com",
		RSSURL:  "https://rss.nodeseek.com/",
		Vault:   v,
	})
	if err != nil {
		t.Fatalf("nodeseek client: %v", err)
	}
	router := NewRouter(Dependencies{
		Store:        store,
		Auth:         auth.NewService(store),
		NodeSeek:     ns,
		NodeImage:    nodeimage.NewClient("https://api.nodeimage.com", "", v),
		CookieSecure: false,
	})

	// 1. Protected route returns 401 without session
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// 2. Setup initial admin
	body, _ := json.Marshal(map[string]string{"username": "admin", "password": "Password123!"})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie after setup")
	}

	// 3. Authenticated request succeeds
	req := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("categories expected 200, got %d", rec.Code)
	}

	// 4. Second setup attempt must be rejected with 409 Conflict
	body2, _ := json.Marshal(map[string]string{"username": "attacker", "password": "Password123!"})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewReader(body2)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate setup expected 409, got %d", rec.Code)
	}

	// 5. Cross-site POST must be blocked by CSRF guard
	csrfReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	csrfReq.AddCookie(cookies[0])
	csrfReq.Header.Set("Sec-Fetch-Site", "cross-site")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, csrfReq)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST expected 403, got %d", rec.Code)
	}
}

func TestValidateProxyTargetBlocksPrivateHosts(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1/a.png",
		"http://10.0.0.1/a.png",
		"http://192.168.1.1/a.png",
		"http://100.100.100.200/latest/meta-data",
		"http://100.64.0.1/a.png",
		"http://localhost:8080/a.png",
		"file:///etc/passwd",
		"javascript:alert(1)",
	}
	for _, u := range blocked {
		if _, err := nodeimage.ValidateProxyTarget(u); err == nil {
			t.Fatalf("expected %q to be rejected", u)
		}
	}
	if _, err := nodeimage.ValidateProxyTarget("https://cdn.nodeimage.com/i/test.png"); err != nil {
		t.Fatalf("expected valid public image URL, got %v", err)
	}
}

func TestDecodeJSONReturns413OnOversizedBody(t *testing.T) {
	oversized := `{"username":"` + strings.Repeat("a", (2<<20)+128) + `","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(oversized))
	rec := httptest.NewRecorder()

	var dst map[string]any
	err := decodeJSON(rec, req, &dst)
	if err == nil {
		t.Fatal("expected oversized payload decode error")
	}
	writeDecodeError(rec, err, "请求体格式无效")
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 Payload Too Large, got %d (%s)", rec.Code, rec.Body.String())
	}
}

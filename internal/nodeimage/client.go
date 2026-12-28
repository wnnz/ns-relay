package nodeimage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/wnnz/ns-relay/internal/vault"
)

var (
	ErrNotConfigured = errors.New("尚未配置 NodeImage API Key，请先在设置页配置")
)

// ConfigStatus summarizes whether NodeImage is configured without exposing the API key.
type ConfigStatus struct {
	Configured bool      `json:"configured"`
	Source     string    `json:"source,omitempty"`
	UpdatedAt  time.Time `json:"updatedAt,omitempty"`
}

// UploadResult is returned after successfully relaying an image to NodeImage.
type UploadResult struct {
	ImageID   string `json:"imageId"`
	Filename  string `json:"filename"`
	Size      int64  `json:"size"`
	DirectURL string `json:"directUrl"`
	Markdown  string `json:"markdown"`
}

// ImageItem represents a hosted image returned by NodeImage's list endpoint.
type ImageItem struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	URL       string `json:"url"`
	Markdown  string `json:"markdown,omitempty"`
	Size      int64  `json:"size,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

type storedKey struct {
	APIKey string `json:"apiKey"`
}

// Client relays image uploads and management calls to official NodeImage APIs.
type Client struct {
	httpClient *http.Client
	vault      *vault.Service
	apiBase    string
	envAPIKey  string
}

// NewClient constructs a NodeImage client.
func NewClient(apiBase, envAPIKey string, v *vault.Service) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		vault:      v,
		apiBase:    strings.TrimRight(apiBase, "/"),
		envAPIKey:  strings.TrimSpace(envAPIKey),
	}
}

// Status checks whether an API key is available from vault or environment.
func (c *Client) Status(ctx context.Context) (ConfigStatus, error) {
	if c.vault != nil {
		var saved storedKey
		ok, meta, err := c.vault.LoadJSON(ctx, vault.KeyNodeImageToken, &saved)
		if err != nil {
			return ConfigStatus{}, err
		}
		if ok && saved.APIKey != "" {
			st := ConfigStatus{Configured: true, Source: "vault"}
			if ts, _ := meta["updatedAt"].(string); ts != "" {
				st.UpdatedAt, _ = time.Parse(time.RFC3339, ts)
			}
			return st, nil
		}
	}
	if c.envAPIKey != "" {
		return ConfigStatus{Configured: true, Source: "env"}, nil
	}
	return ConfigStatus{Configured: false}, nil
}

// SaveAPIKey verifies and encrypts a NodeImage API key into the vault.
func (c *Client) SaveAPIKey(ctx context.Context, apiKey string) (ConfigStatus, error) {
	apiKey = strings.TrimSpace(apiKey)
	if len(apiKey) < 8 {
		return ConfigStatus{}, errors.New("NodeImage API Key 格式不正确")
	}
	if c.vault == nil {
		return ConfigStatus{}, errors.New("未初始化密钥存储")
	}
	now := time.Now().UTC()
	meta := map[string]any{"updatedAt": now.Format(time.RFC3339)}
	if err := c.vault.SaveJSON(ctx, vault.KeyNodeImageToken, storedKey{APIKey: apiKey}, meta); err != nil {
		return ConfigStatus{}, err
	}
	return ConfigStatus{Configured: true, Source: "vault", UpdatedAt: now}, nil
}

// DeleteAPIKey removes the stored API key from the vault.
func (c *Client) DeleteAPIKey(ctx context.Context) error {
	if c.vault == nil {
		return nil
	}
	return c.vault.Delete(ctx, vault.KeyNodeImageToken)
}

// Upload validates and relays an image file to POST /api/upload on NodeImage.
func (c *Client) Upload(ctx context.Context, filename string, data []byte) (UploadResult, error) {
	apiKey, err := c.resolveAPIKey(ctx)
	if err != nil {
		return UploadResult{}, err
	}
	safeName, _, err := ValidateImage(filename, data)
	if err != nil {
		return UploadResult{}, err
	}

	buf, contentType, err := buildUploadMultipart(safeName, data)
	if err != nil {
		return UploadResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiBase+"/api/upload", buf)
	if err != nil {
		return UploadResult{}, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-API-Key", apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return UploadResult{}, fmt.Errorf("连接 NodeImage 失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return UploadResult{}, err
	}
	return parseUploadResponse(resp.StatusCode, safeName, raw)
}

func buildUploadMultipart(safeName string, data []byte) (*bytes.Buffer, string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("image", safeName)
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(data); err != nil {
		return nil, "", err
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return &buf, writer.FormDataContentType(), nil
}

func parseUploadResponse(statusCode int, safeName string, raw []byte) (UploadResult, error) {
	var payload struct {
		Success  bool   `json:"success"`
		Message  string `json:"message"`
		ImageID  string `json:"image_id"`
		Filename string `json:"filename"`
		Size     int64  `json:"size"`
		Links    struct {
			Direct   string `json:"direct"`
			Markdown string `json:"markdown"`
		} `json:"links"`
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return UploadResult{}, fmt.Errorf("NodeImage 返回非预期响应 (HTTP %d)", statusCode)
	}
	direct := payload.Links.Direct
	if direct == "" {
		direct = payload.Data.URL
	}
	if statusCode >= 400 || (!payload.Success && direct == "") {
		msg := payload.Message
		if msg == "" {
			msg = fmt.Sprintf("NodeImage 上传失败 (HTTP %d)", statusCode)
		}
		return UploadResult{}, errors.New(msg)
	}
	md := payload.Links.Markdown
	if md == "" {
		md = fmt.Sprintf("![%s](%s)", safeName, direct)
	}
	return UploadResult{
		ImageID:   payload.ImageID,
		Filename:  payload.Filename,
		Size:      payload.Size,
		DirectURL: direct,
		Markdown:  md,
	}, nil
}

func (c *Client) resolveAPIKey(ctx context.Context) (string, error) {
	if c.vault != nil {
		var saved storedKey
		ok, _, err := c.vault.LoadJSON(ctx, vault.KeyNodeImageToken, &saved)
		if err != nil {
			return "", err
		}
		if ok && saved.APIKey != "" {
			return saved.APIKey, nil
		}
	}
	if c.envAPIKey != "" {
		return c.envAPIKey, nil
	}
	return "", ErrNotConfigured
}

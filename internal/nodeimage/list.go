package nodeimage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type rawImageEntry struct {
	ID         string `json:"id"`
	ImageID    string `json:"image_id"`
	Filename   string `json:"filename"`
	URL        string `json:"url"`
	DirectURL  string `json:"direct_url"`
	CDNURL     string `json:"cdn_url"`
	Size       int64  `json:"size"`
	CreatedAt  string `json:"created_at"`
	UploadedAt string `json:"uploaded_at"`
	Links      struct {
		Direct   string `json:"direct"`
		Markdown string `json:"markdown"`
	} `json:"links"`
}

// ListImages retrieves uploaded images from GET /api/v1/images and normalizes nested fields.
func (c *Client) ListImages(ctx context.Context) ([]ImageItem, error) {
	apiKey, err := c.resolveAPIKey(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiBase+"/api/v1/images", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", apiKey)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("获取 NodeImage 图片列表失败 (HTTP %d)", resp.StatusCode)
	}
	var res struct {
		Images []rawImageEntry `json:"images"`
		Data   []rawImageEntry `json:"data"`
	}
	entries := []rawImageEntry{}
	if err := json.Unmarshal(raw, &res); err == nil {
		if len(res.Images) > 0 {
			entries = res.Images
		} else {
			entries = res.Data
		}
	}
	if len(entries) == 0 {
		_ = json.Unmarshal(raw, &entries)
	}
	return normalizeImageItems(entries), nil
}

// DeleteImage removes an uploaded image via DELETE /api/v1/delete/{id}.
func (c *Client) DeleteImage(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("图片 ID 不能为空")
	}
	apiKey, err := c.resolveAPIKey(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.apiBase+"/api/v1/delete/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-API-Key", apiKey)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("删除图片失败 (HTTP %d)", resp.StatusCode)
	}
	return nil
}

func normalizeImageItems(entries []rawImageEntry) []ImageItem {
	out := make([]ImageItem, 0, len(entries))
	for _, e := range entries {
		id := firstNonEmpty(e.ImageID, e.ID)
		filename := strings.TrimSpace(e.Filename)
		if id == "" && filename != "" {
			if dot := strings.LastIndexByte(filename, '.'); dot > 0 {
				id = filename[:dot]
			} else {
				id = filename
			}
		}

		imgURL := firstNonEmpty(e.Links.Direct, e.DirectURL, e.CDNURL, e.URL)
		if imgURL == "" && filename != "" {
			imgURL = "https://cdn.nodeimage.com/i/" + strings.TrimLeft(filename, "/")
		}
		if imgURL == "" {
			continue
		}
		if strings.HasPrefix(imgURL, "/") {
			imgURL = "https://cdn.nodeimage.com" + imgURL
		}

		md := strings.TrimSpace(e.Links.Markdown)
		if md == "" {
			alt := filename
			if alt == "" {
				alt = "image"
			}
			md = fmt.Sprintf("![%s](%s)", alt, imgURL)
		}
		out = append(out, ImageItem{
			ID:        id,
			Filename:  filename,
			URL:       imgURL,
			Markdown:  md,
			Size:      e.Size,
			CreatedAt: firstNonEmpty(e.CreatedAt, e.UploadedAt),
		})
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

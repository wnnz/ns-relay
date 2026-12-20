package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
)

func (s *Service) fetchLatestRelease(ctx context.Context) (*ReleaseInfo, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", s.apiBase, s.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "NSRelay-Updater/"+s.currentInfo().Version)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 GitHub Releases 失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GitHub Releases 返回 HTTP %d", resp.StatusCode)
	}

	var payload struct {
		TagName     string `json:"tag_name"`
		Name        string `json:"name"`
		Body        string `json:"body"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	if strings.TrimSpace(payload.TagName) == "" {
		return nil, nil
	}

	wantAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)
	tag := strings.TrimSpace(payload.TagName)
	rel := &ReleaseInfo{
		Tag:         tag,
		Name:        strings.TrimSpace(payload.Name),
		Body:        strings.TrimSpace(payload.Body),
		HTMLURL:     strings.TrimSpace(payload.HTMLURL),
		PublishedAt: strings.TrimSpace(payload.PublishedAt),
		ImageRef:    fmt.Sprintf("ghcr.io/%s:%s", strings.ToLower(s.repo), tag),
	}
	if rel.Name == "" {
		rel.Name = "NSRelay " + rel.Tag
	}
	for _, a := range payload.Assets {
		switch a.Name {
		case wantAsset:
			rel.AssetName = a.Name
			rel.AssetURL = a.BrowserDownloadURL
		case "checksums.txt":
			rel.ChecksumURL = a.BrowserDownloadURL
		}
	}
	return rel, nil
}

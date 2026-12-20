package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxBinaryBytes = 128 << 20

// ApplyNow executes an update using the detected deployment mode.
func (s *Service) ApplyNow(ctx context.Context) (ApplyResult, error) {
	s.mu.Lock()
	if s.applying {
		s.mu.Unlock()
		return ApplyResult{}, errors.New("已有更新任务正在执行，请稍候")
	}
	s.applying = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.applying = false
		s.mu.Unlock()
	}()

	st, err := s.CheckNow(ctx, true)
	if err != nil {
		return ApplyResult{}, err
	}
	if st.Latest == nil {
		return ApplyResult{}, errors.New("尚未在 GitHub 发现任何已发布版本")
	}
	if !st.UpdateAvailable {
		return ApplyResult{
			Applied: false,
			Mode:    st.Mode,
			Version: st.Current.Version,
			Message: "当前已是最新版本，无需更新",
		}, nil
	}

	switch st.Mode {
	case ModeWebhook:
		return s.applyViaWebhook(ctx, *st.Latest)
	case ModeBinary:
		return s.applyBinary(ctx, *st.Latest)
	default:
		return ApplyResult{}, fmt.Errorf("当前运行在只读容器环境，请使用 podman auto-update 或拉取 %s 重启容器", st.Latest.ImageRef)
	}
}

func (s *Service) detectMode() string {
	if s.modeOverride != "" {
		return s.modeOverride
	}
	if s.webhookURL != "" {
		return ModeWebhook
	}
	if isContainerEnv() {
		return ModeContainer
	}
	if target, err := s.resolveExecutable(); err == nil && isDirWritable(filepath.Dir(target)) {
		return ModeBinary
	}
	return ModeContainer
}

func (s *Service) applyViaWebhook(ctx context.Context, rel ReleaseInfo) (ApplyResult, error) {
	payload, _ := json.Marshal(map[string]any{
		"event":         "nsrelay.update",
		"targetVersion": rel.Tag,
		"imageRef":      rel.ImageRef,
		"releaseUrl":    rel.HTMLURL,
		"timestamp":     time.Now().UTC().Format(time.RFC3339),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return ApplyResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.webhookSecret != "" {
		req.Header.Set("X-NSRelay-Update-Secret", s.webhookSecret)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("调用更新 Webhook 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return ApplyResult{}, fmt.Errorf("更新 Webhook 返回 HTTP %d", resp.StatusCode)
	}
	return ApplyResult{
		Applied:    true,
		Mode:       ModeWebhook,
		Version:    rel.Tag,
		Restarting: true,
		Message:    fmt.Sprintf("已触发远程更新至 %s，请稍候刷新页面", rel.Tag),
	}, nil
}

func (s *Service) applyBinary(ctx context.Context, rel ReleaseInfo) (ApplyResult, error) {
	if rel.AssetURL == "" || rel.AssetName == "" {
		return ApplyResult{}, fmt.Errorf("发布版本 %s 缺少当前平台 (%s/%s) 二进制包", rel.Tag, runtime.GOOS, runtime.GOARCH)
	}
	if rel.ChecksumURL == "" {
		return ApplyResult{}, fmt.Errorf("发布版本 %s 缺少 checksums.txt 校验文件，已中止更新", rel.Tag)
	}
	if err := s.validateDownloadURL(rel.AssetURL); err != nil {
		return ApplyResult{}, err
	}
	if err := s.validateDownloadURL(rel.ChecksumURL); err != nil {
		return ApplyResult{}, err
	}

	expectedHash, err := s.fetchExpectedHash(ctx, rel.ChecksumURL, rel.AssetName)
	if err != nil {
		return ApplyResult{}, err
	}

	target, err := s.resolveExecutable()
	if err != nil {
		return ApplyResult{}, err
	}
	tmpPath, actualHash, err := s.downloadToTemp(ctx, rel.AssetURL, filepath.Dir(target))
	if err != nil {
		return ApplyResult{}, err
	}
	if actualHash != expectedHash {
		_ = os.Remove(tmpPath)
		return ApplyResult{}, fmt.Errorf("SHA-256 校验失败，已拒绝替换（期望 %s，实际 %s）", expectedHash[:12], actualHash[:12])
	}
	if err := replaceExecutable(target, tmpPath); err != nil {
		_ = os.Remove(tmpPath)
		return ApplyResult{}, fmt.Errorf("替换可执行文件失败: %w", err)
	}

	if s.onRestart != nil {
		go func() {
			time.Sleep(1200 * time.Millisecond)
			s.onRestart()
		}()
	}
	return ApplyResult{
		Applied:    true,
		Mode:       ModeBinary,
		Version:    rel.Tag,
		Restarting: s.onRestart != nil,
		Message:    fmt.Sprintf("已完成 SHA-256 校验并更新至 %s，服务即将重启", rel.Tag),
	}, nil
}

func (s *Service) fetchExpectedHash(ctx context.Context, checksumURL, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载校验文件失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("下载校验文件返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return "", err
	}
	hash, ok := ParseChecksum(string(body), assetName)
	if !ok {
		return "", fmt.Errorf("checksums.txt 中未找到 %s 的校验值", assetName)
	}
	return hash, nil
}

func (s *Service) downloadToTemp(ctx context.Context, assetURL, dir string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return "", "", err
	}
	resp, err := s.dlClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("下载新版本失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", "", fmt.Errorf("下载新版本返回 HTTP %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp(dir, ".nsrelay-update-*")
	if err != nil {
		return "", "", err
	}
	tmpPath := tmp.Name()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, maxBinaryBytes)); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return "", "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", "", err
	}
	_ = os.Chmod(tmpPath, 0o755)
	return tmpPath, hex.EncodeToString(h.Sum(nil)), nil
}

func (s *Service) validateDownloadURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("无效的下载地址")
	}
	apiURL, _ := url.Parse(s.apiBase)
	if apiURL != nil && u.Host == apiURL.Host {
		return nil
	}
	if u.Scheme != "https" {
		return errors.New("仅允许通过 HTTPS 下载更新包")
	}
	host := strings.ToLower(u.Hostname())
	if host == "github.com" || strings.HasSuffix(host, ".githubusercontent.com") {
		return nil
	}
	return fmt.Errorf("拒绝从非官方域名下载更新: %s", host)
}

func (s *Service) resolveExecutable() (string, error) {
	if s.targetPath != "" {
		return s.targetPath, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

func replaceExecutable(target, tmpPath string) error {
	backup := target + ".bak"
	_ = os.Remove(backup)
	if err := os.Rename(target, backup); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		_ = os.Rename(backup, target)
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Remove(backup)
	}
	return nil
}

func isContainerEnv() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return true
	}
	return false
}

func isDirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".nsrelay-probe-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

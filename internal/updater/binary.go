package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const maxBinaryBytes = 128 << 20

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
	written, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, maxBinaryBytes+1))
	if err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return "", "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", "", err
	}
	if written > maxBinaryBytes {
		_ = os.Remove(tmpPath)
		return "", "", errors.New("更新包体积超出安全上限 (128MB)")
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

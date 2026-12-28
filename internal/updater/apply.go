package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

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

	// Detach from HTTP router's 35s middleware timeout so large binary downloads can finish safely.
	applyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 6*time.Minute)
	defer cancel()

	st, err := s.refreshLatest(applyCtx, true, false)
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
		return s.applyViaWebhook(applyCtx, *st.Latest)
	case ModeBinary:
		return s.applyBinary(applyCtx, *st.Latest)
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
	payload, err := json.Marshal(map[string]any{
		"event":         "nsrelay.update",
		"targetVersion": rel.Tag,
		"imageRef":      rel.ImageRef,
		"releaseUrl":    rel.HTMLURL,
		"timestamp":     time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return ApplyResult{}, fmt.Errorf("编码更新 Webhook 载荷失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return ApplyResult{}, errors.New("更新 Webhook 地址格式无效")
	}
	req.Header.Set("Content-Type", "application/json")
	if s.webhookSecret != "" {
		req.Header.Set("X-NSRelay-Update-Secret", s.webhookSecret)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return ApplyResult{}, errors.New("调用更新 Webhook 失败")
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

	s.mu.Lock()
	s.relaunchTarget = target
	if s.onRestart != nil {
		if s.restartTimer != nil {
			s.restartTimer.Stop()
		}
		s.restartTimer = time.AfterFunc(1200*time.Millisecond, s.onRestart)
	}
	s.mu.Unlock()
	return ApplyResult{
		Applied:    true,
		Mode:       ModeBinary,
		Version:    rel.Tag,
		Restarting: s.onRestart != nil,
		Message:    fmt.Sprintf("已完成 SHA-256 校验并更新至 %s，服务即将重启", rel.Tag),
	}, nil
}

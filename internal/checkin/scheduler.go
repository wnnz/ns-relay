package checkin

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
)

const (
	maxDailyRetries = 3
	retryCooldown   = 15 * time.Minute
)

// Runner performs the upstream daily attendance call.
type Runner interface {
	CheckIn(ctx context.Context, random bool) (nodeseek.CheckinResult, error)
}

// Notifier dispatches optional push notifications after scheduled check-ins.
type Notifier interface {
	Send(ctx context.Context, event, title, body, linkURL string) error
	PublicBaseURL(ctx context.Context) string
}

// StateResponse is returned to the UI summarizing auto check-in settings, next run, and logs.
type StateResponse struct {
	Config    storage.AutoCheckinConfig `json:"config"`
	NextRunAt string                    `json:"nextRunAt,omitempty"`
	Timezone  string                    `json:"timezone"`
	Logs      []storage.AutoCheckinLog  `json:"logs"`
}

// UpdateInput holds editable schedule settings submitted by the user.
type UpdateInput struct {
	Enabled bool `json:"enabled"`
	Random  bool `json:"random"`
	Hour    int  `json:"hour"`
	Minute  int  `json:"minute"`
}

// Service manages manual and scheduled daily NodeSeek check-ins.
type Service struct {
	repo     storage.CheckinRepo
	runner   Runner
	notifier Notifier
	loc      *time.Location
	nowFn    func() time.Time

	mu          sync.Mutex
	execMu      sync.Mutex
	retryDate   string
	retryCount  int
	lastTryTime time.Time
}

// SetNotifier attaches a push notifier for automatic check-in results.
func (s *Service) SetNotifier(n Notifier) {
	s.notifier = n
}

// NewService constructs a daily check-in Service pinned to Asia/Shanghai (UTC+8).
func NewService(repo storage.CheckinRepo, runner Runner) *Service {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return &Service{
		repo:   repo,
		runner: runner,
		loc:    loc,
		nowFn:  time.Now,
	}
}

// Start runs the background daily check-in loop until ctx is cancelled.
func (s *Service) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	s.tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

// State loads current configuration, computed next run time, and recent logs.
func (s *Service) State(ctx context.Context) (StateResponse, error) {
	cfg, err := s.repo.GetAutoCheckinConfig(ctx)
	if err != nil {
		return StateResponse{}, err
	}
	logs, err := s.repo.ListAutoCheckinLogs(ctx, 15)
	if err != nil {
		return StateResponse{}, err
	}
	if logs == nil {
		logs = []storage.AutoCheckinLog{}
	}
	return StateResponse{
		Config:    cfg,
		NextRunAt: s.computeNextRun(cfg, s.nowFn().In(s.loc)),
		Timezone:  "Asia/Shanghai (UTC+8)",
		Logs:      logs,
	}, nil
}

// UpdateConfig validates and saves schedule preferences without wiping history state.
func (s *Service) UpdateConfig(ctx context.Context, in UpdateInput) (StateResponse, error) {
	if in.Hour < 0 || in.Hour > 23 || in.Minute < 0 || in.Minute > 59 {
		return StateResponse{}, errors.New("签到时间无效（小时 0-23，分钟 0-59）")
	}
	cfg, err := s.repo.GetAutoCheckinConfig(ctx)
	if err != nil {
		return StateResponse{}, err
	}
	cfg.Enabled = in.Enabled
	cfg.Random = in.Random
	cfg.Hour = in.Hour
	cfg.Minute = in.Minute
	if err := s.repo.SaveAutoCheckinConfig(ctx, cfg); err != nil {
		return StateResponse{}, err
	}
	s.mu.Lock()
	s.retryCount = 0
	s.mu.Unlock()
	return s.State(ctx)
}

// ManualCheckIn runs an immediate check-in and records the result in history.
func (s *Service) ManualCheckIn(ctx context.Context, random bool) (nodeseek.CheckinResult, error) {
	return s.execute(ctx, "manual", random)
}

func (s *Service) tick(ctx context.Context) {
	cfg, err := s.repo.GetAutoCheckinConfig(ctx)
	if err != nil || !cfg.Enabled {
		return
	}
	now := s.nowFn().In(s.loc)
	if !shouldRunNow(cfg, now) {
		return
	}

	today := now.Format("2006-01-02")
	s.mu.Lock()
	if s.retryDate != today {
		s.retryDate = today
		s.retryCount = 0
	}
	if s.retryCount >= maxDailyRetries || (s.retryCount > 0 && now.Sub(s.lastTryTime) < retryCooldown) {
		s.mu.Unlock()
		return
	}
	s.retryCount++
	s.lastTryTime = now
	s.mu.Unlock()

	res, err := s.execute(ctx, "auto", cfg.Random)
	if err != nil {
		log.Printf("auto-checkin failed (%s): %v", today, err)
		s.sendNotice(ctx, "NSRelay 每日自动签到失败", err.Error())
		return
	}
	already := strings.Contains(res.Message, "已") || strings.Contains(strings.ToLower(res.Message), "already")
	if !res.Success && !already {
		log.Printf("auto-checkin rejected (%s): msg=%s", today, res.Message)
		s.sendNotice(ctx, "NSRelay 每日自动签到未成功", res.Message)
		return
	}
	log.Printf("auto-checkin completed (%s): success=%v msg=%s gain=%d", today, res.Success, res.Message, res.Gain)
	title := "NSRelay 每日自动签到完成"
	if res.Gain > 0 {
		title = "NSRelay 每日自动签到 +" + strconv.Itoa(res.Gain) + " 鸡腿"
	} else if already {
		title = "NSRelay 今日已签到"
	}
	s.sendNotice(ctx, title, res.Message)
}

func (s *Service) sendNotice(ctx context.Context, title, body string) {
	if s.notifier == nil {
		return
	}
	link := s.notifier.PublicBaseURL(ctx) + "/settings"
	if err := s.notifier.Send(ctx, "checkin", title, body, link); err != nil {
		log.Printf("auto-checkin notify error: %v", err)
	}
}

func (s *Service) execute(ctx context.Context, trigger string, random bool) (nodeseek.CheckinResult, error) {
	s.execMu.Lock()
	defer s.execMu.Unlock()

	now := s.nowFn().In(s.loc)
	today := now.Format("2006-01-02")

	res, err := s.runner.CheckIn(ctx, random)
	cfg, cfgErr := s.repo.GetAutoCheckinConfig(ctx)
	if cfgErr != nil {
		return res, err
	}

	nowUTC := now.UTC()
	cfg.LastRunAt = &nowUTC
	if err != nil {
		msg := err.Error()
		if ue, ok := nodeseek.AsUpstreamError(err); ok {
			msg = ue.Message
			if ue.Code == nodeseek.CodeNotBound || ue.Code == nodeseek.CodeSessionExpired {
				cfg.LastRunDate = today
			}
		}
		cfg.LastStatus = "error"
		cfg.LastMessage = msg
		cfg.LastGain = 0
		s.persistCheckinOutcome(ctx, cfg, storage.AutoCheckinLog{
			RunDate:     today,
			TriggerType: trigger,
			Random:      random,
			Success:     false,
			Message:     msg,
		})
		return nodeseek.CheckinResult{}, err
	}

	status := "success"
	if !res.Success {
		if strings.Contains(res.Message, "已") || strings.Contains(strings.ToLower(res.Message), "already") {
			status = "already"
		} else {
			status = "error"
		}
	}
	if status == "success" || status == "already" {
		cfg.LastRunDate = today
	}
	cfg.LastStatus = status
	cfg.LastMessage = res.Message
	cfg.LastGain = res.Gain
	s.persistCheckinOutcome(ctx, cfg, storage.AutoCheckinLog{
		RunDate:     today,
		TriggerType: trigger,
		Random:      random,
		Success:     res.Success || status == "already",
		Gain:        res.Gain,
		Message:     res.Message,
	})
	return res, nil
}

func (s *Service) persistCheckinOutcome(ctx context.Context, cfg storage.AutoCheckinConfig, entry storage.AutoCheckinLog) {
	if err := s.repo.SaveAutoCheckinConfig(ctx, cfg); err != nil {
		log.Printf("save auto-checkin config error: %v", err)
	}
	if err := s.repo.AddAutoCheckinLog(ctx, entry); err != nil {
		log.Printf("save auto-checkin log error: %v", err)
	}
}

func shouldRunNow(cfg storage.AutoCheckinConfig, now time.Time) bool {
	if !cfg.Enabled {
		return false
	}
	if cfg.LastRunDate == now.Format("2006-01-02") {
		return false
	}
	if now.Hour() > cfg.Hour {
		return true
	}
	return now.Hour() == cfg.Hour && now.Minute() >= cfg.Minute
}

func (s *Service) computeNextRun(cfg storage.AutoCheckinConfig, now time.Time) string {
	if !cfg.Enabled {
		return ""
	}
	target := time.Date(now.Year(), now.Month(), now.Day(), cfg.Hour, cfg.Minute, 0, 0, s.loc)
	today := now.Format("2006-01-02")
	if cfg.LastRunDate == today || !target.After(now) {
		target = target.AddDate(0, 0, 1)
	}
	return target.Format("2006-01-02 15:04")
}

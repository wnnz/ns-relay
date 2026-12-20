package monitor

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/notify"
	"github.com/wnnz/ns-relay/internal/storage"
)

// ScanSummary reports the result of one keyword watch scan pass.
type ScanSummary struct {
	ScannedPosts int `json:"scannedPosts"`
	NewHits      int `json:"newHits"`
	Notified     int `json:"notified"`
}

// Service runs background keyword watch polling and daily Cookie health verification.
type Service struct {
	repo   storage.ExtrasRepo
	ns     *nodeseek.Client
	notify *notify.Service
	loc    *time.Location

	mu              sync.Mutex
	lastHealthDate  string
	lastExpiryAlert string
}

// NewService constructs a monitor Service.
func NewService(repo storage.ExtrasRepo, ns *nodeseek.Client, notifier *notify.Service) *Service {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return &Service{
		repo:   repo,
		ns:     ns,
		notify: notifier,
		loc:    loc,
	}
}

// Start runs the periodic pure-RSS keyword watcher (every 60s) and daily Cookie health probe.
func (s *Service) Start(ctx context.Context) {
	watchTicker := time.NewTicker(60 * time.Second)
	healthTicker := time.NewTicker(30 * time.Minute)
	defer watchTicker.Stop()
	defer healthTicker.Stop()

	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
			s.maybeCheckCookieHealth(ctx)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-watchTicker.C:
			if _, err := s.ScanOnce(ctx); err != nil {
				log.Printf("watch scan error: %v", err)
			}
		case <-healthTicker.C:
			s.maybeCheckCookieHealth(ctx)
		}
	}
}

// ScanOnce checks enabled watch rules against the official RSS feed and pushes new matches.
func (s *Service) ScanOnce(ctx context.Context) (ScanSummary, error) {
	rules, err := s.repo.ListWatchRules(ctx)
	if err != nil {
		return ScanSummary{}, err
	}
	active := make([]storage.WatchRule, 0, len(rules))
	for _, r := range rules {
		if r.Enabled {
			active = append(active, r)
		}
	}
	if len(active) == 0 {
		return ScanSummary{}, nil
	}

	posts, err := s.collectCandidatePosts(ctx)
	if err != nil {
		return ScanSummary{}, err
	}
	summary := ScanSummary{ScannedPosts: len(posts)}
	baseURL := s.notify.PublicBaseURL(ctx)

	for _, rule := range active {
		for _, post := range posts {
			if !MatchesRule(rule, post) {
				continue
			}
			isNew, err := s.repo.RecordWatchHit(ctx, storage.WatchHit{
				RuleID:   rule.ID,
				PostID:   post.ID,
				Title:    post.Title,
				Category: post.Category,
				Author:   post.Author,
				Notified: true,
			})
			if err != nil || !isNew {
				continue
			}
			summary.NewHits++
			title := fmt.Sprintf("[蹲鸡命中 · %s] %s", rule.Name, post.CategoryName)
			body := fmt.Sprintf("%s\n作者：%s", post.Title, post.Author)
			link := fmt.Sprintf("%s/post/%d", baseURL, post.ID)
			if err := s.notify.Send(ctx, notify.EventKeywordHit, title, body, link); err == nil {
				summary.Notified++
			}
		}
	}
	return summary, nil
}

// CheckCookieNow runs an immediate NodeSeek session health check and alerts on expiry.
func (s *Service) CheckCookieNow(ctx context.Context) (nodeseek.AccountInfo, error) {
	info, expired, err := s.ns.CheckSessionHealth(ctx)
	if err != nil {
		return info, err
	}
	if expired {
		s.sendExpiryAlertOncePerDay(ctx, info.StatusNote)
	}
	return info, nil
}

func (s *Service) maybeCheckCookieHealth(ctx context.Context) {
	today := time.Now().In(s.loc).Format("2006-01-02")
	s.mu.Lock()
	if s.lastHealthDate == today {
		s.mu.Unlock()
		return
	}
	s.lastHealthDate = today
	s.mu.Unlock()

	info, expired, err := s.ns.CheckSessionHealth(ctx)
	if err != nil {
		return
	}
	if expired {
		s.sendExpiryAlertOncePerDay(ctx, info.StatusNote)
	}
}

func (s *Service) sendExpiryAlertOncePerDay(ctx context.Context, note string) {
	today := time.Now().In(s.loc).Format("2006-01-02")
	s.mu.Lock()
	if s.lastExpiryAlert == today {
		s.mu.Unlock()
		return
	}
	s.lastExpiryAlert = today
	s.mu.Unlock()

	if note == "" {
		note = "检测到 NodeSeek 会话凭证已失效，请前往设置页更新 Cookie / cURL"
	}
	link := s.notify.PublicBaseURL(ctx) + "/settings"
	_ = s.notify.Send(ctx, notify.EventCookieExpiry, "NSRelay 会话过期提醒", note, link)
}

func (s *Service) collectCandidatePosts(ctx context.Context) ([]nodeseek.PostSummary, error) {
	rssItems, _, err := s.ns.FetchRSS(ctx)
	if err != nil {
		return nil, err
	}
	return rssItems, nil
}

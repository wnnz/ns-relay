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
	"github.com/wnnz/ns-relay/internal/vault"
)

// Options configures optional watcher behaviors persisted in the encrypted vault.
type Options struct {
	ScanWebFeed bool `json:"scanWebFeed"`
}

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
	vault  *vault.Service
	loc    *time.Location

	mu              sync.Mutex
	scanMu          sync.Mutex
	lastHealthDate  string
	lastExpiryAlert string
	lastWebScan     time.Time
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

// SetVault attaches an encrypted vault store for persisting optional watcher preferences.
func (s *Service) SetVault(v *vault.Service) {
	s.vault = v
}

// GetOptions returns the active watcher options.
func (s *Service) GetOptions(ctx context.Context) Options {
	var opts Options
	if s.vault != nil {
		if _, _, err := s.vault.LoadJSON(ctx, vault.KeyWatchConfig, &opts); err != nil {
			log.Printf("load watch options error: %v", err)
		}
	}
	return opts
}

// SaveOptions persists watcher options into the vault.
func (s *Service) SaveOptions(ctx context.Context, opts Options) (Options, error) {
	if s.vault != nil {
		err := s.vault.SaveJSON(ctx, vault.KeyWatchConfig, opts, map[string]any{
			"updatedAt": time.Now().UTC().Format(time.RFC3339),
		})
		if err != nil {
			return Options{}, err
		}
	}
	return opts, nil
}

// Start runs the periodic pure-RSS keyword watcher (every 60s) and daily Cookie health probe.
func (s *Service) Start(ctx context.Context) {
	initial := time.NewTimer(3 * time.Second)
	defer initial.Stop()
	select {
	case <-ctx.Done():
		return
	case <-initial.C:
		s.maybeCheckCookieHealth(ctx)
		if _, err := s.ScanOnce(ctx); err != nil {
			log.Printf("initial watch scan error: %v", err)
		}
	}

	watchTicker := time.NewTicker(60 * time.Second)
	healthTicker := time.NewTicker(30 * time.Minute)
	defer watchTicker.Stop()
	defer healthTicker.Stop()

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
	s.scanMu.Lock()
	defer s.scanMu.Unlock()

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

	posts, err := s.collectCandidatePosts(ctx, active)
	if err != nil {
		return ScanSummary{}, err
	}
	summary := ScanSummary{ScannedPosts: len(posts)}
	baseURL := ""
	if s.notify != nil {
		baseURL = s.notify.PublicBaseURL(ctx)
	}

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
				Notified: false,
			})
			if err != nil || !isNew {
				continue
			}
			summary.NewHits++
			if s.notify == nil {
				continue
			}
			title := fmt.Sprintf("[蹲鸡命中 · %s] %s", rule.Name, post.CategoryName)
			body := fmt.Sprintf("%s\n作者：%s", post.Title, post.Author)
			link := fmt.Sprintf("%s/post/%d", baseURL, post.ID)
			if err := s.notify.Send(ctx, notify.EventKeywordHit, title, body, link); err != nil {
				log.Printf("watch notify error (rule=%d post=%d): %v", rule.ID, post.ID, err)
			} else {
				summary.Notified++
				if markErr := s.repo.MarkWatchHitNotified(ctx, rule.ID, post.ID); markErr != nil {
					log.Printf("mark watch hit notified error (rule=%d post=%d): %v", rule.ID, post.ID, markErr)
				}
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
	s.mu.Unlock()

	info, expired, err := s.ns.CheckSessionHealth(ctx)
	if err != nil || !info.Bound {
		return
	}
	s.mu.Lock()
	s.lastHealthDate = today
	s.mu.Unlock()

	if expired {
		s.sendExpiryAlertOncePerDay(ctx, info.StatusNote)
	}
}

func (s *Service) sendExpiryAlertOncePerDay(ctx context.Context, note string) {
	if s.notify == nil {
		return
	}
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
	if err := s.notify.Send(ctx, notify.EventCookieExpiry, "NSRelay 会话过期提醒", note, link); err != nil {
		log.Printf("cookie expiry alert send error: %v", err)
	}
}

func (s *Service) collectCandidatePosts(ctx context.Context, active []storage.WatchRule) ([]nodeseek.PostSummary, error) {
	rssItems, _, rssErr := s.ns.FetchRSS(ctx)
	opts := s.GetOptions(ctx)
	extraCats := make([]string, 0, 2)
	seenCat := make(map[string]bool)
	for _, r := range active {
		cat := nodeseek.NormalizeCategory(r.Category)
		if nodeseek.IsWebOnlyCategory(cat) && !seenCat[cat] {
			seenCat[cat] = true
			extraCats = append(extraCats, cat)
		}
	}
	if !opts.ScanWebFeed && len(extraCats) == 0 {
		if rssErr != nil {
			return nil, rssErr
		}
		return rssItems, nil
	}

	s.mu.Lock()
	allowWeb := s.lastWebScan.IsZero() || time.Since(s.lastWebScan) >= 110*time.Second
	if allowWeb {
		s.lastWebScan = time.Now()
	}
	s.mu.Unlock()

	merged := make([]nodeseek.PostSummary, 0, len(rssItems)+32)
	seen := make(map[int64]bool, len(rssItems)+32)
	for _, it := range rssItems {
		if !seen[it.ID] {
			seen[it.ID] = true
			merged = append(merged, it)
		}
	}
	if allowWeb {
		if acc, err := s.ns.AccountStatus(ctx); err == nil && acc.Bound {
			targets := extraCats
			if opts.ScanWebFeed {
				targets = append([]string{"all"}, targets...)
			}
			for _, cat := range targets {
				if webFeed, err := s.ns.FetchFeed(ctx, cat, 1, "web"); err == nil {
					for _, it := range webFeed.Items {
						if !seen[it.ID] {
							seen[it.ID] = true
							merged = append(merged, it)
						}
					}
				}
			}
		}
	}
	if len(merged) == 0 && rssErr != nil {
		return nil, rssErr
	}
	return merged, nil
}

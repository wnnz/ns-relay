package checkin

import (
	"context"
	"testing"
	"time"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
	"github.com/wnnz/ns-relay/internal/storage/memory"
)

type stubRunner struct {
	calls int
	res   nodeseek.CheckinResult
	err   error
}

func (r *stubRunner) CheckIn(context.Context, bool) (nodeseek.CheckinResult, error) {
	r.calls++
	return r.res, r.err
}

func TestShouldRunNowAndOncePerDay(t *testing.T) {
	store := memory.New()
	runner := &stubRunner{
		res: nodeseek.CheckinResult{Success: true, Message: "签到成功，获得 8 个鸡腿", Gain: 8},
	}
	svc := NewService(store, runner)
	loc := svc.loc

	if _, err := svc.UpdateConfig(context.Background(), UpdateInput{
		Enabled: true,
		Random:  true,
		Hour:    8,
		Minute:  30,
	}); err != nil {
		t.Fatalf("UpdateConfig: %v", err)
	}

	// Before scheduled time -> should not run.
	svc.nowFn = func() time.Time { return time.Date(2026, 12, 20, 8, 29, 0, 0, loc) }
	svc.tick(context.Background())
	if runner.calls != 0 {
		t.Fatalf("expected 0 calls before schedule, got %d", runner.calls)
	}

	// At scheduled time -> runs once.
	svc.nowFn = func() time.Time { return time.Date(2026, 12, 20, 8, 30, 0, 0, loc) }
	svc.tick(context.Background())
	if runner.calls != 1 {
		t.Fatalf("expected 1 call at schedule, got %d", runner.calls)
	}

	// Later same day -> must not run again.
	svc.nowFn = func() time.Time { return time.Date(2026, 12, 20, 12, 0, 0, 0, loc) }
	svc.tick(context.Background())
	if runner.calls != 1 {
		t.Fatalf("expected no duplicate call on same day, got %d", runner.calls)
	}

	state, err := svc.State(context.Background())
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state.Config.LastRunDate != "2026-12-20" || state.Config.LastGain != 8 || len(state.Logs) != 1 {
		t.Fatalf("unexpected state: %+v", state)
	}
	if state.NextRunAt != "2026-12-21 08:30" {
		t.Fatalf("NextRunAt = %q, want 2026-12-21 08:30", state.NextRunAt)
	}

	// Verify shouldRunNow helper directly.
	if shouldRunNow(storage.AutoCheckinConfig{Enabled: false, Hour: 8, Minute: 0}, time.Date(2026, 12, 21, 9, 0, 0, 0, loc)) {
		t.Fatal("disabled config should never run")
	}
}

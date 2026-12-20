package monitor

import (
	"testing"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
)

func TestMatchesRule(t *testing.T) {
	rule := storage.WatchRule{
		Enabled:         true,
		Category:        "trade",
		Keywords:        "DMIT+Pro, 瓦工+GIA",
		ExcludeKeywords: "收, 溢价太高",
	}

	p1 := nodeseek.PostSummary{ID: 1, Title: "【出】剩余出个 DMIT LAX.Pro.TINY", Category: "trade", Author: "alice"}
	if !MatchesRule(rule, p1) {
		t.Fatal("expected trade DMIT Pro sell post to match")
	}

	p2 := nodeseek.PostSummary{ID: 2, Title: "【收】DMIT Pro", Category: "trade", Author: "bob"}
	if MatchesRule(rule, p2) {
		t.Fatal("expected excluded keyword '收' to filter out post")
	}

	p3 := nodeseek.PostSummary{ID: 3, Title: "DMIT Pro 测评", Category: "review", Author: "carol"}
	if MatchesRule(rule, p3) {
		t.Fatal("expected non-trade category to be rejected")
	}
}

package monitor

import (
	"strings"

	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/storage"
)

// MatchesRule tests whether a post satisfies a watch rule's category, include, and exclude keywords.
// Keywords use comma/newline/Chinese-comma for OR groups, and '+' within a group for AND terms.
func MatchesRule(rule storage.WatchRule, post nodeseek.PostSummary) bool {
	if !rule.Enabled {
		return false
	}
	ruleCat := nodeseek.NormalizeCategory(rule.Category)
	if ruleCat != "all" && nodeseek.NormalizeCategory(post.Category) != ruleCat {
		return false
	}

	haystack := strings.ToLower(post.Title + " " + post.Summary + " " + post.Author)
	for _, ex := range splitORGroups(rule.ExcludeKeywords) {
		if ex != "" && strings.Contains(haystack, ex) {
			return false
		}
	}

	groups := splitORGroups(rule.Keywords)
	if len(groups) == 0 {
		return false
	}
	for _, group := range groups {
		if matchANDGroup(haystack, group) {
			return true
		}
	}
	return false
}

func splitORGroups(raw string) []string {
	replacer := strings.NewReplacer("，", ",", "、", ",", "\n", ",", ";", ",", "；", ",")
	parts := strings.Split(replacer.Replace(raw), ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.ToLower(strings.TrimSpace(p)); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func matchANDGroup(haystack, group string) bool {
	terms := strings.Split(group, "+")
	matchedAny := false
	for _, term := range terms {
		t := strings.TrimSpace(term)
		if t == "" {
			continue
		}
		matchedAny = true
		if !strings.Contains(haystack, t) {
			return false
		}
	}
	return matchedAny
}

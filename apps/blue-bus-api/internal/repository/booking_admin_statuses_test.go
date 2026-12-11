package repository

import "testing"

// adminSummaryStatuses and adminStatusPredicates are two hand-kept lists of
// the same five statuses; adding to one only must fail here.
func TestAdminSummaryStatuses_MatchPredicates(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range adminSummaryStatuses {
		if seen[string(s)] {
			t.Errorf("status %q listed twice in adminSummaryStatuses", s)
		}
		seen[string(s)] = true
		if _, ok := adminStatusPredicates[s]; !ok {
			t.Errorf("status %q has no entry in adminStatusPredicates", s)
		}
	}
	for s := range adminStatusPredicates {
		if !seen[string(s)] {
			t.Errorf("status %q is in adminStatusPredicates but not adminSummaryStatuses", s)
		}
	}
}

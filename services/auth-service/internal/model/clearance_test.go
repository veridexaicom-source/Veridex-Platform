package model

import "testing"

func TestLevelRankOrder(t *testing.T) {
	want := []string{LevelPublic, LevelInternal, LevelConfidential, LevelRestricted, LevelExecutiveOnly}
	for i, l := range want {
		r, ok := LevelRank(l)
		if !ok || r != i {
			t.Errorf("LevelRank(%q) = %d, %v; want %d, true", l, r, ok, i)
		}
	}
	for _, bad := range []string{"", "secret", "Public", "top_secret"} {
		if _, ok := LevelRank(bad); ok {
			t.Errorf("LevelRank(%q) reported a known level", bad)
		}
	}
}

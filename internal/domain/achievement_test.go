package domain

import "testing"

func TestComputeAchievementsTiersAndLegends(t *testing.T) {
	badges := ComputeAchievements(
		UserAchievementStats{
			RoundsPlayed:       55,
			HuWins:             12,
			ZimoWins:           3,
			DianpaoCount:       10,
			HongzhongHeldTotal: 52,
			DrawRounds:         2,
		},
		map[string]string{
			"four_hongzhong": "2026-12-24T08:00:00Z",
		},
	)

	if len(badges) != 12 {
		t.Fatalf("expected 12 achievements, got %d", len(badges))
	}

	byID := map[string]AchievementBadge{}
	for _, b := range badges {
		byID[b.ID] = b
	}

	if byID["hu_saint"].Tier != 2 || byID["hu_saint"].NextTarget != 30 {
		t.Fatalf("expected hu_saint tier 2 next 30, got %+v", byID["hu_saint"])
	}
	if byID["dianpao_charity"].Tier != 2 {
		t.Fatalf("expected dianpao_charity tier 2, got %+v", byID["dianpao_charity"])
	}
	if byID["four_hongzhong"].Tier != 4 || !byID["four_hongzhong"].Unlocked {
		t.Fatalf("expected four_hongzhong legend tier 4, got %+v", byID["four_hongzhong"])
	}
	if byID["dealer_weld"].Tier != 0 || byID["dealer_weld"].Unlocked {
		t.Fatalf("expected dealer_weld locked, got %+v", byID["dealer_weld"])
	}

	top, total := TopSeatBadges(badges, 4)
	if total != 7 || len(top) != 4 || top[0].ID != "four_hongzhong" {
		t.Fatalf("unexpected top badges: total=%d top=%+v", total, top)
	}
}

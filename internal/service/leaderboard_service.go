package service

import (
	"fmt"
	"maja/internal/domain"
	"sort"
)

// LeaderboardEntry 表示单个榜单中的一名玩家条目。
type LeaderboardEntry struct {
	Rank         int    `json:"rank"`
	UserID       string `json:"userId"`
	Nickname     string `json:"nickname"`
	Avatar       string `json:"avatar"`
	Level        int    `json:"level"`
	Title        string `json:"title"`
	Value        int    `json:"value"`
	ValueLabel   string `json:"valueLabel"`
	Secondary    string `json:"secondary"`
	RoundsPlayed int    `json:"roundsPlayed"`
	IsSelf       bool   `json:"isSelf,omitempty"`
}

// LeaderboardBoard 表示一个独立的趣味排行榜分榜。
type LeaderboardBoard struct {
	Key         string             `json:"key"`
	Title       string             `json:"title"`
	Subtitle    string             `json:"subtitle"`
	MetricLabel string             `json:"metricLabel"`
	Entries     []LeaderboardEntry `json:"entries"`
	SelfEntry   *LeaderboardEntry  `json:"selfEntry,omitempty"`
}

// LeaderboardResponse 表示大厅熟人趣味排行榜接口返回值。
type LeaderboardResponse struct {
	Boards []LeaderboardBoard `json:"boards"`
}

func countSeatHongzhong(hand domain.HandState) int {
	count := 0
	for _, t := range hand.ConcealedTiles {
		if t == "中" {
			count++
		}
	}
	for _, t := range hand.DiscardedTiles {
		if t == "中" {
			count++
		}
	}
	for _, meld := range hand.Melds {
		for _, t := range meld {
			if t == "中" {
				count++
			}
		}
	}
	return count
}

// GetLeaderboard 基于当前注册玩家累计战绩生成熟人趣味排行榜（雀神榜、点炮慈善家、红中批发王、流局大师）。
func (s *AuthService) GetLeaderboard(viewerUserID string, limit int) LeaderboardResponse {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	s.mu.RLock()
	users := make([]*authUserRecord, 0, len(s.usersByID))
	for _, rec := range s.usersByID {
		if rec == nil || rec.Banned {
			continue
		}
		copyRec := *rec
		users = append(users, &copyRec)
	}
	s.mu.RUnlock()

	buildBoard := func(
		key string,
		title string,
		subtitle string,
		metricLabel string,
		include func(*authUserRecord) bool,
		less func(a, b *authUserRecord) bool,
		format func(*authUserRecord) (int, string, string),
	) LeaderboardBoard {
		eligible := make([]*authUserRecord, 0, len(users))
		for _, u := range users {
			if include(u) {
				eligible = append(eligible, u)
			}
		}
		sort.SliceStable(eligible, func(i, j int) bool {
			return less(eligible[i], eligible[j])
		})

		entries := make([]LeaderboardEntry, 0, limit)
		var selfEntry *LeaderboardEntry
		for idx, u := range eligible {
			rank := idx + 1
			progress := domain.ComputeLevel(u.Exp)
			val, valLabel, secondary := format(u)
			entry := LeaderboardEntry{
				Rank:         rank,
				UserID:       u.UserID,
				Nickname:     u.Nickname,
				Avatar:       u.Avatar,
				Level:        progress.Level,
				Title:        progress.Title,
				Value:        val,
				ValueLabel:   valLabel,
				Secondary:    secondary,
				RoundsPlayed: u.RoundsPlayed,
				IsSelf:       viewerUserID != "" && u.UserID == viewerUserID,
			}
			if idx < limit {
				entries = append(entries, entry)
			}
			if entry.IsSelf {
				e := entry
				selfEntry = &e
			}
		}

		return LeaderboardBoard{
			Key:         key,
			Title:       title,
			Subtitle:    subtitle,
			MetricLabel: metricLabel,
			Entries:     entries,
			SelfEntry:   selfEntry,
		}
	}

	winRatePct := func(num, den int) int {
		if den <= 0 {
			return 0
		}
		return (num*100 + den/2) / den
	}

	godBoard := buildBoard(
		"god",
		"雀神榜",
		"胡牌最多、胜率最稳的牌桌真神",
		"胡牌数",
		func(u *authUserRecord) bool { return u.RoundsPlayed > 0 || u.Exp > 0 },
		func(a, b *authUserRecord) bool {
			if a.HuWins != b.HuWins {
				return a.HuWins > b.HuWins
			}
			if a.Exp != b.Exp {
				return a.Exp > b.Exp
			}
			if a.RoundsPlayed != b.RoundsPlayed {
				return a.RoundsPlayed > b.RoundsPlayed
			}
			return a.UserID < b.UserID
		},
		func(u *authUserRecord) (int, string, string) {
			rate := winRatePct(u.HuWins, u.RoundsPlayed)
			return u.HuWins, fmt.Sprintf("%d 胡", u.HuWins), fmt.Sprintf("胜率 %d%% · %d局", rate, u.RoundsPlayed)
		},
	)

	dianpaoBoard := buildBoard(
		"dianpao",
		"点炮慈善家",
		"慷慨放炮，照亮全桌的活雷锋",
		"点炮数",
		func(u *authUserRecord) bool { return u.DianpaoCount > 0 },
		func(a, b *authUserRecord) bool {
			if a.DianpaoCount != b.DianpaoCount {
				return a.DianpaoCount > b.DianpaoCount
			}
			if a.RoundsPlayed != b.RoundsPlayed {
				return a.RoundsPlayed > b.RoundsPlayed
			}
			return a.UserID < b.UserID
		},
		func(u *authUserRecord) (int, string, string) {
			rate := winRatePct(u.DianpaoCount, u.RoundsPlayed)
			return u.DianpaoCount, fmt.Sprintf("%d 炮", u.DianpaoCount), fmt.Sprintf("慈善率 %d%% · %d局", rate, u.RoundsPlayed)
		},
	)

	hongzhongBoard := buildBoard(
		"hongzhong",
		"红中批发王",
		"红中长在手上，批发价出货",
		"红中数",
		func(u *authUserRecord) bool { return u.HongzhongHeldTotal > 0 },
		func(a, b *authUserRecord) bool {
			if a.HongzhongHeldTotal != b.HongzhongHeldTotal {
				return a.HongzhongHeldTotal > b.HongzhongHeldTotal
			}
			if a.RoundsPlayed != b.RoundsPlayed {
				return a.RoundsPlayed > b.RoundsPlayed
			}
			return a.UserID < b.UserID
		},
		func(u *authUserRecord) (int, string, string) {
			avg := 0.0
			if u.RoundsPlayed > 0 {
				avg = float64(u.HongzhongHeldTotal) / float64(u.RoundsPlayed)
			}
			return u.HongzhongHeldTotal, fmt.Sprintf("%d 张", u.HongzhongHeldTotal), fmt.Sprintf("场均 %.1f 张 · %d局", avg, u.RoundsPlayed)
		},
	)

	drawBoard := buildBoard(
		"draw",
		"流局大师",
		"专业摸干牌墙，谁也别想胡",
		"流局数",
		func(u *authUserRecord) bool { return u.DrawRounds > 0 },
		func(a, b *authUserRecord) bool {
			if a.DrawRounds != b.DrawRounds {
				return a.DrawRounds > b.DrawRounds
			}
			if a.RoundsPlayed != b.RoundsPlayed {
				return a.RoundsPlayed > b.RoundsPlayed
			}
			return a.UserID < b.UserID
		},
		func(u *authUserRecord) (int, string, string) {
			rate := winRatePct(u.DrawRounds, u.RoundsPlayed)
			return u.DrawRounds, fmt.Sprintf("%d 局", u.DrawRounds), fmt.Sprintf("流局率 %d%% · %d局", rate, u.RoundsPlayed)
		},
	)

	return LeaderboardResponse{
		Boards: []LeaderboardBoard{
			godBoard,
			dianpaoBoard,
			hongzhongBoard,
			drawBoard,
		},
	}
}

package service

import (
	"encoding/json"
	"sort"
	"time"

	"maja/internal/domain"
	"maja/internal/store"
)

// UserMatchHistoryItem 表示登录玩家单场历史对局的战绩摘要。
type UserMatchHistoryItem struct {
	RoomCode        string              `json:"roomCode"`
	JoinCode        string              `json:"joinCode,omitempty"`
	RuleSet         domain.RuleSet      `json:"ruleSet"`
	TotalRounds     int                 `json:"totalRounds"`
	CompletedRounds int                 `json:"completedRounds"`
	EndedEarly      bool                `json:"endedEarly,omitempty"`
	FinishedAt      string              `json:"finishedAt"`
	MyRank          int                 `json:"myRank"`
	MyScore         int                 `json:"myScore"`
	MyHuCount       int                 `json:"myHuCount"`
	MyDiscardLoss   int                 `json:"myDiscardLoss"`
	MyWinRounds     int                 `json:"myWinRounds"`
	Summary         domain.MatchSummary `json:"summary"`
}

// UserMatchHistoryResponse 表示个人历史战绩接口返回结构。
type UserMatchHistoryResponse struct {
	TotalMatches int                    `json:"totalMatches"`
	TotalWins    int                    `json:"totalWins"`
	TotalScore   int                    `json:"totalScore"`
	BestScore    int                    `json:"bestScore"`
	Items        []UserMatchHistoryItem `json:"items"`
}

type historyEntry struct {
	item UserMatchHistoryItem
	ts   time.Time
}

// ListUserMatchHistory 查询指定登录用户参与过的最近非单人完赛对局战绩。
func (s *RoomService) ListUserMatchHistory(userID string, limit int) UserMatchHistoryResponse {
	resp := UserMatchHistoryResponse{Items: []UserMatchHistoryItem{}}
	if userID == "" {
		return resp
	}
	if limit <= 0 {
		limit = 30
	}
	if limit > 50 {
		limit = 50
	}

	entriesByRoom := make(map[string]historyEntry)

	// 1. 先采集内存中已完赛的非单人房
	for code, room := range s.rooms {
		if room == nil || room.Solo || room.Status != domain.RoomStatusFinished {
			continue
		}
		mySeat, ok := findSeatByUserID(room.Seats[:], userID)
		if !ok {
			continue
		}
		summary, ok := s.summaries[code]
		if !ok || len(summary.Rankings) == 0 {
			continue
		}
		ts := room.LastActiveAt
		if ts.IsZero() {
			ts = room.CreatedAt
		}
		if ts.IsZero() {
			ts = time.Now()
		}
		entriesByRoom[code] = historyEntry{
			item: buildHistoryItem(room.RoomCode, room.JoinCode, domain.NormalizeRuleSet(room.RuleSet), room.TotalRounds, mySeat.Nickname, summary, ts),
			ts:   ts,
		}
	}

	// 2. 再从持久化仓库补充历史记录（批量读取整场总结，避免 N+1 查询）
	if adminRepo, ok := s.repo.(store.AdminRepository); ok {
		if roomModels, err := adminRepo.ListAllRoomsIncludingDeleted(); err == nil {
			type candidate struct {
				model    store.RoomModel
				nickname string
			}
			candidates := make([]candidate, 0)
			roomCodes := make([]string, 0)
			for _, rm := range roomModels {
				if rm.Solo {
					continue
				}
				if _, exists := entriesByRoom[rm.RoomCode]; exists {
					continue
				}
				var seats []domain.Seat
				if len(rm.SeatsJSON) == 0 || json.Unmarshal(rm.SeatsJSON, &seats) != nil {
					continue
				}
				mySeat, found := findSeatByUserID(seats, userID)
				if !found {
					continue
				}
				candidates = append(candidates, candidate{model: rm, nickname: mySeat.Nickname})
				roomCodes = append(roomCodes, rm.RoomCode)
			}

			summaryMap := make(map[string]store.MatchSummaryModel, len(roomCodes))
			if len(roomCodes) > 0 {
				if histRepo, ok := s.repo.(store.HistoryRepository); ok {
					if summaries, err := histRepo.ListMatchSummariesByRoomCodes(roomCodes); err == nil {
						for _, sm := range summaries {
							if _, exists := summaryMap[sm.RoomCode]; !exists {
								summaryMap[sm.RoomCode] = sm
							}
						}
					}
				} else {
					for _, code := range roomCodes {
						if sm, err := s.repo.GetMatchSummary(code); err == nil {
							summaryMap[code] = sm
						}
					}
				}
			}

			for _, cand := range candidates {
				sm, ok := summaryMap[cand.model.RoomCode]
				if !ok || len(sm.SummaryJSON) == 0 {
					continue
				}
				var summary domain.MatchSummary
				if json.Unmarshal(sm.SummaryJSON, &summary) != nil || len(summary.Rankings) == 0 {
					continue
				}
				joinCode := ""
				if cand.model.JoinCode != nil {
					joinCode = *cand.model.JoinCode
				}
				ts := sm.CreatedAt
				if ts.IsZero() {
					ts = cand.model.UpdatedAt
				}
				if ts.IsZero() {
					ts = cand.model.CreatedAt
				}
				entriesByRoom[cand.model.RoomCode] = historyEntry{
					item: buildHistoryItem(
						cand.model.RoomCode,
						joinCode,
						domain.NormalizeRuleSet(domain.RuleSet(cand.model.RuleSet)),
						cand.model.TotalRounds,
						cand.nickname,
						summary,
						ts,
					),
					ts: ts,
				}
			}
		}
	}

	all := make([]historyEntry, 0, len(entriesByRoom))
	for _, entry := range entriesByRoom {
		all = append(all, entry)
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].ts.Equal(all[j].ts) {
			return all[i].ts.After(all[j].ts)
		}
		return all[i].item.RoomCode > all[j].item.RoomCode
	})

	resp.TotalMatches = len(all)
	bestInit := false
	for _, entry := range all {
		if entry.item.MyRank == 1 {
			resp.TotalWins++
		}
		resp.TotalScore += entry.item.MyScore
		if !bestInit || entry.item.MyScore > resp.BestScore {
			resp.BestScore = entry.item.MyScore
			bestInit = true
		}
	}
	if len(all) > limit {
		all = all[:limit]
	}
	resp.Items = make([]UserMatchHistoryItem, 0, len(all))
	for _, entry := range all {
		resp.Items = append(resp.Items, entry.item)
	}
	return resp
}

func findSeatByUserID(seats []domain.Seat, userID string) (domain.Seat, bool) {
	for _, seat := range seats {
		if seat.UserID != "" && seat.UserID == userID {
			return seat, true
		}
	}
	return domain.Seat{}, false
}

func buildHistoryItem(
	roomCode string,
	joinCode string,
	ruleSet domain.RuleSet,
	roomTotalRounds int,
	myNickname string,
	summary domain.MatchSummary,
	finishedAt time.Time,
) UserMatchHistoryItem {
	totalRounds := summary.TotalRounds
	if totalRounds <= 0 {
		totalRounds = roomTotalRounds
	}
	item := UserMatchHistoryItem{
		RoomCode:        roomCode,
		JoinCode:        joinCode,
		RuleSet:         ruleSet,
		TotalRounds:     totalRounds,
		CompletedRounds: summary.CompletedRounds,
		EndedEarly:      summary.EndedEarly,
		FinishedAt:      finishedAt.UTC().Format(time.RFC3339),
		Summary:         summary,
	}
	for _, r := range summary.Rankings {
		if r.Nickname == myNickname {
			item.MyRank = r.Rank
			item.MyScore = r.Score
			item.MyHuCount = r.HuCount
			item.MyDiscardLoss = r.DiscardLossCount
			item.MyWinRounds = r.WinRounds
			break
		}
	}
	return item
}

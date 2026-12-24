package domain

import "sort"

// AchievementBadge 表示玩家档案中的一枚趣味成就徽章（支持 4 阶视觉升级）。
type AchievementBadge struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"` // "tiered" | "legend"
	Tier        int    `json:"tier"`     // 0=未解锁, 1=铜, 2=银, 3=金, 4=传说
	MaxTier     int    `json:"maxTier"`
	Progress    int    `json:"progress"`
	NextTarget  int    `json:"nextTarget"`
	Unlocked    bool   `json:"unlocked"`
	UnlockedAt  string `json:"unlockedAt,omitempty"`
}

// AchievementUnlock 表示单局结算中新解锁或升阶的一枚徽章，用于牌桌弹窗播报。
type AchievementUnlock struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Tier     int    `json:"tier"`
	Upgraded bool   `json:"upgraded,omitempty"`
}

// SeatBadge 表示牌桌对手资料卡上展示的精简徽章摘要。
type SeatBadge struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Tier int    `json:"tier"`
}

// UserAchievementStats 汇总用于判定多阶成就的累计战绩。
type UserAchievementStats struct {
	RoundsPlayed       int
	HuWins             int
	ZimoWins           int
	DianpaoCount       int
	HongzhongHeldTotal int
	DrawRounds         int
}

type tieredBadgeSpec struct {
	ID          string
	Name        string
	Description string
	Thresholds  [4]int
	Extract     func(UserAchievementStats) int
}

type legendBadgeSpec struct {
	ID          string
	Name        string
	Description string
}

var tieredBadgeSpecs = []tieredBadgeSpec{
	{
		ID:          "hu_saint",
		Name:        "天选胡牌圣体",
		Description: "累计胡牌次数达成 1 / 10 / 30 / 100 次",
		Thresholds:  [4]int{1, 10, 30, 100},
		Extract:     func(s UserAchievementStats) int { return s.HuWins },
	},
	{
		ID:          "dianpao_charity",
		Name:        "点炮慈善大师",
		Description: "累计点炮次数达成 3 / 10 / 30 / 80 次",
		Thresholds:  [4]int{3, 10, 30, 80},
		Extract:     func(s UserAchievementStats) int { return s.DianpaoCount },
	},
	{
		ID:          "hongzhong_wholesale",
		Name:        "红中进货渠道",
		Description: "累计摸到或持有红中 10 / 50 / 150 / 400 张",
		Thresholds:  [4]int{10, 50, 150, 400},
		Extract:     func(s UserAchievementStats) int { return s.HongzhongHeldTotal },
	},
	{
		ID:          "wall_cleaner",
		Name:        "牌墙清道夫",
		Description: "累计参与流局 2 / 8 / 20 / 50 局",
		Thresholds:  [4]int{2, 8, 20, 50},
		Extract:     func(s UserAchievementStats) int { return s.DrawRounds },
	},
	{
		ID:          "zimo_engine",
		Name:        "自摸永动机",
		Description: "累计自摸胡牌 3 / 15 / 40 / 100 次",
		Thresholds:  [4]int{3, 15, 40, 100},
		Extract:     func(s UserAchievementStats) int { return s.ZimoWins },
	},
	{
		ID:          "table_regular",
		Name:        "牌桌钉子户",
		Description: "累计完成小局 10 / 50 / 150 / 500 局",
		Thresholds:  [4]int{10, 50, 150, 500},
		Extract:     func(s UserAchievementStats) int { return s.RoundsPlayed },
	},
}

var legendBadgeSpecs = []legendBadgeSpec{
	{
		ID:          "four_hongzhong",
		Name:        "四中直接下班",
		Description: "红中模式手握 4 张红中直接胡牌",
	},
	{
		ID:          "pure_no_wild",
		Name:        "纯血零赖战神",
		Description: "红中模式无红中自摸翻倍胡牌",
	},
	{
		ID:          "gang_bloom",
		Name:        "杠完就胡离谱",
		Description: "杠牌补摸直接触发杠上开花自摸胡",
	},
	{
		ID:          "multi_hu",
		Name:        "一炮全桌买单",
		Description: "经典模式一炮多响中成功胡牌",
	},
	{
		ID:          "bird_radar",
		Name:        "抓鸟雷达满格",
		Description: "单局扎鸟命中 6 码及以上",
	},
	{
		ID:          "dealer_weld",
		Name:        "焊死庄家位",
		Description: "同一场对局内连续坐庄 3 把",
	},
}

// ComputeAchievements 根据累计战绩与已触发名场面映射计算完整的 12 枚徽章状态。
func ComputeAchievements(stats UserAchievementStats, legendUnlocked map[string]string) []AchievementBadge {
	out := make([]AchievementBadge, 0, len(tieredBadgeSpecs)+len(legendBadgeSpecs))
	for _, spec := range tieredBadgeSpecs {
		val := spec.Extract(stats)
		tier := 0
		nextTarget := spec.Thresholds[0]
		for idx, th := range spec.Thresholds {
			if val >= th {
				tier = idx + 1
				if idx+1 < len(spec.Thresholds) {
					nextTarget = spec.Thresholds[idx+1]
				} else {
					nextTarget = th
				}
			}
		}
		out = append(out, AchievementBadge{
			ID:          spec.ID,
			Name:        spec.Name,
			Description: spec.Description,
			Category:    "tiered",
			Tier:        tier,
			MaxTier:     4,
			Progress:    val,
			NextTarget:  nextTarget,
			Unlocked:    tier > 0,
		})
	}
	for _, spec := range legendBadgeSpecs {
		unlockedAt := ""
		if legendUnlocked != nil {
			unlockedAt = legendUnlocked[spec.ID]
		}
		unlocked := unlockedAt != ""
		tier := 0
		progress := 0
		if unlocked {
			tier = 4
			progress = 1
		}
		out = append(out, AchievementBadge{
			ID:          spec.ID,
			Name:        spec.Name,
			Description: spec.Description,
			Category:    "legend",
			Tier:        tier,
			MaxTier:     4,
			Progress:    progress,
			NextTarget:  1,
			Unlocked:    unlocked,
			UnlockedAt:  unlockedAt,
		})
	}
	return out
}

// TopSeatBadges 选出玩家已点亮徽章中阶位最高的若干枚，以及总点亮数，供牌桌资料卡展示。
func TopSeatBadges(badges []AchievementBadge, limit int) ([]SeatBadge, int) {
	if limit <= 0 {
		limit = 4
	}
	unlocked := make([]AchievementBadge, 0, len(badges))
	for _, b := range badges {
		if b.Unlocked && b.Tier > 0 {
			unlocked = append(unlocked, b)
		}
	}
	total := len(unlocked)
	if total == 0 {
		return nil, 0
	}
	sort.SliceStable(unlocked, func(i, j int) bool {
		if unlocked[i].Tier != unlocked[j].Tier {
			return unlocked[i].Tier > unlocked[j].Tier
		}
		if unlocked[i].Category != unlocked[j].Category {
			return unlocked[i].Category == "legend"
		}
		return unlocked[i].Progress > unlocked[j].Progress
	})
	if len(unlocked) > limit {
		unlocked = unlocked[:limit]
	}
	top := make([]SeatBadge, 0, len(unlocked))
	for _, b := range unlocked {
		top = append(top, SeatBadge{ID: b.ID, Name: b.Name, Tier: b.Tier})
	}
	return top, total
}

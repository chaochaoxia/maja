package domain

import (
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	// MaxAvatarBytes 限制自定义头像解码后的最大字节数（200 KB）。
	MaxAvatarBytes = 200 * 1024
	// UserRolePlayer 表示普通注册玩家。
	UserRolePlayer = "player"
	// UserRoleAdmin 表示后台管理员。
	UserRoleAdmin = "admin"
)

// NormalizeUserRole 规整用户角色，默认返回 player。
func NormalizeUserRole(role string) string {
	if strings.EqualFold(strings.TrimSpace(role), UserRoleAdmin) {
		return UserRoleAdmin
	}
	return UserRolePlayer
}

// LevelTier 描述单个等级的经验门槛与称号定义。
type LevelTier struct {
	Level  int    `json:"level"`
	Title  string `json:"title"`
	MinExp int    `json:"minExp"`
}

// LevelTiers 定义 LV.1 – LV.10 完整等级阶梯（抽象搞笑称号 + 含金量递进曲线）。
var LevelTiers = []LevelTier{
	{Level: 1, Title: "纯血大冤种", MinExp: 0},
	{Level: 2, Title: "麻将绝缘体", MinExp: 30},
	{Level: 3, Title: "见牌就碰怪", MinExp: 80},
	{Level: 4, Title: "已读乱胡王", MinExp: 160},
	{Level: 5, Title: "暗中扣牌鼠", MinExp: 280},
	{Level: 6, Title: "红中批发商", MinExp: 450},
	{Level: 7, Title: "牌桌土匪头", MinExp: 680},
	{Level: 8, Title: "发牌机亲戚", MinExp: 980},
	{Level: 9, Title: "人形自走挂", MinExp: 1400},
	{Level: 10, Title: "万物皆可胡", MinExp: 2000},
}

// LevelProgress 表示玩家当前的等级与升级进度。
type LevelProgress struct {
	Level           int    `json:"level"`
	Title           string `json:"title"`
	Exp             int    `json:"exp"`
	CurrentLevelExp int    `json:"currentLevelExp"`
	NextLevelExp    int    `json:"nextLevelExp"`
	MaxLevel        bool   `json:"maxLevel"`
}

// ComputeLevel 根据累计经验值计算对应的 LV.1 – LV.10 等级、称号与升级进度。
func ComputeLevel(exp int) LevelProgress {
	if exp < 0 {
		exp = 0
	}
	current := LevelTiers[0]
	nextExp := LevelTiers[1].MinExp
	isMax := false
	for i, tier := range LevelTiers {
		if exp >= tier.MinExp {
			current = tier
			if i+1 < len(LevelTiers) {
				nextExp = LevelTiers[i+1].MinExp
				isMax = false
			} else {
				nextExp = tier.MinExp
				isMax = true
			}
		}
	}
	return LevelProgress{
		Level:           current.Level,
		Title:           current.Title,
		Exp:             exp,
		CurrentLevelExp: current.MinExp,
		NextLevelExp:    nextExp,
		MaxLevel:        isMax,
	}
}

// User 表示已注册登录的玩家档案与等级信息。
type User struct {
	UserID          string `json:"userId"`
	Username        string `json:"username"`
	FriendCode      string `json:"friendCode,omitempty"`
	Nickname        string `json:"nickname"`
	Avatar          string `json:"avatar"`
	Role            string `json:"role,omitempty"`
	Banned          bool   `json:"banned,omitempty"`
	Exp             int    `json:"exp"`
	RoundsPlayed    int    `json:"roundsPlayed"`
	HuWins          int    `json:"huWins"`
	Level           int    `json:"level"`
	Title           string `json:"title"`
	CurrentLevelExp int    `json:"currentLevelExp"`
	NextLevelExp    int                `json:"nextLevelExp"`
	MaxLevel        bool               `json:"maxLevel"`
	Achievements    []AchievementBadge `json:"achievements,omitempty"`
	CreatedAt       string             `json:"createdAt,omitempty"`
}

// ExpReward 记录单个登录玩家在一小局结算中获得的经验与升级变化。
type ExpReward struct {
	SeatIndex   int    `json:"seatIndex"`
	UserID      string `json:"userId"`
	Nickname    string `json:"nickname"`
	Gained      int    `json:"gained"`
	WonHu       bool   `json:"wonHu,omitempty"`
	TotalExp    int    `json:"totalExp"`
	LevelBefore int    `json:"levelBefore"`
	LevelAfter  int    `json:"levelAfter"`
	TitleAfter      string              `json:"titleAfter"`
	LeveledUp       bool                `json:"leveledUp,omitempty"`
	NewAchievements []AchievementUnlock `json:"newAchievements,omitempty"`
}

// IsCustomAvatarDataURL 判断字符串是否为允许的 Base64 图片 Data URL。
func IsCustomAvatarDataURL(avatar string) bool {
	return strings.HasPrefix(avatar, "data:image/jpeg;base64,") ||
		strings.HasPrefix(avatar, "data:image/jpg;base64,") ||
		strings.HasPrefix(avatar, "data:image/png;base64,") ||
		strings.HasPrefix(avatar, "data:image/webp;base64,")
}

// ValidateAvatar 校验头像标识（内置 8 款头像或 ≤200KB 的 Base64 图片）。
func ValidateAvatar(avatar string) error {
	if avatar == "" {
		return nil
	}
	if IsValidAvatarID(avatar) {
		return nil
	}
	if !IsCustomAvatarDataURL(avatar) {
		return fmt.Errorf("invalid avatar")
	}
	comma := strings.IndexByte(avatar, ',')
	if comma < 0 || comma == len(avatar)-1 {
		return fmt.Errorf("invalid avatar")
	}
	encoded := avatar[comma+1:]
	// 粗略上限预检，避免先解码超大 payload 消耗内存。
	if len(encoded) > (MaxAvatarBytes*4/3)+16 {
		return fmt.Errorf("avatar too large")
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) == 0 {
		return fmt.Errorf("invalid avatar")
	}
	if len(raw) > MaxAvatarBytes {
		return fmt.Errorf("avatar too large")
	}
	return nil
}

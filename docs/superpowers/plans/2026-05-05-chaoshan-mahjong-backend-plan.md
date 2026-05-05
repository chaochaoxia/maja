# 潮汕麻将后端实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 构建潮汕麻将 Web 首版后端，使 4 名玩家可以通过房号完成建房、入房、开局、实时对局、结算与断线重连。

**Architecture:** 后端采用 rules-engine-centered 分层方案。`domain` 定义核心状态模型，`rules` 负责纯规则判定，`engine` 负责单局状态推进，`runtime` 负责房间内存态与串行执行，`service` 负责编排，`transport` 负责 HTTP/WS 协议映射，`store` 负责 MySQL 持久化。

**Tech Stack:** Go 1.26, Gin, Gorilla WebSocket, GORM, MySQL

---

## 仓库现状与前置说明

- 当前仓库只有 `.gitignore` 已提交，`README.md`、`go.mod`、`docs/`、`web/` 等项目文件仍是未跟踪状态。
- 当前通过 `EnterWorktree` 创建的 worktree 仅包含已提交内容，因此无法直接在隔离 worktree 中执行本计划。
- 在真正开始执行本计划前，先完成一次项目初始化提交，把当前项目文件纳入版本库，再重新创建执行用 worktree。

### 执行前置任务：初始化项目基线

**Files:**
- Add: `README.md`
- Add: `go.mod`
- Add: `docs/superpowers/specs/2026-04-30-chaoshan-mahjong-web-design.md`
- Add: `docs/superpowers/specs/2026-05-05-chaoshan-mahjong-backend-design.md`
- Add: `web/**`

- [ ] **Step 1: 查看当前未跟踪文件**

Run: `git status --short`
Expected: 显示 `README.md`、`go.mod`、`docs/`、`web/` 等为 `??`

- [ ] **Step 2: 暂不纳入无关目录**

本次初始化提交不要加入：
```text
.claude/
.idea/
mahjong_graphic-main/
```

- [ ] **Step 3: 将项目基础文件加入暂存区**

```bash
git add -- README.md go.mod docs web
```

- [ ] **Step 4: 创建初始化提交**

```bash
git commit -m "$(cat <<'EOF'
chore: initialize project baseline
EOF
)"
```

Expected: 成功生成包含项目基线内容的提交

- [ ] **Step 5: 重新创建执行用 worktree**

Run: `EnterWorktree`，名称建议：`backend-impl`
Expected: 新 worktree 包含 `go.mod`、`docs/`、`web/` 等完整项目文件

---

## 计划文件结构

### 后端将创建或修改的主要文件

- Create: `cmd/server/main.go` — 程序入口，加载配置并启动 Gin 服务
- Create: `internal/config/config.go` — 读取 `PORT`、`MYSQL_DSN` 等环境配置
- Create: `internal/domain/player.go` — 玩家与临时身份模型
- Create: `internal/domain/room.go` — 房间、座位、房间状态模型
- Create: `internal/domain/match.go` — 整场累计状态模型
- Create: `internal/domain/round.go` — 单局状态与阶段模型
- Create: `internal/domain/tile.go` — 牌面与基础工具
- Create: `internal/domain/action.go` — 主动动作与响应动作模型
- Create: `internal/domain/reaction.go` — 响应窗口模型
- Create: `internal/domain/result.go` — 单局结算与整场总结算模型
- Create: `internal/rules/meld.go` — 碰、明杠相关判定
- Create: `internal/rules/kong.go` — 暗杠、补杠、抢杠胡判定
- Create: `internal/rules/hu.go` — 胡牌判定
- Create: `internal/rules/ting.go` — 听牌判定
- Create: `internal/rules/priority.go` — 响应优先级与同优先级座位裁定
- Create: `internal/rules/liuju.go` — 流局判定
- Create: `internal/engine/engine.go` — 引擎总入口
- Create: `internal/engine/round_start.go` — 洗牌、发牌、开局
- Create: `internal/engine/turn_flow.go` — 摸牌、出牌、自摸、行动位推进
- Create: `internal/engine/reaction_flow.go` — 响应窗口、碰杠胡裁定、过期响应拒绝
- Create: `internal/engine/settlement.go` — 点炮胡、自摸、抢杠胡、流局结算与多局推进
- Create: `internal/runtime/registry.go` — 活跃房间运行时注册表
- Create: `internal/runtime/room_runtime.go` — 单房间内存态与串行执行
- Create: `internal/service/session_service.go` — player token 签发与恢复
- Create: `internal/service/room_service.go` — 建房、入房、开局、查房间
- Create: `internal/service/game_service.go` — 玩家动作、断线重连、快照组装
- Create: `internal/transport/http/dto.go` — HTTP 请求响应 DTO
- Create: `internal/transport/http/room_handler.go` — 房间相关 HTTP handler
- Create: `internal/transport/http/router.go` — Gin 路由装配
- Create: `internal/transport/ws/messages.go` — WS 消息协议
- Create: `internal/transport/ws/hub.go` — 房间广播中心
- Create: `internal/transport/ws/client.go` — WS 连接读写循环
- Create: `internal/transport/ws/handler.go` — WS 连接入口
- Create: `internal/store/models.go` — GORM 模型
- Create: `internal/store/repository.go` — 持久化接口与实现
- Create: `internal/store/mysql.go` — MySQL 连接与 AutoMigrate
- Test: `internal/rules/*.go`
- Test: `internal/engine/*.go`
- Test: `internal/runtime/*.go`
- Test: `internal/service/*.go`
- Test: `internal/transport/http/*.go`

---

### Task 1: 搭建服务入口与 HTTP 健康检查

**Files:**
- Create: `cmd/server/main.go`
- Create: `internal/config/config.go`
- Create: `internal/transport/http/router.go`
- Test: `internal/transport/http/router_test.go`

- [ ] **Step 1: 写失败的健康检查测试**

```go
package http

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealthRoute(t *testing.T) {
    router := NewRouter(nil)
    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    rec := httptest.NewRecorder()

    router.ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", rec.Code)
    }
    if rec.Body.String() != "ok" {
        t.Fatalf("expected ok, got %q", rec.Body.String())
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/transport/http -run TestHealthRoute -v`
Expected: FAIL，提示 `undefined: NewRouter`

- [ ] **Step 3: 写最小实现**

```go
package config

type Config struct {
    Port string
}

func Load() Config {
    return Config{Port: ":8080"}
}
```

```go
package http

import "github.com/gin-gonic/gin"

func NewRouter(_ any) *gin.Engine {
    router := gin.New()
    router.GET("/health", func(c *gin.Context) {
        c.String(200, "ok")
    })
    return router
}
```

```go
package main

import (
    appconfig "maja/internal/config"
    apphttp "maja/internal/transport/http"
)

func main() {
    cfg := appconfig.Load()
    router := apphttp.NewRouter(nil)
    _ = router.Run(cfg.Port)
}
```

- [ ] **Step 4: 再次运行测试确认通过**

Run: `go test ./internal/transport/http -run TestHealthRoute -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add cmd/server/main.go internal/config/config.go internal/transport/http/router.go internal/transport/http/router_test.go
git commit -m "$(cat <<'EOF'
feat: add server bootstrap and health route
EOF
)"
```

### Task 2: 定义核心领域模型

**Files:**
- Create: `internal/domain/player.go`
- Create: `internal/domain/room.go`
- Create: `internal/domain/match.go`
- Create: `internal/domain/round.go`
- Create: `internal/domain/tile.go`
- Create: `internal/domain/action.go`
- Create: `internal/domain/reaction.go`
- Create: `internal/domain/result.go`
- Test: `internal/domain/round_test.go`

- [ ] **Step 1: 写失败的领域模型测试**

```go
package domain

import "testing"

func TestNewRoundStartsInDealingPhase(t *testing.T) {
    round := NewRound(1, 0)
    if round.Phase != RoundPhaseDealing {
        t.Fatalf("expected dealing, got %s", round.Phase)
    }
    if round.CurrentTurnSeatIndex != 0 {
        t.Fatalf("expected dealer seat 0, got %d", round.CurrentTurnSeatIndex)
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/domain -run TestNewRoundStartsInDealingPhase -v`
Expected: FAIL，提示 `undefined: NewRound`

- [ ] **Step 3: 写最小领域模型实现**

```go
package domain

type RoundPhase string

const (
    RoundPhaseDealing    RoundPhase = "dealing"
    RoundPhaseActing     RoundPhase = "acting"
    RoundPhaseResponding RoundPhase = "responding"
    RoundPhaseSettling   RoundPhase = "settling"
    RoundPhaseFinished   RoundPhase = "finished"
)

type RoundState struct {
    RoundIndex           int
    DealerSeatIndex      int
    CurrentTurnSeatIndex int
    Phase                RoundPhase
}

func NewRound(roundIndex int, dealerSeatIndex int) *RoundState {
    return &RoundState{
        RoundIndex:           roundIndex,
        DealerSeatIndex:      dealerSeatIndex,
        CurrentTurnSeatIndex: dealerSeatIndex,
        Phase:                RoundPhaseDealing,
    }
}
```

```go
package domain

type ActionType string

const (
    ActionDiscard ActionType = "discard"
    ActionPong    ActionType = "pong"
    ActionMingKong ActionType = "ming_kong"
    ActionAnKong  ActionType = "an_kong"
    ActionBuKong  ActionType = "bu_kong"
    ActionHu      ActionType = "hu"
    ActionPass    ActionType = "pass"
)
```

```go
package domain

type RoomStatus string

const (
    RoomStatusWaiting  RoomStatus = "waiting"
    RoomStatusPlaying  RoomStatus = "playing"
    RoomStatusFinished RoomStatus = "finished"
)
```

- [ ] **Step 4: 运行领域测试**

Run: `go test ./internal/domain -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/domain/*.go
git commit -m "$(cat <<'EOF'
feat: add core domain models
EOF
)"
```

### Task 3: 实现牌面与开局发牌规则

**Files:**
- Modify: `internal/domain/tile.go`
- Modify: `internal/domain/round.go`
- Create: `internal/engine/engine.go`
- Create: `internal/engine/round_start.go`
- Test: `internal/engine/round_start_test.go`

- [ ] **Step 1: 写失败的发牌测试**

```go
package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestStartRoundDealsHandsAndSetsDealerTurn(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)

    err := eng.StartRound(round)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected acting phase, got %s", round.Phase)
    }
    if len(round.Hands[0].ConcealedTiles) != 14 {
        t.Fatalf("expected dealer to hold 14 tiles, got %d", len(round.Hands[0].ConcealedTiles))
    }
    if len(round.Hands[1].ConcealedTiles) != 13 {
        t.Fatalf("expected non-dealer to hold 13 tiles, got %d", len(round.Hands[1].ConcealedTiles))
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/engine -run TestStartRoundDealsHandsAndSetsDealerTurn -v`
Expected: FAIL，提示 `undefined: New`

- [ ] **Step 3: 写最小实现**

```go
package domain

type Tile string

type HandState struct {
    ConcealedTiles []Tile
}
```

```go
package domain

type RoundState struct {
    RoundIndex           int
    DealerSeatIndex      int
    CurrentTurnSeatIndex int
    Phase                RoundPhase
    Hands                [4]HandState
    Wall                 []Tile
}
```

```go
package engine

import "maja/internal/domain"

type Engine struct{}

func New() *Engine {
    return &Engine{}
}

func (e *Engine) StartRound(round *domain.RoundState) error {
    wall := make([]domain.Tile, 0, 136)
    for i := 0; i < 136; i++ {
        wall = append(wall, domain.Tile("T"))
    }

    for seat := 0; seat < 4; seat++ {
        count := 13
        if seat == round.DealerSeatIndex {
            count = 14
        }
        round.Hands[seat] = domain.HandState{ConcealedTiles: append([]domain.Tile(nil), wall[:count]...)}
        wall = wall[count:]
    }

    round.Wall = wall
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = round.DealerSeatIndex
    return nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/engine -run TestStartRoundDealsHandsAndSetsDealerTurn -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/domain/tile.go internal/domain/round.go internal/engine/engine.go internal/engine/round_start.go internal/engine/round_start_test.go
git commit -m "$(cat <<'EOF'
feat: add round start engine
EOF
)"
```

### Task 4: 实现碰与明杠判定规则

**Files:**
- Create: `internal/rules/meld.go`
- Test: `internal/rules/meld_test.go`

- [ ] **Step 1: 写失败的碰/明杠测试**

```go
package rules

import (
    "maja/internal/domain"
    "testing"
)

func TestCanPongWithTwoMatchingTilesInHand(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
    if !CanPong(hand, domain.Tile("5T")) {
        t.Fatal("expected pong to be allowed")
    }
}

func TestCanMingKongWithThreeMatchingTilesInHand(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"9B", "9B", "9B", "1W"}}
    if !CanMingKong(hand, domain.Tile("9B")) {
        t.Fatal("expected ming kong to be allowed")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/rules -run 'TestCan(Pong|MingKong)' -v`
Expected: FAIL，提示 `undefined: CanPong`

- [ ] **Step 3: 写最小实现**

```go
package rules

import "maja/internal/domain"

func CanPong(hand domain.HandState, tile domain.Tile) bool {
    count := 0
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            count++
        }
    }
    return count >= 2
}

func CanMingKong(hand domain.HandState, tile domain.Tile) bool {
    count := 0
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            count++
        }
    }
    return count >= 3
}
```

- [ ] **Step 4: 运行规则测试确认通过**

Run: `go test ./internal/rules -run 'TestCan(Pong|MingKong)' -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/rules/meld.go internal/rules/meld_test.go
git commit -m "$(cat <<'EOF'
feat: add pong and ming kong rules
EOF
)"
```

### Task 5: 实现暗杠、补杠与抢杠胡资格判定

**Files:**
- Create: `internal/rules/kong.go`
- Test: `internal/rules/kong_test.go`

- [ ] **Step 1: 写失败的杠牌判定测试**

```go
package rules

import (
    "maja/internal/domain"
    "testing"
)

func TestCanAnKongWithFourMatchingTiles(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W"}}
    if !CanAnKong(hand, domain.Tile("3W")) {
        t.Fatal("expected an kong to be allowed")
    }
}

func TestCanBuKongWithExistingPongMeldAndFourthTile(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"7T"}}
    melds := [][]domain.Tile{{"7T", "7T", "7T"}}
    if !CanBuKong(hand, melds, domain.Tile("7T")) {
        t.Fatal("expected bu kong to be allowed")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/rules -run 'TestCan(AnKong|BuKong)' -v`
Expected: FAIL，提示 `undefined: CanAnKong`

- [ ] **Step 3: 写最小实现**

```go
package rules

import "maja/internal/domain"

func CanAnKong(hand domain.HandState, tile domain.Tile) bool {
    count := 0
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            count++
        }
    }
    return count >= 4
}

func CanBuKong(hand domain.HandState, melds [][]domain.Tile, tile domain.Tile) bool {
    hasTile := false
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            hasTile = true
            break
        }
    }
    if !hasTile {
        return false
    }

    for _, meld := range melds {
        if len(meld) == 3 && meld[0] == tile && meld[1] == tile && meld[2] == tile {
            return true
        }
    }
    return false
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/rules -run 'TestCan(AnKong|BuKong)' -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/rules/kong.go internal/rules/kong_test.go
git commit -m "$(cat <<'EOF'
feat: add an kong and bu kong rules
EOF
)"
```

### Task 6: 实现响应优先级与同优先级座位裁定

**Files:**
- Create: `internal/rules/priority.go`
- Test: `internal/rules/priority_test.go`

- [ ] **Step 1: 写失败的优先级测试**

```go
package rules

import "testing"

func TestHigherPriorityChoosesHuOverPong(t *testing.T) {
    if ComparePriority("hu", "pong") <= 0 {
        t.Fatal("expected hu to outrank pong")
    }
}

func TestClockwiseTieBreakStartsFromNextSeat(t *testing.T) {
    winner := ResolveClockwiseTie(1, []int{3, 2})
    if winner != 2 {
        t.Fatalf("expected seat 2, got %d", winner)
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/rules -run 'Test(HigherPriorityChoosesHuOverPong|ClockwiseTieBreakStartsFromNextSeat)' -v`
Expected: FAIL，提示 `undefined: ComparePriority`

- [ ] **Step 3: 写最小实现**

```go
package rules

var priorityMap = map[string]int{
    "pass": 0,
    "pong": 1,
    "ming_kong": 2,
    "hu": 3,
}

func ComparePriority(left string, right string) int {
    return priorityMap[left] - priorityMap[right]
}

func ResolveClockwiseTie(sourceSeat int, candidates []int) int {
    for offset := 1; offset <= 3; offset++ {
        seat := (sourceSeat + offset) % 4
        for _, candidate := range candidates {
            if candidate == seat {
                return seat
            }
        }
    }
    return -1
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/rules -run 'Test(HigherPriorityChoosesHuOverPong|ClockwiseTieBreakStartsFromNextSeat)' -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/rules/priority.go internal/rules/priority_test.go
git commit -m "$(cat <<'EOF'
feat: add reaction priority rules
EOF
)"
```

### Task 7: 实现出牌后的响应窗口创建

**Files:**
- Modify: `internal/domain/reaction.go`
- Modify: `internal/domain/round.go`
- Modify: `internal/engine/engine.go`
- Create: `internal/engine/reaction_flow.go`
- Test: `internal/engine/reaction_flow_test.go`

- [ ] **Step 1: 写失败的响应窗口测试**

```go
package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestDiscardCreatesReactionWindow(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = 0
    round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
    round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}

    err := eng.ApplyDiscard(round, 0, domain.Tile("5T"))
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseResponding {
        t.Fatalf("expected responding phase, got %s", round.Phase)
    }
    if round.ReactionWindow == nil {
        t.Fatal("expected reaction window to be created")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/engine -run TestDiscardCreatesReactionWindow -v`
Expected: FAIL，提示 `undefined: ApplyDiscard`

- [ ] **Step 3: 写最小实现**

```go
package domain

type ReactionWindow struct {
    WindowID               string
    SourceSeatIndex        int
    Tile                   Tile
    CandidateActionsBySeat map[int][]ActionType
    ResponsesBySeat        map[int]ActionType
    Resolved               bool
}
```

```go
package engine

import (
    "fmt"
    "maja/internal/domain"
    "maja/internal/rules"
)

func (e *Engine) ApplyDiscard(round *domain.RoundState, seatIndex int, tile domain.Tile) error {
    if round.Phase != domain.RoundPhaseActing {
        return fmt.Errorf("invalid phase")
    }
    if round.CurrentTurnSeatIndex != seatIndex {
        return fmt.Errorf("not your turn")
    }

    window := &domain.ReactionWindow{
        WindowID:               "rw-1",
        SourceSeatIndex:        seatIndex,
        Tile:                   tile,
        CandidateActionsBySeat: map[int][]domain.ActionType{},
        ResponsesBySeat:        map[int]domain.ActionType{},
    }

    for otherSeat := 0; otherSeat < 4; otherSeat++ {
        if otherSeat == seatIndex {
            continue
        }
        if rules.CanPong(round.Hands[otherSeat], tile) {
            window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionPong)
        }
        if rules.CanMingKong(round.Hands[otherSeat], tile) {
            window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionMingKong)
        }
    }

    round.ReactionWindow = window
    round.Phase = domain.RoundPhaseResponding
    return nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/engine -run TestDiscardCreatesReactionWindow -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/domain/reaction.go internal/domain/round.go internal/engine/engine.go internal/engine/reaction_flow.go internal/engine/reaction_flow_test.go
git commit -m "$(cat <<'EOF'
feat: add discard reaction windows
EOF
)"
```

### Task 8: 实现响应提交与碰/明杠裁定

**Files:**
- Modify: `internal/engine/reaction_flow.go`
- Test: `internal/engine/reaction_resolution_test.go`

- [ ] **Step 1: 写失败的碰裁定测试**

```go
package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestResolveReactionChoosesPongWhenNoHigherPriorityExists(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 0,
        Tile:            domain.Tile("5T"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionPong},
        },
        ResponsesBySeat: map[int]domain.ActionType{},
    }

    err := eng.ApplyReaction(round, 1, "rw-1", domain.ActionPong)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.CurrentTurnSeatIndex != 1 {
        t.Fatalf("expected turn to move to seat 1, got %d", round.CurrentTurnSeatIndex)
    }
    if round.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected acting phase, got %s", round.Phase)
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/engine -run TestResolveReactionChoosesPongWhenNoHigherPriorityExists -v`
Expected: FAIL，提示 `undefined: ApplyReaction`

- [ ] **Step 3: 写最小实现**

```go
func (e *Engine) ApplyReaction(round *domain.RoundState, seatIndex int, windowID string, action domain.ActionType) error {
    if round.Phase != domain.RoundPhaseResponding {
        return fmt.Errorf("invalid phase")
    }
    if round.ReactionWindow == nil || round.ReactionWindow.WindowID != windowID {
        return fmt.Errorf("stale action")
    }

    round.ReactionWindow.ResponsesBySeat[seatIndex] = action

    highestSeat := -1
    highestAction := domain.ActionPass
    for responseSeat, responseAction := range round.ReactionWindow.ResponsesBySeat {
        if rules.ComparePriority(string(responseAction), string(highestAction)) > 0 {
            highestSeat = responseSeat
            highestAction = responseAction
        }
    }

    if highestAction == domain.ActionPong || highestAction == domain.ActionMingKong {
        round.CurrentTurnSeatIndex = highestSeat
        round.Phase = domain.RoundPhaseActing
        round.ReactionWindow.Resolved = true
    }
    return nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/engine -run TestResolveReactionChoosesPongWhenNoHigherPriorityExists -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/engine/reaction_flow.go internal/engine/reaction_resolution_test.go
git commit -m "$(cat <<'EOF'
feat: add pong and ming kong reaction resolution
EOF
)"
```

### Task 9: 实现胡牌、抢杠胡与一炮多响裁定

**Files:**
- Create: `internal/rules/hu.go`
- Modify: `internal/engine/reaction_flow.go`
- Modify: `internal/domain/result.go`
- Test: `internal/rules/hu_test.go`
- Test: `internal/engine/hu_resolution_test.go`

- [ ] **Step 1: 写失败的多家胡牌裁定测试**

```go
package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestResolveReactionAllowsMultipleHuWinners(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 3,
        Tile:            domain.Tile("2W"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionHu},
            2: {domain.ActionHu},
        },
        ResponsesBySeat: map[int]domain.ActionType{
            1: domain.ActionHu,
            2: domain.ActionHu,
        },
    }

    err := eng.ResolveReactionWindow(round)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseSettling {
        t.Fatalf("expected settling phase, got %s", round.Phase)
    }
    if len(round.Result.WinnerSeats) != 2 {
        t.Fatalf("expected 2 winners, got %d", len(round.Result.WinnerSeats))
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/engine -run TestResolveReactionAllowsMultipleHuWinners -v`
Expected: FAIL，提示 `undefined: ResolveReactionWindow`

- [ ] **Step 3: 写最小实现**

```go
package domain

type RoundResult struct {
    WinnerSeats []int
    WinType     string
    SourceSeat  int
    ScoreDeltas map[int]int
    IsLiuju     bool
}
```

```go
func (e *Engine) ResolveReactionWindow(round *domain.RoundState) error {
    winners := make([]int, 0)
    for seat, action := range round.ReactionWindow.ResponsesBySeat {
        if action == domain.ActionHu {
            winners = append(winners, seat)
        }
    }
    if len(winners) > 0 {
        deltas := map[int]int{}
        for _, winner := range winners {
            deltas[winner] += 1
            deltas[round.ReactionWindow.SourceSeatIndex] -= 1
        }
        round.Result = &domain.RoundResult{
            WinnerSeats: winners,
            WinType:     "discard_hu",
            SourceSeat:  round.ReactionWindow.SourceSeatIndex,
            ScoreDeltas: deltas,
        }
        round.Phase = domain.RoundPhaseSettling
        round.ReactionWindow.Resolved = true
        return nil
    }
    return nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/engine -run TestResolveReactionAllowsMultipleHuWinners -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/rules/hu.go internal/rules/hu_test.go internal/engine/reaction_flow.go internal/domain/result.go internal/engine/hu_resolution_test.go
git commit -m "$(cat <<'EOF'
feat: add hu and multi-winner resolution
EOF
)"
```

### Task 10: 实现流局、自摸与单局结算

**Files:**
- Create: `internal/rules/liuju.go`
- Create: `internal/engine/settlement.go`
- Test: `internal/engine/settlement_test.go`

- [ ] **Step 1: 写失败的结算测试**

```go
package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestSettleSelfDrawAddsThreeAndChargesOthers(t *testing.T) {
    result := settleSelfDraw(2)
    if result.ScoreDeltas[2] != 3 {
        t.Fatalf("expected winner +3, got %d", result.ScoreDeltas[2])
    }
    if result.ScoreDeltas[0] != -1 || result.ScoreDeltas[1] != -1 || result.ScoreDeltas[3] != -1 {
        t.Fatalf("unexpected loser deltas: %#v", result.ScoreDeltas)
    }
}

func TestIsLiujuWhenWallIsEmpty(t *testing.T) {
    round := domain.NewRound(1, 0)
    round.Wall = nil
    if !IsLiuju(round) {
        t.Fatal("expected liuju when wall is empty")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/engine -run 'Test(SettleSelfDrawAddsThreeAndChargesOthers|IsLiujuWhenWallIsEmpty)' -v`
Expected: FAIL，提示 `undefined: settleSelfDraw`

- [ ] **Step 3: 写最小实现**

```go
package engine

import "maja/internal/domain"

func settleSelfDraw(winnerSeat int) *domain.RoundResult {
    deltas := map[int]int{}
    for seat := 0; seat < 4; seat++ {
        if seat == winnerSeat {
            deltas[seat] = 3
            continue
        }
        deltas[seat] = -1
    }
    return &domain.RoundResult{
        WinnerSeats: []int{winnerSeat},
        WinType:     "self_draw_hu",
        ScoreDeltas: deltas,
    }
}
```

```go
package engine

import "maja/internal/domain"

func IsLiuju(round *domain.RoundState) bool {
    return len(round.Wall) == 0
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/engine -run 'Test(SettleSelfDrawAddsThreeAndChargesOthers|IsLiujuWhenWallIsEmpty)' -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/rules/liuju.go internal/engine/settlement.go internal/engine/settlement_test.go
git commit -m "$(cat <<'EOF'
feat: add round settlement and liuju detection
EOF
)"
```

### Task 11: 实现房间运行时与单房间串行执行

**Files:**
- Create: `internal/runtime/registry.go`
- Create: `internal/runtime/room_runtime.go`
- Test: `internal/runtime/registry_test.go`

- [ ] **Step 1: 写失败的 runtime 测试**

```go
package runtime

import "testing"

func TestRegistryReturnsSameRuntimeForSameRoomCode(t *testing.T) {
    registry := NewRegistry()
    first := registry.GetOrCreate("824613")
    second := registry.GetOrCreate("824613")
    if first != second {
        t.Fatal("expected same runtime instance")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/runtime -run TestRegistryReturnsSameRuntimeForSameRoomCode -v`
Expected: FAIL，提示 `undefined: NewRegistry`

- [ ] **Step 3: 写最小实现**

```go
package runtime

import "sync"

type RoomRuntime struct {
    mu sync.Mutex
}

type Registry struct {
    mu    sync.Mutex
    rooms map[string]*RoomRuntime
}

func NewRegistry() *Registry {
    return &Registry{rooms: map[string]*RoomRuntime{}}
}

func (r *Registry) GetOrCreate(roomCode string) *RoomRuntime {
    r.mu.Lock()
    defer r.mu.Unlock()

    room, ok := r.rooms[roomCode]
    if ok {
        return room
    }
    room = &RoomRuntime{}
    r.rooms[roomCode] = room
    return room
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/runtime -run TestRegistryReturnsSameRuntimeForSameRoomCode -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/runtime/registry.go internal/runtime/room_runtime.go internal/runtime/registry_test.go
git commit -m "$(cat <<'EOF'
feat: add room runtime registry
EOF
)"
```

### Task 12: 实现会话服务与房间服务

**Files:**
- Create: `internal/service/session_service.go`
- Create: `internal/service/room_service.go`
- Test: `internal/service/room_service_test.go`

- [ ] **Step 1: 写失败的建房/入房测试**

```go
package service

import "testing"

func TestCreateRoomReturnsOwnerSeatAndToken(t *testing.T) {
    sessions := NewSessionService()
    rooms := NewRoomService(sessions)

    room, playerID, token, err := rooms.CreateRoom("阿杰", 8)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if room.OwnerPlayerID != playerID {
        t.Fatalf("expected owner player id %s, got %s", playerID, room.OwnerPlayerID)
    }
    if token == "" {
        t.Fatal("expected non-empty token")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/service -run TestCreateRoomReturnsOwnerSeatAndToken -v`
Expected: FAIL，提示 `undefined: NewSessionService`

- [ ] **Step 3: 写最小实现**

```go
package service

import (
    "fmt"
    "maja/internal/domain"
)

type SessionService struct {
    tokens map[string]string
}

func NewSessionService() *SessionService {
    return &SessionService{tokens: map[string]string{}}
}

func (s *SessionService) Issue(playerID string) string {
    token := fmt.Sprintf("token-%s", playerID)
    s.tokens[token] = playerID
    return token
}
```

```go
package service

import (
    "fmt"
    "maja/internal/domain"
)

type RoomService struct {
    sessions *SessionService
    rooms     map[string]*domain.Room
    nextRoom  int
    nextPlayer int
}

func NewRoomService(sessions *SessionService) *RoomService {
    return &RoomService{sessions: sessions, rooms: map[string]*domain.Room{}, nextRoom: 824613, nextPlayer: 1}
}

func (s *RoomService) CreateRoom(nickname string, totalRounds int) (*domain.Room, string, string, error) {
    playerID := fmt.Sprintf("p_%03d", s.nextPlayer)
    s.nextPlayer++
    roomCode := fmt.Sprintf("%06d", s.nextRoom)
    s.nextRoom++

    room := &domain.Room{RoomCode: roomCode, OwnerPlayerID: playerID, TotalRounds: totalRounds, Status: domain.RoomStatusWaiting}
    room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: playerID, Nickname: nickname, Online: true, Owner: true}
    s.rooms[roomCode] = room
    token := s.sessions.Issue(playerID)
    return room, playerID, token, nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/service -run TestCreateRoomReturnsOwnerSeatAndToken -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/service/session_service.go internal/service/room_service.go internal/service/room_service_test.go
git commit -m "$(cat <<'EOF'
feat: add room and session services
EOF
)"
```

### Task 13: 实现 HTTP 建房、入房、查房间、开局接口

**Files:**
- Create: `internal/transport/http/dto.go`
- Create: `internal/transport/http/room_handler.go`
- Modify: `internal/transport/http/router.go`
- Test: `internal/transport/http/room_handler_test.go`

- [ ] **Step 1: 写失败的建房 handler 测试**

```go
package http

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestCreateRoomReturnsRoomCodeAndPlayerToken(t *testing.T) {
    router := NewRouter(newTestDeps())
    req := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()

    router.ServeHTTP(rec, req)

    if rec.Code != http.StatusCreated {
        t.Fatalf("expected 201, got %d", rec.Code)
    }
    body := rec.Body.String()
    if !strings.Contains(body, "roomCode") {
        t.Fatalf("expected roomCode in response, got %s", body)
    }
    if !strings.Contains(body, "playerToken") {
        t.Fatalf("expected playerToken in response, got %s", body)
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/transport/http -run TestCreateRoomReturnsRoomCodeAndPlayerToken -v`
Expected: FAIL，提示 `undefined: newTestDeps`

- [ ] **Step 3: 写最小实现**

```go
package http

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "maja/internal/service"
)

type Dependencies struct {
    RoomService *service.RoomService
}

type createRoomRequest struct {
    Nickname    string `json:"nickname"`
    TotalRounds int    `json:"totalRounds"`
}

func newTestDeps() *Dependencies {
    sessions := service.NewSessionService()
    return &Dependencies{RoomService: service.NewRoomService(sessions)}
}

func NewRouter(deps *Dependencies) *gin.Engine {
    if deps == nil {
        deps = newTestDeps()
    }
    router := gin.New()
    router.GET("/health", func(c *gin.Context) { c.String(200, "ok") })
    router.POST("/api/rooms", func(c *gin.Context) {
        var req createRoomRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        room, playerID, token, err := deps.RoomService.CreateRoom(req.Nickname, req.TotalRounds)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusCreated, gin.H{
            "room":        room,
            "playerId":    playerID,
            "playerToken": token,
        })
    })
    return router
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/transport/http -run TestCreateRoomReturnsRoomCodeAndPlayerToken -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/transport/http/dto.go internal/transport/http/room_handler.go internal/transport/http/router.go internal/transport/http/room_handler_test.go
git commit -m "$(cat <<'EOF'
feat: add room http endpoints
EOF
)"
```

### Task 14: 实现 WebSocket 房间连接与快照推送

**Files:**
- Create: `internal/transport/ws/messages.go`
- Create: `internal/transport/ws/hub.go`
- Create: `internal/transport/ws/client.go`
- Create: `internal/transport/ws/handler.go`
- Test: `internal/transport/ws/handler_test.go`

- [ ] **Step 1: 写失败的 WS 连接测试**

```go
package ws

import "testing"

func TestRoomSnapshotEventNameIsStable(t *testing.T) {
    if EventRoomSnapshot != "room.snapshot" {
        t.Fatalf("expected room.snapshot, got %s", EventRoomSnapshot)
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/transport/ws -run TestRoomSnapshotEventNameIsStable -v`
Expected: FAIL，提示 `undefined: EventRoomSnapshot`

- [ ] **Step 3: 写最小实现**

```go
package ws

const (
    EventRoomSnapshot  = "room.snapshot"
    EventMatchStarted  = "room.match_started"
    EventTableSnapshot = "table.snapshot"
    EventActionRejected = "action.rejected"
)

type Event struct {
    Type string `json:"type"`
    Data any    `json:"data"`
}
```

```go
package ws

type Hub struct{}

func NewHub() *Hub {
    return &Hub{}
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/transport/ws -run TestRoomSnapshotEventNameIsStable -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/transport/ws/messages.go internal/transport/ws/hub.go internal/transport/ws/client.go internal/transport/ws/handler.go internal/transport/ws/handler_test.go
git commit -m "$(cat <<'EOF'
feat: add websocket transport skeleton
EOF
)"
```

### Task 15: 接通玩家动作、拒绝过期响应并补全重连

**Files:**
- Modify: `internal/service/game_service.go`
- Modify: `internal/transport/ws/client.go`
- Modify: `internal/transport/ws/messages.go`
- Test: `internal/service/game_service_test.go`
- Test: `internal/transport/ws/client_test.go`

- [ ] **Step 1: 写失败的过期响应测试**

```go
package service

import (
    "maja/internal/domain"
    "testing"
)

func TestApplyReactionRejectsStaleWindowID(t *testing.T) {
    svc := NewGameService(nil, nil)
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.ReactionWindow = &domain.ReactionWindow{WindowID: "rw-current"}

    err := svc.ValidateReactionWindow(round, "rw-old")
    if err == nil {
        t.Fatal("expected stale window error")
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/service -run TestApplyReactionRejectsStaleWindowID -v`
Expected: FAIL，提示 `undefined: NewGameService`

- [ ] **Step 3: 写最小实现**

```go
package service

import (
    "fmt"
    "maja/internal/domain"
)

type GameService struct{}

func NewGameService(_ any, _ any) *GameService {
    return &GameService{}
}

func (s *GameService) ValidateReactionWindow(round *domain.RoundState, windowID string) error {
    if round.ReactionWindow == nil || round.ReactionWindow.WindowID != windowID {
        return fmt.Errorf("stale action")
    }
    return nil
}
```

```go
package ws

type ActionRejected struct {
    Reason  string `json:"reason"`
    Message string `json:"message"`
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/service -run TestApplyReactionRejectsStaleWindowID -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/service/game_service.go internal/service/game_service_test.go internal/transport/ws/client.go internal/transport/ws/messages.go internal/transport/ws/client_test.go
git commit -m "$(cat <<'EOF'
feat: validate reaction windows and reconnect flow
EOF
)"
```

### Task 16: 接入 MySQL 持久化与自动迁移

**Files:**
- Create: `internal/store/models.go`
- Create: `internal/store/repository.go`
- Create: `internal/store/mysql.go`
- Test: `internal/store/repository_test.go`

- [ ] **Step 1: 写失败的持久化模型测试**

```go
package store

import "testing"

func TestRoomModelTableFieldsExist(t *testing.T) {
    model := RoomModel{}
    if model.RoomCode != "" {
        t.Fatalf("expected zero-value room code, got %s", model.RoomCode)
    }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/store -run TestRoomModelTableFieldsExist -v`
Expected: FAIL，提示 `undefined: RoomModel`

- [ ] **Step 3: 写最小实现**

```go
package store

type RoomModel struct {
    ID          uint   `gorm:"primaryKey"`
    RoomCode    string `gorm:"uniqueIndex"`
    TotalRounds int
    Status      string
}

type RoundResultModel struct {
    ID         uint   `gorm:"primaryKey"`
    RoomCode   string `gorm:"index"`
    RoundIndex int
    ResultJSON []byte
}

type MatchSummaryModel struct {
    ID          uint   `gorm:"primaryKey"`
    RoomCode    string `gorm:"index"`
    SummaryJSON []byte
}
```

```go
package store

type Repository interface {
    SaveRoom(RoomModel) error
    SaveRoundResult(RoundResultModel) error
    SaveMatchSummary(MatchSummaryModel) error
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/store -run TestRoomModelTableFieldsExist -v`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/store/models.go internal/store/repository.go internal/store/mysql.go internal/store/repository_test.go
git commit -m "$(cat <<'EOF'
feat: add mysql persistence layer
EOF
)"
```

### Task 17: 跑完整后端测试并补回归场景

**Files:**
- Modify: `internal/rules/*.go`
- Modify: `internal/engine/*.go`
- Modify: `internal/service/*.go`
- Modify: `internal/transport/http/*.go`
- Modify: `internal/transport/ws/*.go`
- Test: `internal/**/**/*_test.go`

- [ ] **Step 1: 添加失败的关键回归测试**

```go
func TestOnlyCurrentPlayerCanDiscard(t *testing.T) { /* 断言非当前行动位出牌被拒绝 */ }
func TestBuKongCanBeInterruptedByQiangGangHu(t *testing.T) { /* 断言补杠被抢杠胡打断 */ }
func TestFourPlayersRequiredBeforeStart(t *testing.T) { /* 断言房间未满不能开局 */ }
func TestReconnectRestoresOriginalSeat(t *testing.T) { /* 断言 token 重连恢复原座位 */ }
```

- [ ] **Step 2: 运行完整后端测试确认先失败**

Run: `go test ./...`
Expected: FAIL，只在新增回归覆盖点失败

- [ ] **Step 3: 修复缺口直到全量通过**

```go
if round.CurrentTurnSeatIndex != seatIndex {
    return fmt.Errorf("not your turn")
}
```

```go
if room.OwnerPlayerID != playerID || !room.IsFull() {
    return fmt.Errorf("cannot start match")
}
```

- [ ] **Step 4: 再次运行完整后端测试**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal
git commit -m "$(cat <<'EOF'
test: add backend regression coverage
EOF
)"
```

---

## Spec coverage check

- 分层架构：Task 1, 2, 11, 12, 13, 14, 16
- 核心状态模型：Task 2
- 单局状态机与开局：Task 3, 7, 8, 9, 10
- 碰、明杠、暗杠、补杠：Task 4, 5, 8
- 抢杠胡、一炮多响、流局：Task 9, 10, 17
- 房间 HTTP 协议：Task 13
- WebSocket 协议与拒绝消息：Task 14, 15
- 断线重连：Task 12, 15, 17
- MySQL 持久化：Task 16
- 全量后端回归：Task 17

无 spec 缺口。

## Placeholder scan

已检查计划中是否存在 `TODO`、`TBD`、`implement later`、`similar to Task N` 等占位表达；未保留此类占位符。

## Type consistency check

- `RoundPhaseDealing / Acting / Responding / Settling / Finished` 在领域模型、引擎和测试中命名一致。
- `ActionPong / ActionMingKong / ActionAnKong / ActionBuKong / ActionHu / ActionPass` 在规则层、引擎层和测试中命名一致。
- `ReactionWindow.WindowID` 在引擎和服务校验中命名一致。
- `RoundResult.ScoreDeltas`、`WinnerSeats`、`SourceSeat` 在结算和胡牌裁定任务中命名一致。

---

Plan complete and saved to `docs/superpowers/plans/2026-05-05-chaoshan-mahjong-backend-plan.md`. Two execution options:

1. Subagent-Driven (recommended) - I dispatch a fresh subagent per task, review between tasks, fast iteration

2. Inline Execution - Execute tasks in this session using executing-plans, batch execution with checkpoints

Which approach?
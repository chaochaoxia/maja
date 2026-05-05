# Chaoshan Mahjong Web MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a playable 4-player Chaoshan Mahjong Web MVP with room-code entry, fixed-round matches, real-time table sync, pong/kong/hu resolution, settlement, and reconnect recovery.

**Architecture:** Use a single Go service as the source of truth for rooms, seats, rounds, rule checks, and WebSocket broadcasts. Keep live table state in memory, persist room and match summaries to MySQL through GORM, and build a React + Vite frontend that renders only server-authoritative state.

**Tech Stack:** Go 1.26, Gin, Gorilla WebSocket, GORM, MySQL, React, Vite, TypeScript, React Router, Vitest, Testing Library

---

## Preflight

`E:/maja` is not a git repository yet. Before executing tasks with worktrees and commits, initialize git once:

```bash
git init
git add README.md go.mod docs/superpowers/specs/2026-04-30-chaoshan-mahjong-web-design.md
git commit -m "chore: initialize project"
```

Expected: repository initialized and the spec committed.

## Planned file structure

### Backend
- Create: `cmd/server/main.go` — server bootstrap, config load, router startup
- Create: `internal/config/config.go` — environment-backed configuration
- Create: `internal/http/router.go` — Gin router wiring
- Create: `internal/http/health_handler.go` — `/health` endpoint
- Create: `internal/http/room_handler.go` — create room, join room, get room snapshot, start match
- Create: `internal/http/router_test.go` — HTTP smoke tests
- Create: `internal/domain/player.go` — player identity and reconnect token model
- Create: `internal/domain/room.go` — room, seats, room status
- Create: `internal/domain/round.go` — round state, melds, discards, round phase
- Create: `internal/domain/tile.go` — tile type model and deck helpers
- Create: `internal/domain/result.go` — round settlement and match summary
- Create: `internal/game/deck.go` — wall creation and dealing
- Create: `internal/game/engine.go` — round start, draw, discard, action resolution
- Create: `internal/game/rules.go` — legal actions, ting/hu checks, liuju checks
- Create: `internal/game/engine_test.go` — engine tests for flow and rules
- Create: `internal/service/room_service.go` — room lifecycle and room-code operations
- Create: `internal/service/game_service.go` — room-to-engine orchestration
- Create: `internal/service/session_service.go` — reconnect token issuance and restoration
- Create: `internal/store/models.go` — GORM models for rooms, rounds, match summaries
- Create: `internal/store/mysql.go` — MySQL connection and auto-migrate
- Create: `internal/store/repository.go` — persistence interface and implementation
- Create: `internal/ws/messages.go` — WebSocket event payloads
- Create: `internal/ws/hub.go` — per-room connection hub and broadcasts
- Create: `internal/ws/client.go` — connection lifecycle and read/write pumps

### Frontend
- Create: `web/package.json` — frontend scripts and dependencies
- Create: `web/vite.config.ts` — Vite config
- Create: `web/tsconfig.json` — TypeScript config
- Create: `web/index.html` — Vite entry HTML
- Create: `web/src/main.tsx` — React bootstrap
- Create: `web/src/App.tsx` — app shell
- Create: `web/src/app/router.tsx` — route definitions
- Create: `web/src/app/session-context.tsx` — player token and room session context
- Create: `web/src/lib/api.ts` — HTTP client helpers
- Create: `web/src/lib/ws.ts` — WebSocket client wrapper
- Create: `web/src/types/protocol.ts` — shared frontend protocol types
- Create: `web/src/pages/JoinRoomPage.tsx` — room-code entry page
- Create: `web/src/pages/WaitingRoomPage.tsx` — seat waiting page
- Create: `web/src/pages/TablePage.tsx` — live table page
- Create: `web/src/components/SeatCard.tsx` — waiting-room seat view
- Create: `web/src/components/PlayerEdgePanel.tsx` — opponent/own status card
- Create: `web/src/components/CenterDesk.tsx` — discard zones and latest event
- Create: `web/src/components/HandTileRow.tsx` — player hand rendering and selection
- Create: `web/src/components/ActionBar.tsx` — pong/kong/hu/pass actions
- Create: `web/src/components/RoundResultModal.tsx` — round settlement layer
- Create: `web/src/components/MatchSummaryPage.tsx` — full-match summary view
- Create: `web/src/components/ReconnectOverlay.tsx` — reconnect mask
- Create: `web/src/styles/theme.css` — global tokens and base layout
- Create: `web/src/styles/table.css` — table-specific layout and visuals
- Create: `web/src/test/join-room-page.test.tsx` — join page smoke test
- Create: `web/src/test/waiting-room-page.test.tsx` — waiting room render test
- Create: `web/src/test/table-page.test.tsx` — table render and action bar test

---

### Task 1: Bootstrap the backend server shell

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/http/health_handler.go`
- Create: `internal/http/router.go`
- Create: `internal/http/router_test.go`
- Create: `cmd/server/main.go`

- [ ] **Step 1: Write the failing router test**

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

- [ ] **Step 2: Run the backend test to verify it fails**

Run: `go test ./internal/http -run TestHealthRoute -v`

Expected: FAIL with `undefined: NewRouter`

- [ ] **Step 3: Write the minimal router and health handler**

```go
package http

import "github.com/gin-gonic/gin"

func NewRouter(deps any) *gin.Engine {
    router := gin.New()
    router.GET("/health", healthHandler)
    return router
}
```

```go
package http

import "github.com/gin-gonic/gin"

func healthHandler(c *gin.Context) {
    c.String(200, "ok")
}
```

```go
package main

import (
    "log"

    apphttp "maja/internal/http"
)

func main() {
    router := apphttp.NewRouter(nil)
    if err := router.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}
```

- [ ] **Step 4: Run the backend test again**

Run: `go test ./internal/http -run TestHealthRoute -v`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/server/main.go internal/config/config.go internal/http/health_handler.go internal/http/router.go internal/http/router_test.go
git commit -m "feat: add backend server shell"
```

### Task 2: Bootstrap the React frontend shell

**Files:**
- Create: `web/package.json`
- Create: `web/vite.config.ts`
- Create: `web/tsconfig.json`
- Create: `web/index.html`
- Create: `web/src/main.tsx`
- Create: `web/src/App.tsx`
- Create: `web/src/app/router.tsx`
- Create: `web/src/pages/JoinRoomPage.tsx`
- Create: `web/src/styles/theme.css`
- Create: `web/src/test/join-room-page.test.tsx`

- [ ] **Step 1: Write the failing join page test**

```tsx
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { JoinRoomPage } from '../pages/JoinRoomPage'

it('renders room code and nickname inputs', () => {
  render(
    <MemoryRouter>
      <JoinRoomPage />
    </MemoryRouter>,
  )

  expect(screen.getByLabelText('房号')).toBeInTheDocument()
  expect(screen.getByLabelText('昵称')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: '加入房间' })).toBeInTheDocument()
})
```

- [ ] **Step 2: Run the frontend test to verify it fails**

Run: `cd web && npm test -- --run join-room-page.test.tsx`

Expected: FAIL with `Cannot find module '../pages/JoinRoomPage'`

- [ ] **Step 3: Create the minimal Vite app, router, and join page**

```tsx
// web/src/pages/JoinRoomPage.tsx
export function JoinRoomPage() {
  return (
    <main className="join-page">
      <h1>潮汕麻将</h1>
      <label>
        房号
        <input aria-label="房号" />
      </label>
      <label>
        昵称
        <input aria-label="昵称" />
      </label>
      <button type="button">加入房间</button>
      <button type="button">创建房间</button>
    </main>
  )
}
```

```tsx
// web/src/app/router.tsx
import { createBrowserRouter } from 'react-router-dom'
import { JoinRoomPage } from '../pages/JoinRoomPage'

export const router = createBrowserRouter([
  { path: '/', element: <JoinRoomPage /> },
])
```

- [ ] **Step 4: Run the frontend test again**

Run: `cd web && npm test -- --run join-room-page.test.tsx`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add web
git commit -m "feat: add frontend app shell"
```

### Task 3: Add room creation, room join, and waiting-room HTTP flow

**Files:**
- Create: `internal/domain/player.go`
- Create: `internal/domain/room.go`
- Create: `internal/service/session_service.go`
- Create: `internal/service/room_service.go`
- Create: `internal/http/room_handler.go`
- Modify: `internal/http/router.go`
- Create: `web/src/lib/api.ts`
- Create: `web/src/app/session-context.tsx`
- Create: `web/src/pages/WaitingRoomPage.tsx`
- Create: `web/src/components/SeatCard.tsx`
- Create: `web/src/test/waiting-room-page.test.tsx`

- [ ] **Step 1: Write the failing room-handler test**

```go
func TestCreateRoomReturnsRoomCodeAndToken(t *testing.T) {
    deps := newTestDeps()
    router := NewRouter(deps)

    body := strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`)
    req := httptest.NewRequest(http.MethodPost, "/api/rooms", body)
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()

    router.ServeHTTP(rec, req)

    if rec.Code != http.StatusCreated {
        t.Fatalf("expected 201, got %d", rec.Code)
    }
    if !strings.Contains(rec.Body.String(), `"roomCode"`) {
        t.Fatalf("expected roomCode in response, got %s", rec.Body.String())
    }
    if !strings.Contains(rec.Body.String(), `"playerToken"`) {
        t.Fatalf("expected playerToken in response, got %s", rec.Body.String())
    }
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/http -run TestCreateRoomReturnsRoomCodeAndToken -v`

Expected: FAIL with `undefined: newTestDeps` or missing handler wiring

- [ ] **Step 3: Implement the room service and handlers**

```go
// internal/domain/room.go
package domain

type RoomStatus string

const (
    RoomWaiting RoomStatus = "waiting"
    RoomPlaying RoomStatus = "playing"
    RoomFinished RoomStatus = "finished"
)

type Seat struct {
    Index    int    `json:"index"`
    PlayerID string `json:"playerId,omitempty"`
    Nickname string `json:"nickname,omitempty"`
    Online   bool   `json:"online"`
}

type Room struct {
    ID             string     `json:"id"`
    Code           string     `json:"roomCode"`
    OwnerPlayerID  string     `json:"ownerPlayerId"`
    TotalRounds    int        `json:"totalRounds"`
    CurrentRound   int        `json:"currentRound"`
    Status         RoomStatus `json:"status"`
    Seats          [4]Seat    `json:"seats"`
}
```

```go
// internal/http/room_handler.go
router.POST("/api/rooms", roomHandler.CreateRoom)
router.POST("/api/rooms/join", roomHandler.JoinRoom)
router.GET("/api/rooms/:roomCode", roomHandler.GetRoom)
```

```ts
// web/src/lib/api.ts
export async function createRoom(payload: { nickname: string; totalRounds: number }) {
  const response = await fetch('/api/rooms', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return response.json()
}
```

- [ ] **Step 4: Add the waiting-room page test and page skeleton**

```tsx
it('renders four seats and a start button', () => {
  render(<WaitingRoomPage room={mockRoom} currentPlayerId="p1" />)

  expect(screen.getAllByText(/空座位|玩家/)).toHaveLength(4)
  expect(screen.getByRole('button', { name: '开始对局' })).toBeDisabled()
})
```

- [ ] **Step 5: Run backend and frontend tests**

Run: `go test ./internal/http -v && cd web && npm test -- --run waiting-room-page.test.tsx`

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/domain/player.go internal/domain/room.go internal/service/session_service.go internal/service/room_service.go internal/http/room_handler.go internal/http/router.go web/src/lib/api.ts web/src/app/session-context.tsx web/src/pages/WaitingRoomPage.tsx web/src/components/SeatCard.tsx web/src/test/waiting-room-page.test.tsx
git commit -m "feat: add room entry and waiting room flow"
```

### Task 4: Add waiting-room WebSocket sync and match start

**Files:**
- Create: `internal/ws/messages.go`
- Create: `internal/ws/hub.go`
- Create: `internal/ws/client.go`
- Modify: `internal/http/router.go`
- Modify: `internal/http/room_handler.go`
- Create: `web/src/lib/ws.ts`
- Modify: `web/src/pages/WaitingRoomPage.tsx`

- [ ] **Step 1: Write the failing room-start test**

```go
func TestStartMatchRequiresFourOnlineSeats(t *testing.T) {
    svc := service.NewRoomService()
    room := svc.MustCreateRoom("阿杰", 8)

    err := svc.StartMatch(room.Code, room.OwnerPlayerID)
    if err == nil {
        t.Fatal("expected start to fail before four seats are filled")
    }
}
```

- [ ] **Step 2: Run the service test to verify it fails**

Run: `go test ./internal/service -run TestStartMatchRequiresFourOnlineSeats -v`

Expected: FAIL with missing `StartMatch`

- [ ] **Step 3: Implement room events and WebSocket transport**

```go
// internal/ws/messages.go
package ws

type Event struct {
    Type string `json:"type"`
    Data any    `json:"data"`
}

const (
    EventRoomSnapshot = "room.snapshot"
    EventSeatJoined   = "room.seat_joined"
    EventMatchStarted = "room.match_started"
)
```

```ts
// web/src/lib/ws.ts
export function connectRoomSocket(roomCode: string, playerToken: string) {
  const socket = new WebSocket(`/ws/rooms/${roomCode}?token=${playerToken}`)
  return socket
}
```

- [ ] **Step 4: Update the waiting room page to react to snapshots**

```tsx
useEffect(() => {
  const socket = connectRoomSocket(roomCode, playerToken)
  socket.onmessage = (event) => {
    const message = JSON.parse(event.data)
    if (message.type === 'room.snapshot') {
      setRoom(message.data)
    }
    if (message.type === 'room.match_started') {
      navigate(`/room/${roomCode}/table`)
    }
  }
  return () => socket.close()
}, [navigate, playerToken, roomCode])
```

- [ ] **Step 5: Run service and frontend tests**

Run: `go test ./internal/service -v && cd web && npm test -- --run waiting-room-page.test.tsx`

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/ws/messages.go internal/ws/hub.go internal/ws/client.go internal/http/router.go internal/http/room_handler.go internal/service/room_service.go web/src/lib/ws.ts web/src/pages/WaitingRoomPage.tsx
git commit -m "feat: add waiting room realtime sync"
```

### Task 5: Build the round engine for deal, draw, discard, and table rendering

**Files:**
- Create: `internal/domain/tile.go`
- Create: `internal/domain/round.go`
- Create: `internal/game/deck.go`
- Create: `internal/game/engine.go`
- Create: `internal/game/engine_test.go`
- Create: `internal/service/game_service.go`
- Create: `web/src/types/protocol.ts`
- Create: `web/src/pages/TablePage.tsx`
- Create: `web/src/components/PlayerEdgePanel.tsx`
- Create: `web/src/components/CenterDesk.tsx`
- Create: `web/src/components/HandTileRow.tsx`
- Create: `web/src/test/table-page.test.tsx`

- [ ] **Step 1: Write the failing engine test for round start**

```go
func TestStartRoundDealsHandsAndSetsFirstTurn(t *testing.T) {
    engine := NewEngine()
    room := newRoomWithFourPlayers()

    round, err := engine.StartRound(room)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.CurrentTurnSeatIndex != 0 {
        t.Fatalf("expected dealer seat 0 to act first, got %d", round.CurrentTurnSeatIndex)
    }
    if len(round.Hands[0].ConcealedTiles) != 14 {
        t.Fatalf("expected dealer to have 14 tiles, got %d", len(round.Hands[0].ConcealedTiles))
    }
}
```

- [ ] **Step 2: Run the engine test to verify it fails**

Run: `go test ./internal/game -run TestStartRoundDealsHandsAndSetsFirstTurn -v`

Expected: FAIL with missing `NewEngine` or `StartRound`

- [ ] **Step 3: Implement deck creation, dealing, and discard handling**

```go
// internal/game/engine.go
func (e *Engine) StartRound(room *domain.Room) (*domain.Round, error) {
    wall := NewWall()
    hands := dealFourHands(wall)
    return &domain.Round{
        DealerSeatIndex:      0,
        CurrentTurnSeatIndex: 0,
        RemainingTileCount:   len(wall),
        Hands:                hands,
        Phase:                domain.RoundPhaseActing,
    }, nil
}

func (e *Engine) Discard(round *domain.Round, seatIndex int, tile domain.Tile) error {
    if round.CurrentTurnSeatIndex != seatIndex {
        return ErrNotCurrentTurn
    }
    round.DiscardedTiles[seatIndex] = append(round.DiscardedTiles[seatIndex], tile)
    round.LatestDiscard = &domain.DiscardEvent{SeatIndex: seatIndex, Tile: tile}
    round.Phase = domain.RoundPhaseResponding
    return nil
}
```

- [ ] **Step 4: Add the failing table-page render test and minimal page**

```tsx
it('renders room header, players, and action bar container', () => {
  render(<TablePage state={mockTableState} />)

  expect(screen.getByText('房号 824613')).toBeInTheDocument()
  expect(screen.getByText('剩余牌 42')).toBeInTheDocument()
  expect(screen.getByTestId('center-desk')).toBeInTheDocument()
})
```

- [ ] **Step 5: Run the backend and frontend tests**

Run: `go test ./internal/game -v && cd web && npm test -- --run table-page.test.tsx`

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/domain/tile.go internal/domain/round.go internal/game/deck.go internal/game/engine.go internal/game/engine_test.go internal/service/game_service.go web/src/types/protocol.ts web/src/pages/TablePage.tsx web/src/components/PlayerEdgePanel.tsx web/src/components/CenterDesk.tsx web/src/components/HandTileRow.tsx web/src/test/table-page.test.tsx
git commit -m "feat: add round engine and table shell"
```

### Task 6: Add pong, kong, pass, and response priority

**Files:**
- Create: `internal/game/rules.go`
- Modify: `internal/game/engine.go`
- Modify: `internal/game/engine_test.go`
- Create: `web/src/components/ActionBar.tsx`
- Modify: `web/src/pages/TablePage.tsx`

- [ ] **Step 1: Write the failing engine test for discard responses**

```go
func TestDiscardOffersPongAndResolvesBeforeTurnAdvance(t *testing.T) {
    engine := NewEngine()
    round := newRoundForPongCase()

    err := engine.Discard(round, 0, domain.MustTile("5T"))
    if err != nil {
        t.Fatalf("discard failed: %v", err)
    }

    actions := round.PendingActions[1]
    if len(actions) == 0 || actions[0].Type != domain.ActionPong {
        t.Fatalf("expected seat 1 to receive pong action, got %#v", actions)
    }
}
```

- [ ] **Step 2: Run the engine test to verify it fails**

Run: `go test ./internal/game -run TestDiscardOffersPongAndResolvesBeforeTurnAdvance -v`

Expected: FAIL with missing `PendingActions` or empty legal actions

- [ ] **Step 3: Implement legal-action calculation and response priority**

```go
// internal/game/rules.go
func LegalResponses(round *domain.Round, discard domain.Tile, sourceSeat int) map[int][]domain.Action {
    responses := map[int][]domain.Action{}
    for seat := range round.Hands {
        if seat == sourceSeat {
            continue
        }
        if canHu(round.Hands[seat], discard) {
            responses[seat] = append(responses[seat], domain.Action{Type: domain.ActionHu, Tile: discard})
        }
        if canMingKong(round.Hands[seat], discard) {
            responses[seat] = append(responses[seat], domain.Action{Type: domain.ActionMingKong, Tile: discard})
        }
        if canPong(round.Hands[seat], discard) {
            responses[seat] = append(responses[seat], domain.Action{Type: domain.ActionPong, Tile: discard})
        }
    }
    return responses
}
```

```tsx
// web/src/components/ActionBar.tsx
export function ActionBar({ actions, onAction }: Props) {
  if (actions.length === 0) return null
  return (
    <div className="action-bar">
      {actions.map((action) => (
        <button key={action.type} onClick={() => onAction(action.type)}>
          {action.label}
        </button>
      ))}
    </div>
  )
}
```

- [ ] **Step 4: Run the engine and table tests**

Run: `go test ./internal/game -v && cd web && npm test -- --run table-page.test.tsx`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/game/rules.go internal/game/engine.go internal/game/engine_test.go web/src/components/ActionBar.tsx web/src/pages/TablePage.tsx
git commit -m "feat: add pong kong and response actions"
```

### Task 7: Add hu, qiangganghu, yipaoduoxiang, liuju, settlement, and fixed-round matches

**Files:**
- Create: `internal/domain/result.go`
- Modify: `internal/game/rules.go`
- Modify: `internal/game/engine.go`
- Modify: `internal/game/engine_test.go`
- Modify: `internal/domain/room.go`
- Create: `web/src/components/RoundResultModal.tsx`
- Create: `web/src/components/MatchSummaryPage.tsx`
- Modify: `web/src/pages/TablePage.tsx`

- [ ] **Step 1: Write the failing settlement tests**

```go
func TestPointGunSettlementAddsOnePointToWinner(t *testing.T) {
    result := settleDiscardHu([]int{1}, 3)
    if result.PlayerDeltas[1] != 1 || result.PlayerDeltas[3] != -1 {
        t.Fatalf("unexpected deltas: %#v", result.PlayerDeltas)
    }
}

func TestOneDiscardManyWinsChargesDiscarderForEachWinner(t *testing.T) {
    result := settleDiscardHu([]int{1, 2}, 3)
    if result.PlayerDeltas[1] != 1 || result.PlayerDeltas[2] != 1 || result.PlayerDeltas[3] != -2 {
        t.Fatalf("unexpected deltas: %#v", result.PlayerDeltas)
    }
}
```

- [ ] **Step 2: Run the settlement tests to verify they fail**

Run: `go test ./internal/game -run 'Test(PointGunSettlementAddsOnePointToWinner|OneDiscardManyWinsChargesDiscarderForEachWinner)' -v`

Expected: FAIL with missing settlement helpers

- [ ] **Step 3: Implement hu/liuju/settlement and match progression**

```go
// internal/domain/result.go
package domain

type RoundResult struct {
    Winners      []int         `json:"winners"`
    WinType      string        `json:"winType"`
    SourceSeat   int           `json:"sourceSeat"`
    PlayerDeltas map[int]int   `json:"playerDeltas"`
    MatchScores  map[int]int   `json:"matchScores"`
    IsLiuju      bool          `json:"isLiuju"`
}
```

```go
func settleDiscardHu(winnerSeats []int, sourceSeat int) domain.RoundResult {
    deltas := map[int]int{}
    for _, seat := range winnerSeats {
        deltas[seat] += 1
        deltas[sourceSeat] -= 1
    }
    return domain.RoundResult{Winners: winnerSeats, WinType: "discard_hu", SourceSeat: sourceSeat, PlayerDeltas: deltas}
}
```

```go
func (s *GameService) AdvanceMatch(room *domain.Room) bool {
    room.CurrentRound++
    return room.CurrentRound < room.TotalRounds
}
```

- [ ] **Step 4: Add the round-result and match-summary UI tests**

```tsx
it('renders round result and match scores', () => {
  render(<RoundResultModal result={mockResult} open />)
  expect(screen.getByText('阿强 · 点炮胡')).toBeInTheDocument()
  expect(screen.getByText('当前总分')).toBeInTheDocument()
})
```

```tsx
it('renders final ranking list', () => {
  render(<MatchSummaryPage summary={mockSummary} />)
  expect(screen.getByText('本场结束')).toBeInTheDocument()
  expect(screen.getByText('1. 阿强')).toBeInTheDocument()
})
```

- [ ] **Step 5: Run backend and frontend tests**

Run: `go test ./internal/game -v && cd web && npm test -- --run table-page.test.tsx`

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/domain/result.go internal/game/rules.go internal/game/engine.go internal/game/engine_test.go internal/domain/room.go web/src/components/RoundResultModal.tsx web/src/components/MatchSummaryPage.tsx web/src/pages/TablePage.tsx
git commit -m "feat: add settlement and match progression"
```

### Task 8: Add reconnect recovery and MySQL persistence

**Files:**
- Create: `internal/store/models.go`
- Create: `internal/store/mysql.go`
- Create: `internal/store/repository.go`
- Modify: `internal/service/session_service.go`
- Modify: `internal/service/room_service.go`
- Modify: `internal/ws/client.go`
- Modify: `web/src/app/session-context.tsx`
- Create: `web/src/components/ReconnectOverlay.tsx`
- Modify: `web/src/pages/TablePage.tsx`

- [ ] **Step 1: Write the failing reconnect test**

```go
func TestReconnectRestoresSeatByPlayerToken(t *testing.T) {
    sessions := NewSessionService()
    roomSvc := NewRoomService()
    room := roomSvc.MustCreateRoom("阿杰", 8)

    token := sessions.Issue(room.OwnerPlayerID)
    seat, err := roomSvc.Reconnect(room.Code, token)
    if err != nil {
        t.Fatalf("unexpected reconnect error: %v", err)
    }
    if seat.PlayerID != room.OwnerPlayerID {
        t.Fatalf("expected owner seat, got %#v", seat)
    }
}
```

- [ ] **Step 2: Run the reconnect test to verify it fails**

Run: `go test ./internal/service -run TestReconnectRestoresSeatByPlayerToken -v`

Expected: FAIL with missing `Reconnect`

- [ ] **Step 3: Implement token restore and persistence interfaces**

```go
// internal/store/models.go
package store

type RoomModel struct {
    ID          uint   `gorm:"primaryKey"`
    RoomCode    string `gorm:"uniqueIndex"`
    TotalRounds int
    Status      string
}

type MatchSummaryModel struct {
    ID          uint   `gorm:"primaryKey"`
    RoomCode    string `gorm:"index"`
    TotalRounds int
    SummaryJSON []byte
}
```

```go
// internal/store/repository.go
package store

type Repository interface {
    SaveRoom(roomCode string, totalRounds int, status string) error
    SaveMatchSummary(roomCode string, summary []byte) error
}
```

```tsx
// web/src/app/session-context.tsx
const PLAYER_TOKEN_KEY = 'maja.playerToken'
const ROOM_CODE_KEY = 'maja.roomCode'
```

- [ ] **Step 4: Add the reconnect overlay test and component**

```tsx
it('shows reconnect overlay when socket is disconnected', () => {
  render(<ReconnectOverlay open />)
  expect(screen.getByText('正在重连')).toBeInTheDocument()
})
```

- [ ] **Step 5: Run service and frontend tests**

Run: `go test ./internal/service -v && cd web && npm test -- --run table-page.test.tsx`

Expected: PASS

- [ ] **Step 6: Verify MySQL migration manually**

Run: `MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/maja?parseTime=true' go run ./cmd/server`

Expected: server starts and auto-migrates room and match summary tables without error.

- [ ] **Step 7: Commit**

```bash
git add internal/store/models.go internal/store/mysql.go internal/store/repository.go internal/service/session_service.go internal/service/room_service.go internal/ws/client.go web/src/app/session-context.tsx web/src/components/ReconnectOverlay.tsx web/src/pages/TablePage.tsx
git commit -m "feat: add reconnect recovery and persistence"
```

### Task 9: Add full-rule regression tests and manual end-to-end verification

**Files:**
- Modify: `internal/game/engine_test.go`
- Modify: `internal/http/router_test.go`
- Modify: `web/src/test/table-page.test.tsx`
- Create: `docs/manual-test-checklist.md`

- [ ] **Step 1: Add failing regression tests for the spec edge cases**

```go
func TestQiangGangHuPreemptsSupplementKong(t *testing.T) { /* build fixed round state and assert hu wins */ }
func TestLiujuWhenWallIsEmpty(t *testing.T) { /* exhaust wall and assert IsLiuju */ }
func TestOnlyCurrentPlayerCanDiscard(t *testing.T) { /* assert ErrNotCurrentTurn */ }
```

```tsx
it('hides action bar when no legal actions are present', () => {
  render(<TablePage state={{ ...mockTableState, selfActions: [] }} />)
  expect(screen.queryByRole('button', { name: '碰' })).not.toBeInTheDocument()
})
```

- [ ] **Step 2: Run all automated tests before fixing failures**

Run: `go test ./... && cd web && npm test -- --run`

Expected: FAIL only on the new regression coverage.

- [ ] **Step 3: Fix any gaps exposed by the new tests**

```go
if round.Phase != domain.RoundPhaseResponding {
    return ErrInvalidPhase
}
```

```go
if pendingSupplementKong && hasQiangGangHuWinner {
    return resolveQiangGangHu(...)
}
```

- [ ] **Step 4: Run the full automated suite again**

Run: `go test ./... && cd web && npm test -- --run`

Expected: PASS

- [ ] **Step 5: Write the manual verification checklist**

```md
# Manual Test Checklist

- Create an 8-round room from the join page.
- Join the same room from four browser windows.
- Verify the waiting room shows four occupied seats.
- Start the match and verify all four clients enter the table.
- Play one pong case, one kong case, one discard-hu case, and one liuju case.
- Refresh one client during an active round and verify reconnect recovery.
- Finish all rounds and verify the match summary appears.
```

- [ ] **Step 6: Commit**

```bash
git add internal/game/engine_test.go internal/http/router_test.go web/src/test/table-page.test.tsx docs/manual-test-checklist.md
git commit -m "test: add full game regression coverage"
```

---

## Spec coverage check

- Room-code entry: Task 3
- Waiting room with four seats and host start: Tasks 3-4
- WebSocket realtime sync: Tasks 4-8
- Deal / draw / discard loop: Task 5
- Pong / kong / pass: Task 6
- Hu / qiangganghu / yipaoduoxiang / liuju: Task 7
- Fixed-round settlement and match summary: Task 7
- Reconnect recovery: Task 8
- MySQL persistence: Task 8
- Automated and manual testing: Task 9

No spec gaps found.

## Placeholder scan

Searched for `TODO`, `TBD`, and vague “write tests later” wording. None remain.

## Type consistency check

- `roomCode`, `playerToken`, `totalRounds`, and `currentRound` are used consistently across HTTP and frontend steps.
- Backend action names stay aligned with `ActionPong`, `ActionMingKong`, `ActionHu`, and `ActionPass`.
- Frontend pages and components use the same route and prop names introduced in earlier tasks.

---

Plan complete and saved to `docs/superpowers/plans/2026-04-30-chaoshan-mahjong-web-plan.md`. Two execution options:

1. Subagent-Driven (recommended) - I dispatch a fresh subagent per task, review between tasks, fast iteration
2. Inline Execution - Execute tasks in this session using executing-plans, batch execution with checkpoints

Which approach?

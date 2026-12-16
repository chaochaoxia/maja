<div align="center">

# ⚙️ Maja · Dongfeng Hall — Technical Documentation

[简体中文](./TECHNICAL.md) | **English** · [Back to README](../README_EN.md) · [Product Docs](./PRODUCT_EN.md)

<sub>Author: chase</sub>

</div>

---

## 1. Tech Stack & System Architecture

### 1.1 Technology Stack

| Layer | Technologies | Role |
| --- | --- | --- |
| **Backend Runtime & Web** | Go `1.26` · Gin `v1.12.0` | High-concurrency HTTP API and routing |
| **Real-Time Transport** | `gorilla/websocket v1.5.3` | Full-duplex room event push and player action ingestion |
| **Persistence** | MySQL · GORM `v1.31.1` (`gorm.io/driver/mysql v1.6.0`) | Auto database creation, AutoMigrate, runtime snapshots, and replay logs |
| **Frontend Framework** | React `18.3` · TypeScript `5.6` · Vite `5.4` | Responsive SPA, modular table rendering, and tile motion |
| **Routing & Testing** | React Router `6.30` · Vitest `2.1` · Testing Library | SPA routing and component/model unit tests |
| **Deployment** | Docker (Multi-stage Alpine) · Docker Compose · Nginx | Containerized backend + Nginx static hosting and `/api`, `/ws` proxying |

### 1.2 Layered Architecture

```mermaid
flowchart TB
    subgraph Client["Frontend (web/)"]
        Pages["Pages: JoinRoom / WaitingRoom / Table"]
        UI["Components: DongfengTable / SelfHand / Modals"]
        Net["Clients: lib/api.ts (HTTP) + lib/ws.ts (WS)"]
    end

    subgraph Edge["Edge Proxy (deploy/nginx)"]
        Nginx["Nginx: Static SPA + /api Proxy + /ws Upgrade"]
    end

    subgraph Transport["Transport Layer (internal/transport)"]
        HTTP["http/router.go + room_handler.go"]
        WS["ws/handler.go + hub.go + table_snapshot_builder.go"]
    end

    subgraph App["Application Layer (internal/service + internal/runtime)"]
        RS["RoomService: Lifecycle / Settlement / Recovery / Expiry / Logs"]
        SS["SessionService: Token Issuance & Persistence"]
        GS["GameService: Reaction Window & Action Validation"]
        RT["RoomRuntime Registry: Per-Room Mutex + Versioned Timers"]
    end

    subgraph Core["Core Domain Layer (internal/engine + rules + domain)"]
        ENG["Engine: Dealing / Discard / Kong / Arbitration / Hu & Waits / Scoring"]
        RUL["Rules: CanPong / CanMingKong / CanAnKong / CanBuKong / Priority / Liuju"]
        DOM["Domain: Room / RoundState / HandState / Action / RoundResult / MatchSummary"]
    end

    subgraph Storage["Storage Layer (internal/store)"]
        REPO["MySQLRepository (GORM) — 7 Tables"]
    end

    Pages --> UI
    Pages --> Net
    Net <--> Nginx
    Nginx <--> HTTP
    Nginx <--> WS
    HTTP --> RS
    WS <--> RS
    WS --> SS
    RS --> SS
    RS --> GS
    RS <--> RT
    RS --> ENG
    ENG --> RUL
    ENG --> DOM
    RS <--> REPO
    SS <--> REPO
```

---

## 2. Backend Module Breakdown

| Package | Key Files | Responsibility |
| --- | --- | --- |
| `cmd/server` | `main.go` | Loads config, initializes MySQL & migrations, wires `SessionService`, `Hub`, `RoomService`, `ws.Handler`, and Gin router, triggers `RestoreFromRepository()` and `StartExpiredRoomSweep()` |
| `internal/config` | `config.go` | Recursively locates `.env` upward and merges with OS env vars (OS env takes precedence); defaults `PORT` to `:8080` |
| `internal/domain` | `room.go`, `round.go`, `tile.go`, `action.go`, `reaction.go`, `result.go`, `match.go`, `player.go` | Pure domain structs and enums with zero framework dependencies |
| `internal/rules` | `meld.go`, `kong.go`, `priority.go`, `liuju.go` | Atomic checks for Pong/Kong eligibility, reaction priority comparison, clockwise tie-breaking, and Liuju check |
| `internal/engine` | `engine.go`, `round_start.go`, `reaction_flow.go`, `settlement.go` | Deterministic round state machine: wall shuffling/dealing, reaction arbitration, Kong/Robbing-Kong handling, Hu/Tenpai solver, and scoring |
| `internal/runtime` | `registry.go`, `room_runtime.go` | Per-room execution container with mutex-serialized mutations and optimistic versioned `time.AfterFunc` timers |
| `internal/service` | `room_service.go`, `session_service.go`, `game_service.go`, `room_code_generator.go`, `round_log.go` | Room lifecycle orchestration, Snowflake room IDs + 6-digit join codes, match summaries, restart recovery, 24h expiration sweep, and audit logs |
| `internal/store` | `repository.go`, `models.go`, `mysql.go` | `Repository` interface and GORM MySQL implementation; auto-creates database (`CREATE DATABASE IF NOT EXISTS`), runs `AutoMigrate`, and applies table/column comments |
| `internal/transport/http` | `router.go`, `room_handler.go`, `dto.go` | Gin REST endpoints, Bearer token extraction, DTO validation, and response formatting |
| `internal/transport/ws` | `handler.go`, `hub.go`, `client.go`, `messages.go`, `table_snapshot_builder.go` | WebSocket authentication, presence tracking, per-seat snapshot projection, deep-cloned replay cache, and structured rejection mapping |

---

## 3. Core Game Engine Design

### 3.1 Round State Machine (`RoundPhase`)

```mermaid
stateDiagram-v2
    [*] --> dealing: NewRound()
    dealing --> acting: StartRound() Shuffle & Deal (14 Dealer / 13 Others)
    acting --> acting: An Kong / Uncontested Bu Kong → Draw Replacement & Set GangContext
    acting --> responding: Bu Kong Triggers Robbing-Kong Window (rw-bu-kong)
    acting --> responding: Discard Triggers Pong/MingKong/Hu Window (rw-1)
    acting --> acting: Uncontested Discard → Next Active Seat Draws
    acting --> settling: Self-Draw Hu or Wall Exhausted (Liuju)
    responding --> acting: Pong/MingKong Wins or All Pass (Wall Non-Empty)
    responding --> settling: Discard Hu / Multi-Hu / Robbing Bu Kong / Liuju
    settling --> [*]: StartNextRound() Deals Next Round or Finalizes Match
```

### 3.2 Reaction Window Arbitration (`reaction_flow.go`)

1. **Window Creation**: On discard or Bu Kong, the engine inspects all `otherActiveSeats` to populate `CandidateActionsBySeat` (`hu`, `pong`, `ming_kong`; Bu Kong windows only accept `hu`).
2. **Fast Path**: If no seat has candidate actions, pending Follow-Dealer awards settle, the turn advances to `nextActiveSeat`, a tile is drawn, and wall exhaustion is checked.
3. **Response Collection & Resolution**:
   - `ApplyReaction` validates phase and `windowID` and records `ResponsesBySeat[seatIndex]`.
   - `ResolveReactionWindow` evaluates the highest-priority submitted response (`hu:3 > ming_kong:2 > pong:1 > pass:0`):
     - **`hu`**: Keeps all seats that chose Hu (**Multi-Hu**). For `rw-bu-kong`, invokes `rollbackBuKongMeld` and `revertBuKongScore` to revert the added Kong back to a Pong and cancel its Kong points, setting `paymentType = "qiang_bugang"`.
     - **`ming_kong` / `pong`**: Resolves ties clockwise via `rules.ResolveClockwiseTie`, pops the claimed tile from the discarder's river, appends the exposed meld, and for Ming Kong adds `±3` Kong points, draws a replacement tile, and marks `GangContext`.
     - **All `pass`**: Resumes replacement draw for a Bu Kong window, or advances to the next player's draw and checks Liuju.

### 3.3 Hu Solver & Tenpai Wait Calculator (`settlement.go`)

- **`CanHu(hand, winningTile, selfDraw)`**:
  1. When `len(hand.Melds) == 0`, checks special hands first: `isShiSanYao` (Thirteen Orphans) and `isQiXiaoDui` (Seven Pairs).
  2. Standard hand check `isStandardHu`: enforces `len(concealedTiles) == (4 - len(Melds)) * 3 + 2`, tries each tile with count `>= 2` as the pair, and runs deterministic backtracking `canFormMelds`:
     - Always picks `smallestTile` by deterministic sort key to avoid redundant permutations.
     - Tries removing a triplet (`count >= 3`) first; for suited tiles with rank `<= 7`, attempts removing a sequence `(n, n+1, n+2)`.
- **Multiplier Selection (`resolveHuMultiplier`)**:
  - Checks `tian_hu` (10x), `di_hu` (10x), `shisanyao` (13x), `si_xi` (2x), `san_yuan` (2x), `qi_xiao_dui` (2x), `hun_yi_se` (2x), and `pengpenghu` (2x), selecting the single highest multiplier alongside contextual multipliers (`gang_shang_hua` 2x, `gang_hou_dian_pao` 2x).
- **Tenpai Wait Hints (`ListWaits`)**:
  - When `len(concealedTiles) == (4 - len(Melds)) * 3 + 1`, tests all 34 standard tile types via `CanHu` + `resolveHuMultiplier` and computes `remaining = 4 - seen` from self concealed tiles plus all visible melds and discards.

### 3.4 Kong Context & First-Round Follow-Dealer Tracking

- **Kong Context (`GangContextActive`, `GangContextSeat`, `GangContextDiscarded`)**:
  - Activated after a replacement draw following An Kong, Ming Kong, or uncontested Bu Kong.
  - Self-draw winning in this state awards `gang_shang_hua` (2x); discarding sets `GangContextDiscarded = true`, and if an opponent wins off that discard, awards `gang_hou_dian_pao` (2x). Cleared as soon as play moves on.
- **Follow-Dealer Tracking**:
  - Initiated by the dealer's first discard; tracks consecutive matching first discards around all non-dealer seats.
  - Aborted immediately if any non-dealer discards a different tile or if any Pong/Kong/Hu interrupts. Awarded (`+1` per non-dealer from dealer) only after the final reaction window clears cleanly.

---

## 4. Concurrency, Versioned Timers & Room Lifecycle

### 4.1 Per-Room Serialization & Optimistic Timer Versioning (`internal/runtime`)

To prevent races between concurrent client WebSocket messages and server timeout callbacks:

- `Registry` isolates state per `roomCode` in its own `*RoomRuntime` protected by a `sync.Mutex`—rooms never contend with each other.
- Every round mutation goes through `MutateCurrentRound(mutate, nextTimeout)`:
  1. Applies the mutation under the room lock;
  2. Increments `timeout.Version` and computes the next `TimeoutPlan` (`acting` → `30s auto_discard`, `responding` → `10s auto_pass`, others → none);
  3. Cancels any prior `time.Timer` and schedules `time.AfterFunc` capturing the new `version`.
- On timer expiry, `ProcessRoundTimeout` invokes `ApplyTimeoutMutation(version, ...)`, which strictly checks `r.timeout.Version == version`. If a player acted milliseconds earlier, the stale timer callback is a guaranteed no-op.

### 4.2 Dual Room Identifiers (Snowflake + 6-Digit Join Code)

- **`RoomCode`**: Generated by `snowflakeRoomCodeGenerator` (millisecond timestamp delta + 10-bit PID node ID + 12-bit sequence), guaranteeing unique monotonic internal keys for storage, URLs, and logs.
- **`JoinCode`**: Random 6-digit numeric code for user-friendly sharing; `RoomService` indexes `joinCodes -> roomCode` and resolves either code transparently.

### 4.3 Expired Room Sweeper

`StartExpiredRoomSweep()` runs a background goroutine every `10 minutes` (`roomExpiryCheckInterval`) that closes any non-closed room older than `24 hours` (`roomOpenLimit`), removes its runtime state, and releases its join code.

---

## 5. HTTP API & WebSocket Protocol

### 5.1 RESTful HTTP Endpoints

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | None | Health probe returning plain text `ok` |
| `POST` | `/api/rooms` | None | Create a private room (`{ nickname, totalRounds }`) → `{ room, playerId, playerToken }` |
| `POST` | `/api/rooms/solo` | None | Create and immediately start a Solo Mode match → `{ room, playerId, playerToken }` |
| `POST` | `/api/rooms/join` | None | Join a room by 6-digit join code or room code (`{ roomCode, nickname }`) |
| `GET` | `/api/rooms/:roomCode` | None | Fetch current room metadata and seat occupancy |
| `GET` | `/api/rooms/:roomCode/summary` | None | Fetch finalized match summary and rankings |
| `GET` | `/api/rooms/:roomCode/rounds/:roundIndex/log` | None | Fetch opening snapshot, opening seats, and sequenced action log for a round |
| `POST` | `/api/rooms/:roomCode/start` | `Bearer <token>` | Host starts round 1 (requires `≥ 2` seated players) |
| `POST` | `/api/rooms/:roomCode/rounds/next` | `Bearer <token>` | Host advances to the next round (or concludes the match after the final round) |
| `POST` | `/api/rooms/:roomCode/leave` | `Bearer <token>` | Leave a waiting room (transfers ownership if host leaves, or closes if empty) |
| `POST` | `/api/rooms/:roomCode/dismiss` | `Bearer <token>` | Host dismisses the room and broadcasts `room.dismissed` |

### 5.2 WebSocket Protocol

- **Endpoint**: `ws(s)://<host>/ws/rooms/:roomCode?token=<playerToken>`
- **On Connect**:
  1. Validates `token`, resolves `playerID`, and marks the player's seat online;
  2. Immediately sends `room.snapshot`;
  3. If the match is active, projects and sends a personalized `table.snapshot` (enabling zero-loss page refresh and reconnection);
  4. If finished, sends `match.summary`;
  5. Subscribes the socket to the room's `Hub` bucket; unsubscribes and marks offline on disconnect.

#### Server → Client Events (`Event { type, data }`)

| Event Type | Trigger | Payload |
| --- | --- | --- |
| `room.snapshot` | Join, leave, presence change, round advance, match finish | `domain.Room` |
| `room.match_started` | Host starts match | `domain.Room` |
| `table.snapshot` | Round start, valid action, timeout auto-play, reconnect | Personalized `TableSnapshot` |
| `match.summary` | Final round completed | `MatchSummarySnapshot` |
| `action.rejected` | Invalid or stale client action | `ActionRejected { reason, message }` |
| `room.dismissed` | Host dismisses room | `{ roomCode }` |

#### Client → Server Event

```json
{
  "type": "player.action",
  "data": {
    "action": "discard | pong | ming_kong | an_kong | bu_kong | hu | pass",
    "tile": "8B",
    "reactionWindowId": "rw-1"
  }
}
```

#### Rejection Reason Codes (`action.rejected`)

- `stale_action` — Expired or mismatched reaction window ID
- `room_not_playing` — Room is not currently in an active round
- `invalid_phase` — Action is not permitted in the current round phase
- `not_your_turn` — Submitting seat is not the active turn seat
- `illegal_action` — Hand or rule preconditions not met

### 5.3 Anti-Cheat Per-Seat Projection (`table_snapshot_builder.go`)

`Hub.PublishTableSnapshotWithTimeoutForRoom` never broadcasts raw `RoundState`:
1. Deep-clones `Room` and `RoundState` into the room's latest replay cache;
2. Calls `BuildTableSnapshotWithScores(room, round, client.playerID, scores, timeout)` individually per subscriber:
   - Exposes **only the recipient's own `handTiles` and `latestDraw`** (opponents' concealed tiles are never sent over the wire until `settling` reveals `roundResult.hands`);
   - Rotates `opponents` and `centerDiscards` (`bottom / right / top / left`) relative to the recipient's physical seat;
   - Computes recipient-specific legal `selfActions` and Tenpai `waits`.

---

## 6. Persistence, Crash Recovery & Replay Logs

### 6.1 MySQL Schema (7 Tables)

Reference DDL: [docs/db/create.sql](./db/create.sql). `store.OpenMySQL(dsn)` automatically creates the database if absent and runs GORM `AutoMigrate`:

| Table | Model | Purpose |
| --- | --- | --- |
| `room_models` | `RoomModel` | Room metadata, 6-digit join code, status, total rounds, and seat snapshot JSON (soft-delete enabled) |
| `room_runtime_models` | `RoomRuntimeModel` | Active `RoundState` JSON plus timeout deadline, duration, action, and optimistic version |
| `session_models` | `SessionModel` | Player `token -> player_id` mapping surviving server restarts |
| `round_result_models` | `RoundResultModel` | Per-round settlement JSON used to derive cumulative scores and match summaries |
| `match_summary_models` | `MatchSummaryModel` | Final match rankings and aggregated player statistics JSON |
| `round_opening_models` | `RoundOpeningModel` | Immutable post-deal opening snapshot (full wall order, initial hands, seated players) |
| `round_action_log_models` | `RoundActionLogModel` | Strictly ordered `(room_code, round_index, seq)` event log covering `player`, `timeout`, and `system` actions (including rejected attempts) |

> If `MAJA_MYSQL_DSN` is left empty, the server seamlessly operates in pure in-memory mode (including opening snapshots and action logs) for rapid local testing and demos.

### 6.2 Restart Recovery (`RestoreFromRepository`)

On startup, `cmd/server/main.go` invokes `roomService.RestoreFromRepository()`:
1. Reloads all player tokens from `session_models`;
2. Restores active rooms, rebuilds the `joinCodes` lookup table, and advances internal player ID seeds;
3. Loads historical round results from `round_result_models`;
4. For rooms in `playing` status, deserializes `room_runtime_models` and calls `RoomRuntime.Restore(...)`, re-arming timeout timers against the persisted `DeadlineAt` (or firing immediately if the deadline passed during downtime).

### 6.3 Deterministic Replay Logging (`round_log.go`)

Implemented using an **Opening Snapshot + Sequenced Event Log** design:
- `saveRoundOpening` persists the initial post-deal state once per round;
- Every player submission (accepted or rejected), timeout auto-action, system draw, and settlement appends a monotonically sequenced `RoundActionLogModel`;
- `GET /api/rooms/:roomCode/rounds/:roundIndex/log` returns the complete replay bundle ready for auditing or building a visual replay viewer.

---

## 7. Frontend Architecture

### 7.1 Module Organization (`web/src/`)

- **Routing & Session (`src/app/`)**:
  - `router.tsx`: Routes for lobby (`/`), waiting room (`/room/:roomCode/waiting`), live table (`/room/:roomCode/table`), and built-in visual showcases (`/hall`, `/hall/settle`, `/hall/finish`).
  - `session-context.tsx`: Persists `{ roomCode, playerId, playerToken }` locally for seamless refresh and reconnection.
- **Live Table Pipeline (`src/pages/TablePage.tsx` + `src/components/dongfeng/`)**:
  - **Protocol Adapter (`fromTableState.ts`)**: Transforms server `TableSnapshot` payloads into `DongfengTableModel`.
  - **Modular Table Components**: `DongfengTable`, `TableCloth`, `Compass`, `PlayerAvatar`, `DiscardArea`, `MeldGroups`, `SelfHand`, and `tiles.tsx`.
  - **Discard Flight Planner (`tableMotion.ts`)**: Diffs consecutive snapshots' hands and self discards, measures exact DOM bounding boxes for the source tile and destination river slot, animates a smooth CSS `transform` `TileFlyer`, and holds the final discard slot (`holdLastDiscard`) until landing to eliminate visual flicker.
  - **Hand Tile Ordering (`tileOrder.ts`)**: Sorts concealed tiles in `Characters → Dots → Bamboos → Winds → Dragons` order, isolating `latestDraw` on the far right during the player's acting turn.
  - **Drift-Free Countdown**: Computes remaining seconds directly from server `deadlineAt` (`Math.ceil((deadline - Date.now()) / 1000)`).
  - **Bundled Tile Asset Packs (`web/public/`)**: Defaults to `mahjong-default/`, with `mahjong-majsoul/`, `mahjong-svg/`, and `mahjong-transparent/` already bundled for future theme switching.

---

## 8. Build, Test & Production Deployment

### 8.1 Port Alignment

- Go backend reads `PORT` from `.env` or environment (fallback `:8080`).
- Vite dev proxy (`web/vite.config.ts`), `Dockerfile`, `docker-compose.yml`, and `deploy/nginx/maja.conf` default to backend port `1127`. Setting `PORT=:1127` in `.env` keeps local dev and production consistent.

### 8.2 Containerization & Static Release Pipeline

1. **Backend Container (`Dockerfile` & `docker-compose.yml`)**:
   - Multi-stage build using `golang:1.26-alpine` (`CGO_ENABLED=0`) packaged onto minimal `alpine:3.21` with `ca-certificates` and `tzdata`;
   - Runs with `GIN_MODE=release`, `TZ=Asia/Shanghai`, and `host.docker.internal:host-gateway` for same-host MySQL connectivity.
2. **Frontend Release (`deploy-web.sh` & `deploy/nginx/maja.conf`)**:
   - Runs `npm ci && npm run build` to produce hashed bundles in `web/dist`;
   - Syncs cleanly to `/var/www/maja/dist` via `rsync -av --delete`;
   - Nginx serves `/assets/` with 30-day immutable caching, falls back SPA routes to `/index.html`, and proxies `/ws/` with HTTP/1.1 `Upgrade` headers and `3600s` read/send timeouts.

### 8.3 Automated Testing

- **Backend (`GO111MODULE=on go test ./...`)**: Unit and integration coverage across config, domain, rules, dealing/Hu/Tenpai/Robbing-Kong/Multi-Hu/Follow-Dealer/Bonus-Tile settlement, runtime mutex & versioned timers, room service lifecycle, MySQL repository, and HTTP/WebSocket handlers.
- **Frontend (`cd web && npm test -- --run`)**: Vitest + jsdom + React Testing Library tests covering Join Room, Waiting Room, Table Page interactions, and Dongfeng model transformations.

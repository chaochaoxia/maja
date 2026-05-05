# Chaoshan Mahjong Backend Design

## 1. Scope and decisions

This document defines the backend design for the Chaoshan Mahjong Web MVP.

Confirmed scope for this phase:
- Build the complete first-version backend for the Web client
- Use Go + Gin + GORM + MySQL
- Prioritize a solid rules engine before transport-layer speed
- Support pong, ming kong, an kong, bu kong, hu, qiangganghu, yipaoduoxiang, liuju, settlement, multi-round progression, and reconnect
- Keep in-progress real-time room and round state in memory
- Persist room records, round results, match summaries, and base event logs to MySQL

Out of scope for this backend design:
- Native iOS / Android / PC clients
- Account system
- Lobby system
- AI players
- Runtime recovery of in-progress rounds after process restart
- Multiple rule sets beyond the current Chaoshan Mahjong rule profile

## 2. Architectural direction

Use a rules-engine-centered layered backend.

Recommended structure:
- `domain`: core business models and enums only
- `rules`: pure rule checks and action qualification
- `engine`: round state transitions and conflict resolution
- `runtime`: in-memory active room execution and per-room concurrency control
- `service`: room lifecycle, reconnect, orchestration, persistence calls
- `transport`: HTTP and WebSocket protocol mapping
- `store`: MySQL persistence

Why this direction:
- The project priority is rule correctness, not fastest endpoint delivery
- Mahjong flow is stateful and conflict-heavy, so rules and state transitions must stay isolated from Gin, GORM, and WebSocket concerns
- The same backend should be extensible to future Mahjong variants without rewriting transport code

## 3. Layer responsibilities

### 3.1 Domain layer

This layer defines stable business objects without framework dependencies.

Core objects:
- `Player`
- `Seat`
- `Room`
- `MatchState`
- `RoundState`
- `HandState`
- `Action`
- `ReactionWindow`
- `RoundResult`
- `MatchSummary`

Rules for this layer:
- No Gin types
- No GORM models
- No WebSocket types
- No persistence code
- No HTTP DTO concerns

### 3.2 Rules layer

This layer answers whether an action is legal and what actions are available.

Responsibilities:
- Check `pong`
- Check `ming_kong`
- Check `an_kong`
- Check `bu_kong`
- Check `hu`
- Check `ting`
- Check `liuju`
- Compare response priority
- Resolve same-priority seat ordering

Design rule:
- Prefer pure functions that accept round state, hand state, and candidate tile data, and return deterministic results

### 3.3 Engine layer

This layer advances the authoritative round state.

Responsibilities:
- Shuffle and deal
- Start round
- Advance turn flow
- Apply discard
- Open reaction windows
- Collect reactions
- Resolve conflict priority
- Apply pong and kong transitions
- Apply self-draw hu and discard hu
- Apply qiangganghu flow
- Detect liuju
- Generate round settlement
- Advance to next round or finish the match

Design rule:
- `rules` decides whether an action is available
- `engine` decides how state changes after the action is accepted

### 3.4 Runtime layer

This layer owns the live in-memory state for active rooms.

Responsibilities:
- Keep active room runtimes in memory by `roomCode`
- Hold the current `Room`, `MatchState`, and `RoundState`
- Serialize actions within the same room
- Expose stable snapshots for broadcast
- Remove or archive runtime state after match completion

Design rule:
- Use one lock per room runtime
- Allow different rooms to run concurrently
- Process all actions inside one room sequentially

### 3.5 Service layer

This layer orchestrates room flow around the runtime and engine.

Responsibilities:
- Create room
- Join room
- Start match
- Recover session from token
- Reconnect player to original seat
- Route player action into the room runtime
- Trigger persistence for room metadata, round results, match summaries, and event logs
- Coordinate WebSocket broadcasts after state changes

### 3.6 Transport layer

This layer maps external protocol traffic to service calls.

Split into:
- HTTP transport for create, join, get snapshot, and start
- WebSocket transport for real-time snapshots, player actions, rejection messages, and reconnect recovery

Design rule:
- Transport never judges Mahjong rules
- Transport only validates request shape, auth/session context, and protocol-level consistency

### 3.7 Store layer

This layer persists durable data in MySQL through GORM.

Persisted data:
- Room records
- Round settlement records
- Match summary records
- Base event log records

Not persisted as source of truth:
- Current in-progress wall
- Current in-progress concealed hands
- Current reaction window
- Current turn execution state

## 4. Core state model

The backend state should be separated into room-level, match-level, and round-level concerns.

### 4.1 Room

Purpose:
- represent room entry, seating, and top-level lifecycle

Suggested fields:
- `id`
- `roomCode`
- `ownerPlayerId`
- `status`: `waiting | playing | finished`
- `totalRounds`
- `currentRoundIndex`
- `seats[4]`
- `createdAt`

Each seat should include:
- `seatIndex`
- `playerId`
- `nickname`
- `online`
- `owner`
- `joinedAt`

### 4.2 MatchState

Purpose:
- represent whole-match accumulated progress

Suggested fields:
- `roomCode`
- `totalRounds`
- `currentRoundIndex`
- `dealerSeatIndex`
- `scores[4]`
- `winRounds[4]`
- `huCount[4]`
- `discardLossCount[4]`
- `finished`
- `roundSummaries[]`

### 4.3 RoundState

Purpose:
- represent one round’s live execution state

Suggested fields:
- `roundIndex`
- `dealerSeatIndex`
- `currentTurnSeatIndex`
- `phase`
- `remainingTileCount`
- `wall`
- `hands[4]`
- `discards[4]`
- `melds[4]`
- `latestDraw`
- `latestDiscard`
- `reactionWindow`
- `pendingActions`
- `actionDeadlineAt`
- `lastActionSeatIndex`
- `result`
- `finished`

### 4.4 HandState

Purpose:
- represent one player’s round-private and round-public tile state

Suggested fields:
- `concealedTiles`
- `melds`
- `discardedTiles`
- `ting`
- `latestDraw`

Design rule:
- `ting` is backend-derived state, not a frontend input

### 4.5 Action

Purpose:
- represent a uniform command shape for engine processing

Suggested fields:
- `type`
- `seatIndex`
- `tile`
- `targetSeatIndex`
- `source`
- `priority`

Supported action types for the first version:
- `draw`
- `discard`
- `pong`
- `ming_kong`
- `an_kong`
- `bu_kong`
- `hu`
- `pass`

## 5. Round state machine

Keep the round state machine small and explicit.

Phases:
- `dealing`
- `acting`
- `responding`
- `settling`
- `finished`

### 5.1 dealing

Responsibilities:
- create wall
- shuffle
- deal 13 tiles each
- dealer receives 14 tiles
- set the first acting seat

Transition:
- `dealing -> acting`

### 5.2 acting

Only the current acting seat may issue active actions.

Allowed actions:
- `discard`
- `an_kong`
- `bu_kong`
- `hu` for self-draw win

Design rule:
- no other seat may initiate active moves during this phase

### 5.3 responding

This phase opens after a discard or a bu kong claim.

Allowed actions depend on the window type:
- after discard: `hu`, `ming_kong`, `pong`, `pass`
- after bu kong claim: `hu`, `pass`

Design rule:
- do not advance turn immediately after discard
- collect responses first, then resolve centrally

### 5.4 settling

Enter settling when one of the following happens:
- self-draw hu
- discard hu
- qiangganghu
- liuju

Responsibilities:
- compute round deltas
- update match accumulation
- generate round result
- determine whether the match ends or a next round is created

### 5.5 finished

Meaning:
- current round object is closed
- either a next round is started or the room is marked `finished`

## 6. Action qualification and conflict resolution

Separate actions into active actions and reaction actions.

### 6.1 Active actions

Allowed only for the current acting seat in `acting`:
- `discard`
- `an_kong`
- `bu_kong`
- `hu`

### 6.2 Reaction actions

Allowed only in `responding` for eligible non-acting seats:
- `pong`
- `ming_kong`
- `hu`
- `pass`

### 6.3 Discard reaction flow

After a discard, the backend should:
1. evaluate legal responses for the other three seats
2. create a reaction window
3. collect one final response per eligible seat
4. resolve with fixed priority

Reaction window should include:
- `windowId`
- `windowType`
- `sourceSeatIndex`
- `discardTile` or `claimTile`
- `candidateActionsBySeat`
- `responsesBySeat`
- `resolved`

### 6.4 Priority rule

Fixed resolution priority:
- `hu > ming_kong > pong > pass`

Implications:
- if any seat can and does hu, resolve hu first
- if no hu exists, check ming kong
- if no hu and no ming kong exist, check pong
- otherwise advance as pass/no response

### 6.5 Yipaoduoxiang

Support one discard triggering multiple winners.

Rule:
- all legal `hu` responses on the same discard succeed together
- do not use nearest-seat priority for hu
- resolve all winners in one settlement

Settlement effect:
- each winner gets `+1`
- discarder loses `-1` per winner

### 6.6 Same-priority seat conflict

If multiple seats submit the same non-hu priority action:
- resolve by clockwise seat order starting from the discarder’s next seat

This deterministic tiebreaker applies to:
- multiple possible `ming_kong`
- multiple possible `pong`
- future same-priority response types if added later

### 6.7 An kong

Rule:
- acting seat must hold four identical concealed tiles
- no external response window is opened
- after kong succeeds, the same seat draws a replacement tile and continues acting

State flow:
- `acting -> acting`

### 6.8 Bu kong and qiangganghu

Rule:
- acting seat must already own the corresponding pong meld and the fourth tile
- bu kong first creates a special reaction window for `hu/pass`
- the kong is not finalized until the reaction window resolves

Two branches:
- with qiangganghu: `acting -> responding -> settling`
- without qiangganghu: `acting -> responding -> acting`

### 6.9 Self-draw hu

Rule:
- if the acting seat meets hu conditions after draw, it may hu immediately
- no reaction window is opened

State flow:
- `acting -> settling`

Settlement effect:
- winner `+3`
- each of the other three seats `-1`

### 6.10 Liuju

Rule:
- when the next draw is required but the wall is empty and no unresolved win exists, settle as liuju

Settlement effect:
- no score change

State flow:
- `acting -> settling`

## 7. Action validation rules

All player actions should pass three validation layers.

### 7.1 Phase or window validation

Reject examples:
- discard outside `acting`
- pong outside `responding`
- stale `reactionWindowId`
- reaction against a resolved window

### 7.2 Seat identity validation

Reject examples:
- non-acting seat sends `an_kong`
- seat not in the candidate set sends `hu`
- player token maps to a different seat than the action seat

### 7.3 Rule legality validation

Reject examples:
- insufficient matching tiles for `pong`
- no valid pong meld to upgrade for `bu_kong`
- hu request without satisfying hu conditions

## 8. HTTP API design

HTTP is for one-shot operations and initial page bootstrap.

### 8.1 POST /api/rooms

Purpose:
- create room
- create owner identity
- assign first seat
- return reconnect token

Request body:
```json
{
  "nickname": "阿杰",
  "totalRounds": 8
}
```

Response body:
```json
{
  "room": {
    "id": "r_001",
    "roomCode": "824613",
    "ownerPlayerId": "p_001",
    "totalRounds": 8,
    "currentRound": 0,
    "status": "waiting",
    "seats": []
  },
  "playerId": "p_001",
  "playerToken": "token_xxx"
}
```

### 8.2 POST /api/rooms/join

Purpose:
- join by room code
- create player identity
- assign seat
- return reconnect token

Request body:
```json
{
  "roomCode": "824613",
  "nickname": "阿强"
}
```

Constraints:
- reject when room does not exist
- reject when room is full
- reject when room is already playing and request is not a reconnect restore path
- allow duplicate nicknames in the first version

### 8.3 GET /api/rooms/:roomCode

Purpose:
- load waiting-room snapshot
- provide refresh bootstrap before or after reconnect

Design rule:
- return only data visible to the requesting player in this transport context
- do not expose all private concealed hands through this endpoint

### 8.4 POST /api/rooms/:roomCode/start

Purpose:
- allow owner to start the match once four seats are occupied

Rules:
- identify player by token, not by untrusted frontend playerId
- reject if caller is not owner
- reject if room is not full
- on success initialize match and round state

### 8.5 GET /health

Purpose:
- health check for local development and deployment readiness

## 9. WebSocket protocol design

WebSocket is the source for real-time state sync and action submission.

### 9.1 Connection

Endpoint:
- `/ws/rooms/:roomCode?token=...`

On successful connect the backend should:
1. validate token
2. restore player identity and seat
3. attach client to the room hub
4. immediately push current room and table snapshots

### 9.2 Server-pushed room events

#### room.snapshot

Purpose:
- waiting-room state sync
- seat updates
- online or offline state updates
- room status updates

#### room.match_started

Purpose:
- signal waiting-room clients to enter the table screen

Suggested payload:
```json
{
  "roomCode": "824613",
  "status": "playing",
  "currentRound": 1
}
```

### 9.3 Server-pushed table event

#### table.snapshot

This is the frontend’s authoritative table state source.

Suggested payload:
```json
{
  "roomCode": "824613",
  "roundIndex": 1,
  "totalRounds": 8,
  "remainingTiles": 42,
  "phase": "acting",
  "phaseText": "轮到你出牌",
  "currentTurnSeatIndex": 2,
  "selfSeatIndex": 2,
  "countdown": 12,
  "players": [],
  "selfHand": [],
  "selfMelds": [],
  "discards": {},
  "latestDraw": "5T",
  "latestDiscard": {
    "seatIndex": 1,
    "tile": "3W"
  },
  "selfActions": [],
  "reactionWindowId": "rw_123",
  "roundResult": null,
  "matchSummary": null
}
```

Design rule:
- use snapshot overwrite semantics on the frontend
- avoid complex client-side rule inference or reducer-driven reassembly

### 9.4 Client-pushed action message

Use a single top-level message shape:
```json
{
  "type": "player.action",
  "data": {}
}
```

Examples:

Discard:
```json
{
  "type": "player.action",
  "data": {
    "action": "discard",
    "tile": "5T"
  }
}
```

An kong:
```json
{
  "type": "player.action",
  "data": {
    "action": "an_kong",
    "tile": "9B"
  }
}
```

Bu kong:
```json
{
  "type": "player.action",
  "data": {
    "action": "bu_kong",
    "tile": "3W"
  }
}
```

Self-draw hu:
```json
{
  "type": "player.action",
  "data": {
    "action": "hu"
  }
}
```

Reaction action:
```json
{
  "type": "player.action",
  "data": {
    "action": "pong",
    "reactionWindowId": "rw_123"
  }
}
```

Design rule:
- all reaction actions must include `reactionWindowId`

### 9.5 Action rejection event

Use a protocol event instead of disconnecting clients for common invalid actions.

Suggested payload:
```json
{
  "reason": "stale_action",
  "message": "当前操作已失效"
}
```

Suggested reasons:
- `invalid_phase`
- `not_your_turn`
- `illegal_action`
- `stale_action`
- `room_not_playing`
- `match_finished`

## 10. Reconnect strategy

Reconnect is supported only while the server process is still alive.

Backend behavior:
- when a socket disconnects, keep the seat occupied
- mark seat `online = false`
- when the same player reconnects with a valid token, restore the same seat
- immediately resend `room.snapshot`
- if the room is playing, also resend `table.snapshot`

Frontend contract:
- persist `playerToken` and `roomCode`
- reconnect WebSocket on refresh or temporary disconnect
- restore UI directly from the latest snapshots
- do not replay historical events on the client

## 11. Suggested package layout

```text
cmd/
  server/
    main.go

internal/
  config/
    config.go

  domain/
    player.go
    room.go
    match.go
    round.go
    tile.go
    action.go
    reaction.go
    result.go

  rules/
    hu.go
    ting.go
    meld.go
    kong.go
    priority.go
    liuju.go

  engine/
    engine.go
    round_start.go
    turn_flow.go
    reaction_flow.go
    settlement.go

  runtime/
    registry.go
    room_runtime.go

  service/
    session_service.go
    room_service.go
    game_service.go

  transport/
    http/
      router.go
      room_handler.go
      dto.go
    ws/
      hub.go
      client.go
      messages.go
      handler.go

  store/
    models.go
    repository.go
    mysql.go
```

## 12. Concurrency model

Concurrency should stay simple in the first version.

Rules:
- one lock per active room runtime
- actions within the same room are processed sequentially
- different rooms may execute concurrently
- snapshots are generated from stable post-update state

Recommended runtime state:
- `mu sync.Mutex`
- `room`
- `match`
- `round`
- `hub`

Processing sequence:
1. find runtime by `roomCode`
2. lock runtime
3. validate phase, seat, and legal action
4. apply engine transition
5. prepare snapshots and persistence side effects
6. unlock runtime
7. broadcast stable state

## 13. Engine entry points

Prefer separated engine entry points over one oversized generic action method.

Suggested engine methods:
- `StartRound(...)`
- `ApplyDiscard(...)`
- `ApplySelfAction(...)`
- `ApplyReaction(...)`
- `ResolveReactionWindow(...)`
- `SettleRound(...)`

Why:
- keeps active-turn logic and reaction-window logic clearly separated
- reduces branching complexity
- makes tests more targeted

## 14. Implementation order

Recommended order:

1. Define `domain`
   - `Room`, `Seat`, `MatchState`, `RoundState`, `HandState`, `Action`, `ReactionWindow`, `RoundResult`, `MatchSummary`
2. Implement `rules`
   - pong, ming kong, an kong, bu kong, hu, ting, liuju, priority
3. Implement `engine`
   - deal, draw, discard, reaction windows, conflict resolution, settlement, round progression
4. Implement `runtime`
   - active room registry and per-room serialized execution
5. Implement `service`
   - create, join, start, reconnect, action routing
6. Implement `transport/http`
   - create room, join room, get room, start match
7. Implement `transport/ws`
   - connect, snapshot push, player action submit, rejection event, reconnect recovery
8. Implement `store`
   - room records, round results, match summary, event logs

Milestones:
- Milestone 1: rules core is executable in tests
- Milestone 2: room and realtime play loop are connected end-to-end
- Milestone 3: persistence and reconnect polish are complete

## 15. Test strategy

### 15.1 Rules tests

Cover:
- hu detection
- ting detection
- pong legality
- ming kong legality
- an kong legality
- bu kong legality
- qiangganghu qualification
- yipaoduoxiang
- priority ordering

### 15.2 Engine tests

Cover:
- deal and first turn setup
- discard opens reaction window
- pong changes acting seat correctly
- bu kong interrupted by qiangganghu
- liuju when wall is exhausted
- settlement score updates
- multi-round progression

### 15.3 Service tests

Cover:
- create room and join room
- start requires owner and four occupied seats
- reconnect restores seat by token
- illegal actions are rejected through service path

### 15.4 Transport tests

Cover:
- HTTP response shape
- WebSocket connect pushes immediate snapshot
- stale `reactionWindowId` is rejected
- private hand data is only sent to the matching player view

## 16. First-version completion criteria

The backend is considered complete for this phase when all of the following are true:
- four players can create and join a room by room code
- only the owner can start a full room
- the backend can run a full fixed-round Chaoshan Mahjong match for the current rule profile
- pong, ming kong, an kong, bu kong, hu, qiangganghu, yipaoduoxiang, and liuju resolve correctly
- round settlement and match accumulation are correct
- reconnect restores the same active seat while the process remains alive
- frontend-visible table state comes entirely from server-authoritative snapshots
- MySQL stores durable room, round result, match summary, and base event log records

## 17. Explicit non-goals for this phase

Do not add in this phase:
- full event-sourcing as the runtime source of truth
- persistence-driven live round restoration after restart
- cross-room distributed coordination
- client-side rule prediction
- multiple Mahjong variants in one engine implementation before the first Chaoshan ruleset is stable

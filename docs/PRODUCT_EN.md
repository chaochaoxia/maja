<div align="center">

# 📋 Maja · Dongfeng Hall — Product Documentation

[简体中文](./PRODUCT.md) | **English** · [Back to README](../README_EN.md) · [Technical Docs](./TECHNICAL_EN.md)

<sub>Author: chase</sub>

</div>

---

## 1. Product Positioning & Vision

**Maja (Dongfeng Hall / SGMAJA)** is a lightweight, real-time online Private Mahjong platform crafted for friend matches and Mahjong enthusiasts.

- **Multi-Platform Roadmap**: All gameplay authority and state transitions live on the server behind clean HTTP + WebSocket APIs, paving the way for **Web, PC, iOS, and Android** clients. The current release delivers a complete **mobile-first, responsive Web experience**.
- **Extensible Rule Architecture**: Core domain models and rule evaluation are cleanly decoupled. The inaugural release implements a full-featured **Private Mahjong** ruleset, while preserving clean extension points for additional custom rule modes.
- **Zero-Friction Onboarding**: No account registration is required. Enter a nickname to create or join a private table via a **6-digit join code**, or start an instant **Solo Mode** session in one click.

---

## 2. Target Users & Use Cases

| Scenario | Audience | Key Needs | Product Capabilities |
| --- | --- | --- | --- |
| **Private Friend Matches** | Private Mahjong players, social groups | Instant mobile play, flexible headcount, transparent scoring | 6-digit room code, 2–4 active players, 4/8/16-round matches, itemized per-round ledger |
| **Solo Practice & Testing** | New players, rule explorers, QA | Practice drawing/discarding/winning without waiting for 4 players | One-click Solo Mode scored against a full 4-seat table ratio |
| **Unstable Mobile Networks** | Commuters & mobile browsers | Survive refreshes, tab switches, or server restarts without losing matches | Persistent session tokens, reconnect overlay, MySQL runtime & timer recovery |
| **Post-Game Review & Settlement** | Room hosts & players | Clear score breakdown and auditability | 4-seat open-hand settlement modal, full match leaderboard, per-round action log API |

---

## 3. Core User Journey

```mermaid
flowchart TD
    A["Enter Dongfeng Hall Lobby /"] --> B{"Choose Entry"}
    B -->|"Create Room"| C["Enter Nickname + Pick Rounds (4 / 8 / 16)"]
    B -->|"Join Room"| D["Enter Nickname + 6-Digit Join Code"]
    B -->|"Solo Play"| E["Auto-Create Solo Room & Start Immediately"]
    C --> F["Waiting Room /room/:roomCode/waiting"]
    D --> F
    F -->|"2–4 Players Seated, Host Clicks Start"| G["Live Table /room/:roomCode/table"]
    E --> G
    G --> H["Deal → Turn Loop / Reactions → Timeout Auto-Play"]
    H -->|"Hu or Exhaustive Draw"| I["Round Settlement Modal (Open Hands + Bonus Tile + Ledger)"]
    I -->|"More Rounds Left, Host Advances"| H
    I -->|"Final Round Completed"| J["Match Summary Leaderboard (Total / Hu / Discard Loss / Wins)"]
```

---

## 4. Pages & Feature Breakdown

### 4.1 Dongfeng Hall Lobby (`/`)

- **Nickname Input**: Required display name used across seats, settlement ledgers, and rankings.
- **Match Length Selector**: Choose between `4`, `8` (default), or `16` rounds per match.
- **Three Entry Actions**:
  - **Create Room**: Generates an internal Snowflake room code and a 6-digit public join code, seats the creator as Host at seat 0, and navigates to the waiting room.
  - **Join Room**: Opens a 6-digit numeric room-code modal and seats the player in the next open slot.
  - **Solo Play**: Creates a solo-mode room and launches directly onto the live table.

### 4.2 Waiting Room (`/room/:roomCode/waiting`)

- Displays the **6-digit join code**, planned total rounds, seated count (`X/4`), and four seat cards with nickname, online indicator, and host badge.
- Subscribes to `room.snapshot` over WebSocket so joins, leaves, and online changes reflect in real time.
- **Room Controls**:
  - **Start Match** (Host only, enabled when `≥ 2` players are seated): Broadcasts `room.match_started` and transitions all connected clients to the live table.
  - **Leave Room** (any seated player while waiting): Vacates the seat; if the host leaves while other players remain, host ownership automatically transfers to the next seated player (otherwise the room closes).
  - **Dismiss Room** (Host only): Closes the room, broadcasts `room.dismissed`, and returns everyone to the lobby.

### 4.3 Live Table (`/room/:roomCode/table`)

- **Top Status Banner**: Displays join/room code, round progress (e.g., `Round 3/8`), network status, current phase label, remaining wall count, live countdown, and latest event announcement.
- **Dongfeng Table UX**:
  - **Relative Seat Perspective**: Every player always sees themselves at the bottom seat, with other active seats arranged clockwise at Right, Top, and Left.
  - **Discard Rivers & Exposed Melds**: Dedicated per-seat discard zones and full-face displays of exposed Pong / Ming Kong / An Kong / Bu Kong groups.
  - **Smart Hand & Motion**: Hand tiles auto-sort in standard order (`Characters → Dots → Bamboos → Winds → Dragons`). During your turn, the newly drawn tile is visually separated and highlighted; discarding plays a smooth flying-tile animation from hand to discard river.
  - **Contextual Action Bar**: Surfaces only valid actions (`Kong`, `Pong`, `Hu`, `Pass`) at the right moment.
  - **Tenpai Wait Hint Lightbulb**: Lights up automatically whenever your hand is ready to win (Tenpai). Tapping it reveals **every winning tile, pattern & multiplier, and remaining unseen tile count**.
  - **Reconnect Overlay**: Alerts players on WebSocket disconnects and seamlessly restores the latest server-projected snapshot upon reconnection.

<p align="center">
  <img src="./assets/table-3d-preview.png" alt="Pseudo-3D Dongfeng Hall Live Table & Tenpai Wait Hints" width="560" />
</p>
<p align="center">
  <img src="./assets/landscape-preview.png" alt="Mobile Landscape 16:9 Adaptive 3D Table" width="560" />
</p>

### 4.4 Round Settlement Modal (`RoundResultModal`)

Presented when a round reaches the `settling` phase (win or exhaustive draw):

- **Outcome Banner**: Winner(s) and win method (Self-Draw, Discard Win, Multi-Hu, Robbing Added Kong, or Exhaustive Draw).
- **Full Table Hand Reveal**: Lists all active seats (Self → Right → Top → Left) with exposed melds, concealed tiles, and highlighted winning tile.
- **Bonus Tile & Pattern Info**: Shows the flipped Bonus Tile (`Ma`), highest pattern name, and applied multiplier.
- **4-Column Score Ledger**: Breaks down **Kong Score**, **Hu Score**, **Round Total**, and **Cumulative Match Score** per player.
- **Next Round Trigger**: Host invokes `POST /api/rooms/:roomCode/rounds/next` to deal the next round or finalize the match.

<p align="center">
  <img src="./assets/settlement-3d-preview.png" alt="Round Settlement Modal & Score Ledger" width="560" />
</p>

### 4.5 Match Summary Leaderboard (`MatchSummaryPage`)

Displayed once all scheduled rounds conclude:

- Ranks all players by cumulative match score descending, highlighting the champion.
- Displays **Total Score, Hu Count, Discard-Loss Count, and Rounds Won** (with additional backend analytics already tracked for Self-Draw count, Big Hu count, Robbing Kong wins, and score breakdowns by Hu / Kong / Follow-Dealer).

### 4.6 Built-In UI Preview Routes

Static showcase routes are bundled for design review and UI inspection without requiring a live match:

- `/hall` — Interactive Dongfeng table preview
- `/hall/settle` — Round settlement modal showcase
- `/hall/finish` — Match-end leaderboard showcase

---

## 5. Private Mahjong Rules & Scoring Specification

### 5.1 Tile Set & Dealing

- **136 Standard Tiles**:
  - Characters (`1W`–`9W`), Bamboos (`1T`–`9T`), Dots (`1B`–`9B`) — 4 copies each
  - Winds (`East`, `South`, `West`, `North`) & Dragons (`Red`, `Green`, `White`) — 4 copies each
- **Opening Deal**: The dealer receives **14 tiles** and acts first; all other active seats receive **13 tiles**. Remaining tiles form the wall.
- **Exhaustive Draw (Liuju)**: Triggered when the wall reaches `0` tiles. No Hu points are awarded, while **already-accumulated Kong and Follow-Dealer points are preserved**.

### 5.2 Legal Actions & Reaction Arbitration

- **No Chi**: This Private Mahjong ruleset allows only **Pong, Ming Kong, An Kong, Bu Kong, Hu, and Pass**.
- **Win Off Any Opponent**: Once in Tenpai, a player may claim Hu on a matching discard from any other active player.
- **Priority Resolution**:
  - Action priority: `Hu (3)` > `Ming Kong (2)` > `Pong (1)` > `Pass (0)`.
  - **Multi-Hu**: Multiple players claiming Hu on the same discard **all win simultaneously**.
  - **Tie-Breaking**: Equal-priority non-Hu claims resolve clockwise starting from the discarder's next active seat.
  - **Robbing an Added Kong (`qiang_bugang`)**: When a player upgrades an exposed Pong to a Bu Kong, opponents who can win on that tile enter a reaction window. If claimed, the server **rolls back the Kong meld to a Pong and reverts that Kong's points**, and the Kong player **compensates full-table Hu points** (`HuUnit × (activeSeats - 1)`) to each winner.

### 5.3 Base Score & Bonus Tile (Ma)

Each winning unit starts from:

$$\text{BaseScore} = 1 + \text{BonusScore}(\text{BonusTile})$$

| Bonus Tile | `BonusScore` | `BaseScore` |
| --- | --- | --- |
| `1W` / `1T` / `1B` | `+10` | `11` |
| `2`–`5` Suited Tiles & All Honor Tiles (Winds/Dragons) | `+5` | `6` |
| `6` Suited Tiles | `+6` | `7` |
| `7` Suited Tiles | `+7` | `8` |
| `8` Suited Tiles | `+8` | `9` |
| `9` Suited Tiles | `+9` | `10` |

### 5.4 Winning Patterns & Multipliers

The engine evaluates standard hands (`4 melds + 1 pair`) and special hands (Seven Pairs, Thirteen Orphans). When multiple patterns/conditions qualify, **only the highest multiplier applies (non-stacking)**:

| Pattern / Condition | Code | Multiplier | Criteria |
| --- | --- | --- | --- |
| **Thirteen Orphans** | `shisanyao` | **13x** | Concealed hand containing all 13 terminals & honors plus 1 duplicate (14 tiles) |
| **Heavenly Win (Tian Hu)** | `tian_hu` | **10x** | Dealer wins on opening 14 tiles with zero discards on table |
| **Earthly Win (Di Hu)** | `di_hu` | **10x** | Non-dealer self-draw wins with zero discards on table and no melds |
| **Big Four Winds (Si Xi)** | `si_xi` | **2x** | At least 3 copies each of East, South, West, and North |
| **Big Three Dragons (San Yuan)** | `san_yuan` | **2x** | At least 3 copies each of Red, Green, and White |
| **Seven Pairs (Qi Xiao Dui)** | `qi_xiao_dui` | **2x** | Concealed hand forming 7 distinct pairs |
| **Half Flush (Hun Yi Se)** | `hun_yi_se` | **2x** | Single numbered suit combined with honor tiles |
| **All Triplets (Peng Peng Hu)** | `pengpenghu` | **2x** | All melds are triplets/kongs plus 1 pair |
| **Kong Bloom (Gang Shang Hua)** | `gang_shang_hua` | **2x** | Self-draw win immediately after drawing a Kong replacement tile |
| **Post-Kong Discard** | `gang_hou_dian_pao` | **2x** | Opponent wins off the tile discarded right after a Kong |
| **Normal Win** | `normal` | **1x** | Standard 4 melds + 1 pair |

### 5.5 Win Payout Matrix

Let $\text{HuUnit} = \text{BaseScore} \times \text{AppliedMultiplier}$:

| Payment Type | Payer Relationship | Score Delta |
| --- | --- | --- |
| **Self-Draw (`zimo`)** | Every other active seat pays 1 unit | Winner `+(activeSeats - 1) × HuUnit`; others `-HuUnit` (Solo mode simulates 4 seats: `+3 × HuUnit`) |
| **Discard / Multi-Hu (`dianpao` / `multi_hu`)** | Discarder pays 1 unit to each winner | Each winner `+HuUnit`; discarder `-winnerCount × HuUnit` |
| **Robbing Bu Kong (`qiang_bugang`)** | Kong player covers all shares | Each winner `+(activeSeats - 1) × HuUnit`; Kong player pays total |

### 5.6 Kong Points & First-Round Follow-Dealer

- **Kong Scoring** (tracked separately and folded into round totals):
  - **An Kong (Concealed)**: `2` pts from every other active seat (`+6` in Solo mode).
  - **Bu Kong (Added)**: `1` pt from every other active seat (`+3` in Solo mode; reverted if robbed).
  - **Ming Kong (Exposed)**: `3` pts paid solely by the discarder.
- **First-Round Follow-Dealer**:
  - If every non-dealer's very first discard matches the dealer's first discard in sequence—without being interrupted by any Pong, Kong, or Hu—once the final reaction window clears safely, **the dealer pays `1` pt to each non-dealer**.

### 5.7 Dealer Rotation

- Standard single-winner round: **Winner** becomes next dealer.
- Multi-Hu off discard: **Discarder** becomes next dealer.
- Exhaustive Draw (Liuju): **Current dealer retains** dealership.

### 5.8 Timeout Auto-Play & Room Expiration

- **Acting Timeout (`30s`)**: Automatically discards the first tile in the active player's concealed hand.
- **Responding Timeout (`10s`)**: Automatically submits `pass` for all unresponsive candidate seats and resolves the window.
- **Expired Room Cleanup**: A background sweeper runs every `10 minutes` and closes any room open for more than `24 hours`.

---

## 6. Product Roadmap

| Phase | Milestone | Planned Scope |
| --- | --- | --- |
| **Phase 1 (Done)** | Complete Private Mahjong Web Experience | Lobby/Waiting/Table/Settlement/Summary, 2–4 player & Solo modes, full Private Mahjong rules, Tenpai hints, MySQL recovery, action logs, Docker/Nginx deployment |
| **Phase 2 (Planned)** | Experience & Replay Polish | Interactive round replay UI powered by `/rounds/:roundIndex/log`, selectable tile themes (`default` / `majsoul` / `svg` / `transparent` assets bundled), sound effects & voice callouts |
| **Phase 3 (Planned)** | Multi-Variant & Multi-Platform | Pluggable rule strategy interface for custom gameplay modes and Desktop PC, iOS, and Android clients sharing the same backend protocol |

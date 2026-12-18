<div align="center">

# 🀄 Maja · Dongfeng Hall

**A Real-Time Online Private Mahjong Platform Built with Go + React + WebSocket**

[简体中文](./README.md) | **English**

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-1.12-008ECF?logo=go&logoColor=white)](https://gin-gonic.com/)
[![GORM](https://img.shields.io/badge/GORM-1.31-38BDF8)](https://gorm.io/)
[![React](https://img.shields.io/badge/React-18.3-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-5.4-646CFF?logo=vite&logoColor=white)](https://vitejs.dev/)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)

[Overview](#-overview) · [Screenshots](#-screenshots) · [Key Features](#-key-features) · [Documentation](#-documentation) · [Quick Start](#-quick-start) · [Deployment](#-production-deployment) · [Roadmap](#-roadmap)

</div>

---

## 📖 Overview

**Maja (Dongfeng Hall / SGMAJA)** is a real-time multiplayer online Mahjong platform engineered around a **server-authoritative state machine** and **per-player WebSocket snapshot projection**.

Designed with strict separation between the **rules engine, room runtime, real-time transport, and storage layer**, the architecture is built to expand across **PC, Web, iOS, and Android** clients as well as multiple custom game rule variants. The current release delivers a complete **pseudo-3D adaptive Web client** (supporting desktop widescreen, mobile portrait, and automatic mobile landscape modes) and an end-to-end **Private Mahjong** gameplay experience.

Players can jump in straight from a browser—either creating a private 6-digit room for 2–4 friends (with pre-game seat picking, 8 unique abstract avatars, and live table chat) or launching an instant solo session scored against a full 4-seat table.

---

## 🖼️ Screenshots

<div align="center">
<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/table-3d-preview.png" alt="Pseudo-3D Dongfeng Hall Table, Standing Side Hands & Live Chat Bubble" width="420" />
      <br />
      <sub><b>Pseudo-3D Table · Standing Side Hands, Tenpai Hints & Chat Bubbles</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/landscape-preview.png" alt="Mobile Landscape 16:9 Adaptive 3D Table" width="420" />
      <br />
      <sub><b>Mobile Landscape · 16:9 Widescreen Table & Floating Corner HUDs</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/lobby-preview.png" alt="Dongfeng Hall Lobby & 8 Unique Abstract Avatars Picker" width="420" />
      <br />
      <sub><b>Lobby · 3D Hero Tiles & 8 Unique Abstract Avatars</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/settlement-3d-preview.png" alt="Round Settlement Modal & Score Ledger" width="420" />
      <br />
      <sub><b>Round Settlement · Open Hands, Bonus Tile & 4-Column Ledger</b></sub>
    </td>
  </tr>
</table>
</div>

---

## ✨ Key Features

- **Complete Private Mahjong Engine**
  - Standard 136-tile wall (Characters / Bamboos / Dots 1–9, Winds, Dragons), **Pong & Kong only (no Chi)**, winning off any opponent's discard once in Tenpai.
  - Complete action flow: **Pong, Exposed Kong (Ming Kong), Concealed Kong (An Kong), Added Kong (Bu Kong), Self-Draw Win (Zimo), Discard Win (Dianpao), Multi-Hu (Multiple Winners), Robbing an Added Kong (Qiang Bu Gang with automatic meld/score rollback & full-table compensation), and Exhaustive Draw (Liuju)**.
  - Rich custom scoring: **Bonus Tile (Ma) base score**, **First-Round Follow-Dealer**, **Kong Bloom / Post-Kong Discard (2x)**, **Heavenly / Earthly Win (10x)**, **Thirteen Orphans (13x)**, and **All Triplets / Half Flush / Seven Pairs / Big Three Dragons / Big Four Winds (2x)** (highest multiplier applies).
- **Flexible Multiplayer, Seat Picking & Unique Avatars**
  - **Private Room Mode**: Create 4 / 8 / 16-round matches with a 6-digit join code and start with any 2–4 players; in the waiting room, players can **freely click empty seats to switch positions** (East / South / West / North) before the match begins.
  - **8 Unique Abstract Funny Avatars**: Pick from 8 quirky abstract avatars in the lobby or waiting room (Derpy Duck, Confused Cat, Lucky Frog, Winning Shiba, Night-Owl Panda, Tile-Sneak Hamster, Alien Sparrow, Salted Fish King). Each avatar is unique per room with real-time lock states, and unassigned players automatically receive an available random avatar on entry.
  - **Solo Mode**: One-click instant match with full 4-player table score scaling for practice and rule testing.
  - **Per-Seat Perspective Projection**: The server builds a tailored `table.snapshot` for every connected player—hiding opponents' concealed hands while pushing legal actions and live **Tenpai wait & remaining tile hints**.
- **Fault-Tolerant Runtime & Crash Recovery**
  - **Per-Room Serialized Mutation + Versioned Timers**: Automatic discard after 30s in the acting phase and automatic pass after 10s in the responding phase, guarded by optimistic timer versions to eliminate race conditions.
  - **Seamless Reconnection & Restart Recovery**: Session tokens, rooms, active round states, and timeout plans are persisted in MySQL so active matches survive server restarts and re-arm timers automatically. Stale rooms open for over 24 hours are swept automatically.
  - **Full Action Audit Log**: Every round records its initial opening snapshot plus a sequenced log of player, timeout, and system events for replay and auditing.
- **Pseudo-3D Adaptive Table UI & Live Interaction**
  - **Pseudo-3D Visuals & Multi-Orientation Adaptive Layout**: Sculpted walnut table rim, crisp SVG porcelain 3D tiles, upright 3D standing opponent side hands, glowing center digital compass, latest-discard beacon, flying discard animations, and dramatic call stamp effects—fluidly adapting across **desktop widescreen, mobile portrait, and automatic mobile landscape (16:9 floating corner HUDs)**.
  - **Hot-Swappable Table & Tile-Back Themes**: Switch live between 3 table themes (`Emerald Jade`, `Vermilion Lacquer`, `Celadon Salon`) and 3 tile-back finishes (`Jade Green`, `Amber Gold`, `Azure Glaze`) without leaving the match.
  - **Real-Time Table Text Chat**: WebSocket-powered table chat (`player.chat` / `table.chat`) featuring 10 classic quick Mahjong banter phrases, custom messages (up to 60 characters), chat history drawer, unread badge, and floating seat speech bubbles.

---

## 🧭 Documentation

Full bilingual documentation covering product design, gameplay rules, and technical implementation:

| Document | English | 简体中文 | Description |
| --- | --- | --- | --- |
| **Project README** | [README_EN.md](./README_EN.md) | [README.md](./README.md) | Overview, quick start, and production deployment |
| **Product Documentation** | [docs/PRODUCT_EN.md](./docs/PRODUCT_EN.md) | [docs/PRODUCT.md](./docs/PRODUCT.md) | Product positioning, user flows, UI capabilities, and full Private Mahjong rules |
| **Technical Documentation** | [docs/TECHNICAL_EN.md](./docs/TECHNICAL_EN.md) | [docs/TECHNICAL.md](./docs/TECHNICAL.md) | System architecture, state machine engine, concurrency/timers, API/WS protocol, DB & frontend |
| **Local Startup Notes** | — | [START.md](./START.md) | Local dev scripts and Docker quick reference (ZH) |
| **Database Schema** | [docs/db/create.sql](./docs/db/create.sql) | [docs/db/create.sql](./docs/db/create.sql) | Reference MySQL DDL (also auto-created & auto-migrated on startup) |

---

## 🏛️ Architecture Overview

```mermaid
flowchart LR
    Client["Web Client<br/>React 18 + TypeScript + Vite"]
    Nginx["Nginx Reverse Proxy<br/>Static Assets /api /ws"]

    subgraph Server["Go Backend (Gin + gorilla/websocket)"]
        HTTP["HTTP REST API<br/>Create / Join / Seat & Avatar / Start / Logs"]
        WS["WebSocket Hub & Handler<br/>Seat Projection / Live Chat / Broadcast / Reconnect"]
        Service["RoomService & SessionService<br/>Room Lifecycle / Settlement / Audit Log"]
        Runtime["RoomRuntime Registry<br/>Per-Room Mutex / Versioned Timers"]
        Engine["Engine & Rules<br/>Dealing / Arbitration / Hu & Waits / Scoring"]
    end

    DB[("MySQL (GORM)<br/>Rooms / Runtime / Sessions / Results / Logs")]

    Client <-->|"HTTP / WS"| Nginx
    Nginx <--> HTTP
    Nginx <--> WS
    HTTP --> Service
    WS <--> Service
    Service <--> Runtime
    Service --> Engine
    Service <--> DB
```

---

## 🀄 Private Mahjong Rules Snapshot

| Aspect | Implemented Rules |
| --- | --- |
| **Tile Set** | 136 tiles (1–9 Characters / Bamboos / Dots, East/South/West/North Winds, Red/Green/White Dragons × 4) |
| **Legal Actions** | Discard, Pong, Ming Kong, An Kong, Bu Kong, Hu (Self-Draw / Discard / Robbing Bu Kong), Pass; **No Chi** |
| **Reaction Priority** | `Hu (3)` > `Ming Kong (2)` > `Pong (1)` > `Pass (0)`; clockwise tie-breaker; **Multi-Hu supported** |
| **Base & Bonus Tile** | Base unit = `1 + BonusScore` (`1` tile: +10; `2–5` & Honors: +5; `6–9`: face value +6 to +9) |
| **Multipliers** | Thirteen Orphans `13x` · Heavenly/Earthly Win `10x` · Big Four Winds / Big Three Dragons / Seven Pairs / Half Flush / All Triplets / Kong Bloom / Post-Kong Discard `2x` (highest applies) |
| **Kong Scoring** | An Kong: `2` pts per opponent; Bu Kong: `1` pt per opponent (rolled back if robbed); Ming Kong: `3` pts from discarder |
| **Follow Dealer** | If every non-dealer matches the dealer's first discard on turn 1 without interruption, dealer pays `1` pt to each non-dealer |
| **Timeouts** | `30s` auto-discard during acting phase; `10s` auto-pass during responding phase |

> See [Product Documentation (docs/PRODUCT_EN.md)](./docs/PRODUCT_EN.md) for complete scoring formulas, dealer rotation, and edge cases.

---

## 🚀 Quick Start

### Prerequisites

- **Go** `1.26+`
- **Node.js** `18+` (with npm)
- **MySQL** `8.0+` (optional: if `MAJA_MYSQL_DSN` is omitted, the backend runs cleanly in in-memory mode)

### 1. Configure Environment Variables

Copy the example `.env` file in the repository root and configure your MySQL DSN:

```bash
cp .env.example .env
```

Example `.env`:

```env
# Backend listen address (web/vite.config.ts dev proxy defaults to 127.0.0.1:1127)
PORT=:1127

# MySQL DSN (the server auto-creates the database and migrates all 7 tables on startup)
MAJA_MYSQL_DSN=root:password@tcp(127.0.0.1:3306)/maja?charset=utf8mb4&parseTime=True&loc=Local
```

> 💡 **Note**: The Go fallback default for `PORT` is `:8080`, while `web/vite.config.ts`, `docker-compose.yml`, and `deploy/nginx/maja.conf` default to `1127`. For seamless local dev, set `PORT=:1127` in `.env` (or update the proxy target in `web/vite.config.ts`).

### 2. One-Command Local Launch

- **macOS / Linux**:

```bash
chmod +x start.sh
./start.sh
```

- **Windows**:

```bat
start.bat
```

Open `http://127.0.0.1:5173/` in your browser to enter Dongfeng Hall.

### 3. Run Frontend & Backend Separately

```bash
# Terminal 1: Start Go backend
GO111MODULE=on go run ./cmd/server

# Terminal 2: Start React frontend
cd web
npm install
npm run dev -- --host 127.0.0.1 --port 5173
```

### 4. Run Tests

```bash
# Backend unit tests (engine, rules, runtime, service, HTTP/WS transport, store)
GO111MODULE=on go test ./...

# Frontend unit tests (Vitest + Testing Library)
cd web && npm test -- --run
```

---

## 🐳 Production Deployment

The repository ships with a multi-stage `Dockerfile`, `docker-compose.yml`, Nginx reverse-proxy template, and a frontend deployment script.

### Backend (Docker Compose)

```bash
# 1. Prepare production .env (use host.docker.internal if MySQL runs on the same host)
# 2. Build and start the container (mapped to host port 1127)
docker compose up -d --build

# 3. Verify health check (returns "ok")
curl http://127.0.0.1:1127/health
```

### Frontend & Nginx Reverse Proxy

```bash
# Pull latest changes, install dependencies, build web/dist, and rsync to /var/www/maja/dist
./deploy-web.sh
```

Install [deploy/nginx/maja.conf](./deploy/nginx/maja.conf) into your Nginx config directory (e.g. `/etc/nginx/conf.d/maja.conf`) so `/api/` and `/ws/` (with WebSocket `Upgrade` headers) proxy to `http://127.0.0.1:1127`, then reload Nginx:

```bash
sudo nginx -t && sudo nginx -s reload
```

---

## 📂 Project Structure

```text
maja/
├── cmd/server/                 # Backend entrypoint (config, MySQL, Hub, Gin router)
├── internal/
│   ├── config/                 # .env and environment variable loader
│   ├── domain/                 # Core domain entities (Room, RoundState, HandState, Action, Result)
│   ├── rules/                  # Atomic rule checks (Pong, Kong, Priority, Liuju)
│   ├── engine/                 # Round state machine (dealing, reactions, Hu/Tenpai, scoring)
│   ├── runtime/                # Per-room concurrency container & versioned timeout scheduler
│   ├── service/                # Room/session/game orchestration, Snowflake IDs, replay logs
│   ├── store/                  # GORM MySQL repository & 7 table models
│   └── transport/
│       ├── http/               # Gin REST API router and handlers
│       └── ws/                 # WebSocket Hub, connection handler, and per-seat snapshot builder
├── web/                        # React 18 + TypeScript + Vite frontend application
│   ├── public/                 # Standard SVG tile faces (mahjong-svg/) & 8 abstract avatars (avatars/)
│   └── src/
│       ├── app/                # Router, local session & table/tile-back theme context
│       ├── components/         # Pseudo-3D table, standing side hands, live chat, avatar picker, theme modal & settlement
│       ├── lib/                # REST API and WebSocket client helpers
│       ├── pages/              # Lobby, waiting room (seat & avatar picking), live table, and preview pages
│       ├── styles/             # Pseudo-3D visual themes, table skins & portrait/landscape responsive styles
│       ├── test/               # Vitest frontend test suite
│       └── types/              # Shared TypeScript protocol definitions
├── deploy/nginx/maja.conf      # Production Nginx reverse-proxy template
├── docs/                       # Product docs, technical docs, screenshots & SQL schema
├── Dockerfile                  # Multi-stage Go container image
├── docker-compose.yml          # Backend Docker Compose definition
├── deploy-web.sh               # One-click frontend build & rsync script
├── start.sh / start.bat        # Local dev launch scripts for macOS/Linux and Windows
└── README.md / README_EN.md    # Bilingual project introduction
```

---

## 🗺️ Roadmap

- [x] End-to-end Web multiplayer gameplay (create/join/waiting/table/round settlement/match summary)
- [x] Full-site pseudo-3D adaptive table UI (desktop widescreen, mobile portrait & automatic mobile landscape) with hot-swappable table & tile-back themes
- [x] Pre-game free seat picking, 8 unique per-room abstract avatars & real-time table text chat (quick banter phrases + custom speech bubbles)
- [x] Complete Private Mahjong engine (Pong/Kong/Hu, Multi-Hu, Robbing Bu Kong, Bonus Tile, Follow-Dealer, Big Hand multipliers, Tenpai wait hints)
- [x] Solo practice mode with full 4-seat scoring
- [x] MySQL persistence, restart recovery, and sequenced per-round action logs
- [x] Docker + Nginx production deployment pipeline
- [ ] Pluggable multi-variant rule engines for extensible gameplay modes
- [ ] Interactive match replay viewer powered by `/api/rooms/:roomCode/rounds/:roundIndex/log`
- [ ] Table sound effects and Pong / Kong / Hu voice callouts
- [ ] Multi-platform expansion (Desktop PC, iOS, Android clients)

---

## 👤 Author

- **chase**

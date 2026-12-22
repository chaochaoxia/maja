<div align="center">

<img src="./web/public/brand-icon.png" alt="Maja · Saigou Hongzhong" width="96" />

# 🀄 Maja · Saigou Hongzhong (塞狗红中)

**A Cross-Platform Real-Time Online Private Mahjong Platform Built with Go + React + WebSocket + Tauri 2.0**

[简体中文](./README.md) | **English**

[![Release](https://img.shields.io/badge/Version-v1.0.0-D97706?style=flat)](https://github.com/chaochaoxia/maja/releases/tag/v1.0.0)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-1.12-008ECF?logo=go&logoColor=white)](https://gin-gonic.com/)
[![GORM](https://img.shields.io/badge/GORM-1.31-38BDF8)](https://gorm.io/)
[![React](https://img.shields.io/badge/React-18.3-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-5.4-646CFF?logo=vite&logoColor=white)](https://vitejs.dev/)
[![Tauri](https://img.shields.io/badge/Tauri-2.0-FFC131?logo=tauri&logoColor=black)](https://v2.tauri.app/)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)

[Overview](#-overview) · [v1.0.0 Highlights](#-v100-key-features) · [Screenshots](#-screenshots) · [Dual Rulesets](#-dual-gameplay-rules-snapshot) · [Level System](#-lv1lv10-level--abstract-title-system) · [Multi-Platform Builds](#-multi-platform-clients--packaging) · [Quick Start](#-quick-start) · [Deployment](#-production-deployment)

</div>

---

## 📖 Overview

**Maja · Saigou Hongzhong (塞狗红中 / SGMAJA)** is a cross-platform real-time multiplayer Mahjong platform running on **Web, iOS (PWA), macOS, Windows, and Android**, powered by a **server-authoritative state machine** and **per-player WebSocket snapshot projection**.

Engineered with strict decoupling across its **dual ruleset engines, account & EXP progression service, room concurrency runtime, real-time transport, and MySQL persistence**, the platform features the signature **Saigou Hongzhong** meme-art identity (cross-eyed husky chomping a Red Dragon tile), a pseudo-3D adaptive table UI, and two fully isolated gameplay modes: **Classic Dongfeng (136 tiles)** and **Hongzhong Wildcard (112 tiles)**.

---

## 🖼️ Screenshots

<div align="center">
<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/table-3d-preview.png" alt="Pseudo-3D Table, Standing Side Hands & Live Chat Bubble" width="420" />
      <br />
      <sub><b>Pseudo-3D Table · Standing Side Hands, Visual Tile Tenpai Hints & Chat Bubbles</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/landscape-preview.png" alt="Mobile Landscape 16:9 Adaptive 3D Table" width="420" />
      <br />
      <sub><b>Mobile Landscape · 16:9 Widescreen Table & Floating Corner HUDs</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/lobby-preview.png" alt="Saigou Hongzhong Lobby & 3D Hero Tiles" width="420" />
      <br />
      <sub><b>Game Lobby · 3D Hero Tiles, Ruleset Switcher & Avatar Preview</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/settlement-3d-preview.png" alt="Round Settlement Modal & Score Ledger" width="420" />
      <br />
      <sub><b>Round Settlement · Open Hands, Bonus/Bird Tiles, 4-Column Ledger & EXP Level-Up</b></sub>
    </td>
  </tr>
</table>
</div>

---

## ✨ v1.0.0 Key Features

- **Dual Isolated Mahjong Engines (Classic Dongfeng & Hongzhong Wildcard)**
  - **Classic Dongfeng (136 tiles)**: Standard 136-tile wall (Characters/Bamboos/Dots + Winds + Dragons), **Pong & Kong only (no Chi)**, full Pong/Ming/An/Bu Kong, Self-Draw, Discard Win, Multi-Hu, Robbing Bu Kong (with automatic rollback & full compensation), Bonus Tile base score, First-Round Follow-Dealer, and big-hand multipliers.
  - **Hongzhong Wildcard (112 tiles · Self-Draw Only)**: Removes Winds, Green Dragon, and White Dragon, keeping 3 suits + 4 wildcard Red Dragons (`中`). Supports **4-Hongzhong instant win on your turn**, **secondary confirmation before discarding Hongzhong (never Pong/Kongable)**, **8-Bird draw (fresh 112-tile shuffle if wall < 8; hits on 1/5/9/Hongzhong)**, **1× with Hongzhong / 2× without Hongzhong**, and **`任意` (Any) Tenpai collapse**.
  - **Unobtrusive Tenpai Bulb & Live Discard Preview**: Lights up the Tenpai indicator with wait count without auto-popping overlays; selecting any tile in a 14-tile hand previews resulting waits using **real Mahjong tile graphics**, with acting-phase **Pass (`过`)** support.
- **Dual Account & Guest Auth, Full Room Lifecycle & LV.1–LV.10 Progression**
  - **Zero-Scroll Modal Auth & Logout**: Modal `Login / Guest Entry / Register` flows with zero portrait scroll, plus full logout support.
  - **Owner Transfer, Early Match Finish & All-Player Continue Vote**: Room owners can **transfer ownership**, **finish a match early** after any round to view final rankings, and propose **+4 / +8 / +16 extra rounds** that resume immediately with cumulative scores once all seated players agree.
  - **Custom Base64 Avatars & Read-Only Public Player Cards**: Upload cropped local images (≤ 200KB Base64) or pick from 8 funny abstract avatars with live circular preview; inspect other players via read-only cards exposing strictly avatar, nickname, level, and title.
- **Zero-Overlap 3D Table, Tiered Call/Win VFX & Sculpted Action Seals**
  - **Compass-Hugging Zero-Overlap Discard Rivers**: Adaptive 3×3 CSS grid (`12×2` top/bottom + `6×4` landscape sides / `3×8` portrait & desktop sides) growing outward from the center compass with enlarged, crisp discard tiles and zero overlap across every viewport.
  - **LV.1–LV.10 Tiered Call & Win VFX**: 5 visual tiers (T0–T4 including LV.9 Aurora & LV.10 Imperial Gold beams, crisp Pong/Kong seals, full title banners on Discard Win / Self-Draw, tap-to-skip settlement delay, `Fancy / Simple / Off` quality toggle, and interactive **Preview VFX** in the Level Gallery) paired with sculpted jade/gold/crimson action buttons.
  - **Hot-Swappable Themes**: Switch live between 3 table themes (`Emerald Jade`, `Vermilion Lacquer`, `Celadon Salon`) and 3 tile-back finishes (`Jade Green`, `Amber Gold`, `Azure Glaze`).
- **Full Table Audio Engine: 3 Dialects, Guochao BGM & Voice Banter**
  - **Web Audio Physical Table SFX**: Tile selection clicks, draw slides, mahogany discard slaps, Pong/Kong clacks, win fanfares, Tenpai chimes, and urgent countdown ticks.
  - **3-Dialect Tile & Call Voice Packs**: Complete 39-clip packs for **Mandarin**, **Cantonese**, and **Teochew (Shantou accent with commanding deep-tail callouts)**, with iOS Safari/PWA gesture unlock.
  - **3 Seamless Guochao BGM Tracks + Auto-Ducking**: **Saigou Feast (default)**, **Hongzhong War Drum**, and **Night Market Mahjong**—automatically ducking when voices speak, pausing when backgrounded, with **independent SFX & BGM toggles and volume sliders**.
  - **10 Voiced Quick-Chat Phrases**: Expressive Mandarin & fast-paced Cantonese voice banter with animated speaker bubbles and history replay buttons.
- **Fault-Tolerant Runtime, Mobile Reconnect & Dual-Source Auto-Updates**
  - **Per-Room Serialized Lock & Versioned Timers**: 30s auto-discard / 10s auto-pass, 9 MySQL tables, full crash recovery, and 24-hour stale room sweeping.
  - **iOS Background Resume & Expired Room Guard**: Resilient WebSocket backoff reconnect + foreground recovery + automatic expired-room detection.
  - **Cross-Platform Packaging & Auto-Updater (`v1.0.0`)**: **Web SPA**, **iOS standalone PWA**, plus **Tauri 2.0** builds for **macOS (`.dmg`)**, **Windows (`.exe`/`.msi`)**, and **Android (signed `.apk`)**, with private-server-first `/downloads/latest.json` + GitHub Releases fallback auto-updating for desktop apps.

---

## 🀄 Dual Gameplay Rules Snapshot

| Aspect | Classic Dongfeng (`classic`) | Hongzhong Wildcard (`hongzhong`) |
| --- | --- | --- |
| **Tile Wall** | 136 tiles (3 suits 1–9 + Winds + Dragons) | 112 tiles (3 suits 1–9 + 4 Wildcard Red Dragons) |
| **Winning** | Self-Draw / Discard / Multi-Hu / Robbing Bu Kong (no Chi) | **Self-Draw only**; 4 Hongzhong in hand on your turn wins instantly |
| **Hongzhong Rule** | Regular Dragon tile | Wildcard substitute; **cannot be Pong/Konged**; discarding requires confirmation |
| **Bonus / Birds** | 1 Bonus tile (`1`: +10, `2–5`/Honors: +5, `6–9`: +6~9) | **8 Birds** (fresh 112-tile deck if wall < 8); `1/5/9/Hongzhong` = +1 pt each |
| **Multipliers** | Thirteen Orphans `13×`, Heavenly/Earthly `10×`, Big Hands/Kong Bloom `2×` (max applies) | All big hands `1×`; **With Hongzhong `1×`, Without Hongzhong `2×`** |
| **Follow Dealer** | Enabled (dealer pays `1` pt per opponent) | Disabled |
| **Kong & Timeouts** | An Kong `2`/opp · Bu Kong `1`/opp · Ming Kong `3`/discarder · `30s`/`10s` | Same |

---

## 🏆 LV.1–LV.10 Level & Abstract Title System

Logged-in accounts earn **+1 EXP per settled round** and **+1 bonus EXP for winning a Hu** (max +2 EXP/round), unlocking escalating glowing badges and animated avatar rings:

| Level | Title (ZH) | Total EXP | Visual Tier |
| :---: | --- | :---: | --- |
| **LV.1** | 纯血大冤种 | 0 | Slate Stone |
| **LV.2** | 麻将绝缘体 | 30 | Bamboo Jade |
| **LV.3** | 见牌就碰怪 | 80 | Celadon Cyan |
| **LV.4** | 已读乱胡王 | 160 | Sapphire Star · Glowing Ring |
| **LV.5** | 暗中扣牌鼠 | 280 | Imperial Purple · Pulse Ring |
| **LV.6** | 红中批发商 | 450 | Amber Gold · Sheen Badge |
| **LV.7** | 牌桌土匪头 | 680 | Crimson Flame · Dual Ring |
| **LV.8** | 发牌机亲戚 | 980 | Radiant Emerald Gold |
| **LV.9** | 人形自走挂 | 1400 | Aurora Prism · Rotating Halo |
| **LV.10** | 万物皆可胡 | 2000 | Supreme Gold Crown · Full-Card Glow |

---

## 📱 Multi-Platform Clients & Packaging

All native apps reuse `web/` and `src-tauri/` with the backend URL injected via `VITE_API_BASE_URL` (`web/.env.desktop` is gitignored so private server addresses are never committed).

```bash
# Local desktop/mobile server URL config (never committed)
cp web/.env.desktop.example web/.env.desktop
```

| Platform | Output | Build / Install |
| --- | --- | --- |
| **macOS** | `Maja.app` / `Maja_1.0.0_aarch64.dmg` | `npm --prefix web run desktop:build` (dev window: `npm --prefix web run desktop:dev`) |
| **Windows** | `Maja_1.0.0_x64-setup.exe` (Simplified Chinese NSIS) / `.msi` | `npm --prefix web run desktop:build:win` on Windows, or GitHub Actions |
| **Android** | Signed `Maja-1.0.0-android-arm64.apk` | `npm --prefix web run android:init` + `android:build`, or GitHub Actions |
| **iOS** | Standalone PWA | Deploy web build → open in Safari → **Share → Add to Home Screen** |

### GitHub Actions Cloud Build & Dual-Source Auto-Updates (`v1.0.0`)
The web Welcome & Lobby pages include a **Download Client** modal (automatically hidden inside native Tauri apps and standalone PWA) offering both **Nginx `/downloads/` direct download** and **GitHub Releases** mirror links:

1. Add repository secrets **`DESKTOP_API_BASE_URL`**, optional **`DESKTOP_DOWNLOAD_BASE_URL`**, and **`TAURI_SIGNING_PRIVATE_KEY`** under **Settings → Secrets and variables → Actions**.
2. Open **Actions → App Build (Windows, macOS & Android) → Run workflow** (`all`, `android`, `windows`, or `macos`); check `publish_release` (defaults to `v1.0.0`) or push a `v1.0.0` tag to auto-publish standardized assets and signed `latest.json` to [GitHub Releases (v1.0.0)](https://github.com/chaochaoxia/maja/releases/tag/v1.0.0).
3. For fast direct hosting and private-server-first desktop auto-updates, run `./deploy/sync-downloads.sh v1.0.0 http://your-server /var/www/maja/downloads` alongside the `location /downloads/` block in [deploy/nginx/maja.conf](./deploy/nginx/maja.conf).

---

## 🧭 Documentation

| Document | English | 简体中文 | Description |
| --- | --- | --- | --- |
| **Project README** | [README_EN.md](./README_EN.md) | [README.md](./README.md) | Overview, dual rulesets, levels, multi-platform builds & deployment |
| **Product Documentation** | [docs/PRODUCT_EN.md](./docs/PRODUCT_EN.md) | [docs/PRODUCT.md](./docs/PRODUCT.md) | Product positioning, flows, and detailed rules |
| **Technical Documentation** | [docs/TECHNICAL_EN.md](./docs/TECHNICAL_EN.md) | [docs/TECHNICAL.md](./docs/TECHNICAL.md) | Architecture, state machine, concurrency, protocol & DB |
| **Local Startup Notes** | — | [START.md](./START.md) | Local dev scripts and Docker quick reference (ZH) |
| **Database Schema** | [docs/db/create.sql](./docs/db/create.sql) | [docs/db/create.sql](./docs/db/create.sql) | Reference MySQL DDL (9 tables, auto-migrated on startup) |

---

## 🚀 Quick Start

### Prerequisites
- **Go** `1.26+`, **Node.js** `22+`, **MySQL** `8.0+` (optional; falls back to in-memory mode), **Rust** `stable` (for local Tauri builds)

```bash
cp .env.example .env
# macOS / Linux
chmod +x start.sh && ./start.sh
# Windows
start.bat
```

### Run Tests
```bash
GO111MODULE=on go test ./...
cd web && npm test -- --run
```

---

## 🐳 Production Deployment

```bash
# Backend (Docker Compose)
docker compose up -d --build
curl http://127.0.0.1:1127/health

# Frontend + Nginx
./deploy-web.sh
sudo nginx -t && sudo nginx -s reload
```

---

## 🗺️ Roadmap

- [x] End-to-end Web multiplayer & solo gameplay
- [x] Pseudo-3D adaptive table UI (desktop, mobile portrait & landscape) + hot-swappable themes
- [x] **Dual Rulesets**: Classic Dongfeng (136 tiles) + Hongzhong Wildcard (112 tiles, self-draw only, 8 birds)
- [x] **Account / Guest Auth**, Base64 avatar upload preview, profile/password management & read-only public player cards
- [x] **LV.1–LV.10 Abstract Hilarious Title, Tiered Call/Win VFX & Sculpted Action Seals**
- [x] **Logout, Owner Transfer, Early Match Finish & All-Player Continue Vote (`+4/+8/+16` rounds)**
- [x] **Compass-Hugging Zero-Overlap Discard Rivers** (`12×2` + `6×4` landscape / `3×8` portrait & desktop)
- [x] **Full Table Audio System**: Web Audio SFX, 3-dialect voice packs (Mandarin / Cantonese / Teochew), 3 seamless Guochao BGM tracks with auto-ducking & independent controls, and 10 voiced quick-chat banter phrases
- [x] MySQL persistence (9 tables), restart recovery, action logs & 24h stale room cleanup
- [x] **Cross-Platform Packaging & Dual-Source Auto-Updater (`v1.0.0`)**: macOS (`.dmg`), Windows (`.exe`/`.msi`), Android (signed `.apk`), iOS (standalone PWA + background auto-reconnect & expired-room prompt)
- [x] Docker + Nginx production deployment & GitHub Actions cloud builds
- [ ] Interactive match replay viewer powered by `/api/rooms/:roomCode/rounds/:roundIndex/log`
- [ ] Hold-to-record free voice chat (requires HTTPS or native microphone permissions)
- [ ] Native iOS `.ipa` / TestFlight distribution

---

## 👤 Author

- **chase**

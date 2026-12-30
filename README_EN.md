<div align="center">

<img src="./web/public/brand-icon.png" alt="Maja · Saigou Hongzhong" width="96" />

# 🀄 Maja · Saigou Hongzhong

**Cross-platform real-time private Mahjong platform for friends (Web / iOS PWA / Windows / macOS / Android)**

[简体中文](./README.md) | **English**

[![Release](https://img.shields.io/badge/Version-v1.2.0-D97706?style=flat)](https://github.com/chaochaoxia/maja/releases)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![React](https://img.shields.io/badge/React-18.3-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![Tauri](https://img.shields.io/badge/Tauri-2.0-FFC131?logo=tauri&logoColor=black)](https://v2.tauri.app/)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)

</div>

---

## 📋 Release History

### `v1.2.0` — Friends, Real-Time DM, Short Voice & Match Posters
- **Friends & 6-Digit Friend Codes**: Auto-assigns unique 6-digit numeric friend codes to new and existing accounts; real-time username availability check during registration; search & add by friend code or username with request approval and live badge counts.
- **Direct Messaging & 10s Room Invite Popup**: Portrait single-column & landscape two-pane Friends Center supporting text, push-to-talk short voice clips, and clickable room invite cards; global 10-second countdown invite popup with auto room switching and full/in-game/duplicate guards; strict guest isolation.
- **In-Table Push-to-Talk Voice**: Server-side short voice upload with automatic retention cleanup (24h table / 30d DM), compact 38px non-overlapping floating mic button (portrait bottom-left / landscape bottom-right), hold-to-talk & swipe-up-to-cancel HUD, voice bubbles with replay, Android mic permissions, and guest restriction.
- **Friend-Room Bot Fill-In**: Room owners can fill empty waiting-room seats with distinct AI bots (`塞狗肥 / 油 / 头家 / 外省`) and remove them anytime.
- **Personal Match History & Guofeng Posters**: Lobby match history modal with summary KPIs plus pure Canvas 2D shareable Guofeng match poster generation & mobile sharing.
- **Android In-App Update Prompt**: Extended `latest.json` with Android version/APK metadata for silent startup & manual update checks.

### `v1.1.1` — Faster Splash, Release Automation & Android Networking Fix
- Shortened intro animation to 2s and added 7-day Nginx caching for static media assets.
- Added `RELEASE_NOTES.md` auto-sync to GitHub Releases and desktop updater dialogs.
- Fixed Android release APK cleartext traffic policy (`usesCleartextTraffic` + `network_security_config.xml`) resolving `Failed to fetch` on registration/login/WebSocket.

### `v1.1.0` — Solo Bot Mode, Lobby Redesign & Mobile Adaptation
- Added Solo Play with 4 custom bot personas, 3 AI difficulty levels, 18 dialect quick phrases, prop banter, pause/instant finish, and pure in-memory auto-cleanup.
- Redesigned lobby HUD, 2.5D cards, 4 custom vector emblems, 384×384 64-frame sprite splash animation, and borderless `#042921` app icon.
- Optimized portrait/landscape zero-scroll layouts, eliminated session slow SQL via in-memory hit-skip + single-row Upsert, and added dual-source desktop auto-updater.

### `v1.0.0` — Core Dual Rulesets, Social Gamification & Multi-Platform Launch
- **Classic Dongfeng (136 tiles)** & **Hongzhong Wildcard (112 tiles)** engines with customizable room rules, passwords, and online room browser.
- Pseudo-3D table, discard river highlights, swipe-up discard, tenpai indicator, server-side AI trustee, reconnect, continue voting, trilingual voice packs, 3 Guochao BGM tracks, and iOS silent-switch compatibility.
- 4 fun leaderboards, 12 4-tier vector achievement badges, LV.1–LV.10 titles & call VFX, table props, and Admin Console with god-view round replay.

---

## 🚀 Quick Start

```bash
cp .env.example .env
# Start backend + frontend locally
./start.sh

# Run tests & build
GO111MODULE=on go test ./...
npm --prefix web test -- --run && npm --prefix web run build
```

See [README.md](./README.md) for full Chinese documentation, rule tables, multi-platform packaging, and Docker/Nginx deployment details.

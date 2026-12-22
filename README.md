<div align="center">

<img src="./web/public/brand-icon.png" alt="Maja · 塞狗红中" width="96" />

# 🀄 Maja · 塞狗红中

**基于 Go + React + WebSocket + Tauri 2.0 构建的多端实时在线私人麻将对战平台**

**简体中文** | [English](./README_EN.md)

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

[项目介绍](#-项目介绍) · [v1.0.0 亮点](#-v100-核心特性) · [界面预览](#-界面预览) · [双玩法规则](#-双玩法规则速览) · [等级与称号](#-等级与抽象称号体系) · [多端打包与更新](#-多端客户端与打包指南) · [快速开始](#-快速开始) · [生产部署](#-生产部署)

</div>

---

## 📖 项目介绍

**Maja · 塞狗红中（SGMAJA）** 是一款支持 **Web / iOS（PWA）/ macOS / Windows / Android** 全平台运行的实时联机私人麻将对战平台，采用**服务端权威状态机 + WebSocket 按视角快照投影**架构。

项目将**多玩法规则引擎、账号与等级经验体系、房间并发运行时、实时通信与 MySQL 持久化**清晰解耦，围绕「**塞狗红中**」抽象搞笑主题打造了统一的视觉识别（斜眼二哈硬叼红中应用图标）、伪 3D 自适应牌桌以及完整的**经典东风** + **红中百变**双玩法对战体验。

无论你是想和朋友用 6 位房号开房约局（2–4 人自由选座、账号等级称号、自定义头像与实时文字互动），还是独自开一局单人满座计分练习，都可以在浏览器、iPhone 主屏 PWA、macOS、Windows 或安卓手机上随时开打。

---

## 🖼️ 界面预览

<div align="center">
<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/table-3d-preview.png" alt="伪 3D 塞狗红中牌桌、立式侧手牌与实时聊天气泡" width="420" />
      <br />
      <sub><b>伪 3D 牌桌 · 立式侧手牌、真实牌图听牌提示与实时聊天气泡</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/landscape-preview.png" alt="手机横屏 16:9 自适应 3D 牌桌" width="420" />
      <br />
      <sub><b>手机横屏自适应 · 16:9 宽屏牌桌与悬浮四角 HUD</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/lobby-preview.png" alt="塞狗红中大厅与 3D 牌面展示" width="420" />
      <br />
      <sub><b>游戏大厅 · 3D 牌面展示、玩法模式切换与头像预览</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/settlement-3d-preview.png" alt="单局结算弹窗、翻码/扎鸟与四维账单" width="420" />
      <br />
      <sub><b>本局结算 · 四家摊牌、翻码/扎 8 码、四维账单与经验晋升</b></sub>
    </td>
  </tr>
</table>
</div>

---

## ✨ v1.0.0 核心特性

- **经典东风 & 红中百变双玩法引擎（完全隔离、互不干扰）**
  - **经典东风（136 张）**：万/条/筒 + 东南西北 + 中发白，**只碰杠不吃**，完整支持碰、明杠、暗杠、补杠、自摸、点炮、一炮多响、抢补杠胡（自动回滚补杠与杠分并包赔）、翻码底分、首轮跟张与大牌倍数。
  - **红中百变（112 张 · 仅自摸）**：去除东南西北发白，保留万/条/筒 + 4 张百变红中；支持**四红中轮到出牌直接胡**、**打出红中二次确认弹窗（且他家不可碰杠）**、**扎 8 码（1/5/9/红中中码，牌墙不足 8 张重开新牌随机抓 8 张）**、**有红中 1× / 无红中翻倍 2×**、**全听折叠显示「任意」**。
  - **出牌听牌静默灯泡提示**：进入听牌时点亮底部灯泡并显示听张数（不反复弹窗打扰）；14 张出牌阶段选中手牌实时预览听牌与余张，所有听牌提示统一使用**真实麻将牌图**展示，自摸/出牌阶段亦支持主动点「过」。
- **账号 + 游客双模式、完整房间生命周期与 LV.1–LV.10 称号**
  - **零滚动弹窗三入口首页**：提供「玩家登录 / 游客进入 / 注册」弹框入口，竖屏免下拉直达核心操作；支持**随时退出登录**。
  - **房主转让、单局解散与全员续局**：房主可在候场室或牌桌单局结算时**转让房主**，亦可每小局结束后提前**解散房间**进入整场比分排行；整场结束页支持房主发起 **+4 / +8 / +16 局续局**，局内全体成员确认后**总分继续累积**直接开打。
  - **自定义头像、个人中心与只读玩家名片**：支持上传本地图片（≤ 200KB Base64）或 8 款抽象搞笑预设头像并实时预览；大厅可改头像/昵称/密码、查看**升级经验条**与 **LV.1–LV.10 等级图鉴**；点击其他玩家仅弹出**只读玩家名片**（严格仅展示头像、昵称、等级与称号）。
- **伪 3D 零遮挡牌桌、分级碰杠胡特效与立体操作印章**
  - **紧贴罗盘零遮挡四家弃牌区**：采用自适应双向网格，横屏为上下 `12×2` + 左右 `6×4`、竖屏/桌面端为上下 `12×2` + 左右 `3×8`，四家紧贴罗盘向外扩展并放大高清弃牌牌面，杜绝重叠遮挡；同步优化 iOS 顶部状态栏纯色防模糊与竖屏/横屏零错位排版。
  - **LV.1–LV.10 分级动态特效与立体印章按钮**：碰/杠利落出印，点炮/自摸全屏称号横幅，按玩家等级分 5 档（T0–T4，含 LV.9 极光 / LV.10 御金光束、牌桌震动与结算延迟点击跳过）；支持在设置切换「炫酷 / 简约 / 关闭」，并可在「等级图鉴」随时点击**「预览特效」**体验各等级效果；配套玉翠碰、鎏金杠、朱砂胡、墨玉过立体操作印章。
  - **多套桌布与牌背主题热切换**：内置 3 套桌布主题（`翡翠玉堂` / `朱漆东风` / `青瓷雅室`）与 3 款牌背配色（`翡翠玉背` / `琥珀金背` / `琉璃蓝背`），全站统一「**塞狗红中**」品牌图标。
- **全链路牌桌音效、三语报牌、国潮 BGM 与快捷语音语录**
  - **Web Audio 物理音效**：选牌轻点、摸牌、拍桌、碰双响、杠三响金钟、点炮/自摸庆祝和弦、听牌轻铃与最后 5 秒倒计时滴答。
  - **三语报牌与碰杠胡语音包**：内置 **普通话**、**粤语（港式一索/食糊）** 与 **潮汕话（汕头口音 · 粗犷霸气加长尾韵碰杠胡）** 三套完整 39 词语音包，出牌与碰杠胡全员同步播报，并兼容 iOS Safari / PWA 首次交互自动解锁。
  - **3 首无缝循环国潮 BGM + 自动闪避**：内置 **塞狗夜宴（默认）**、**红中战鼓**、**夜市搓麻** 三首无缝循环立体声 BGM；报牌、碰杠胡或语音语录响起时自动压低 BGM 音量（Auto-Ducking），切后台/锁屏自动暂停；设置面板提供**音效与背景音乐独立开关、独立音量滑块及即时试听**。
  - **10 条快捷语音语录**：聊天面板内置「语音语录」（普通话热血大哥加速版 + 粤语港式快板），发送后全桌弹出带小喇叭动效的气泡并自动播报，消息记录支持随时点击**「重播」**。
- **高可靠运行态、移动端重连、多端打包与双源自动更新**
  - **房间级串行锁 + 乐观版本号定时器**：出牌 30 秒自动弃牌、响应 10 秒自动过牌；9 张 MySQL 业务表全量持久化，服务重启自动恢复现场，24 小时闲置房间定时清理。
  - **iOS 切后台自动重连与超时保护**：断线指数退避重连 + `visibilitychange` / `pageshow` / `online` 即时恢复；旧房间超时后自动停止重连并提示「房间已超时」。
  - **全平台客户端与桌面自动更新**：支持 **Web**、**iOS 主屏全屏 PWA**，以及基于 **Tauri 2.0** 的 **macOS（`.dmg`）**、**Windows（`.exe` / `.msi`）**、**Android（已签名 `.apk`）**；macOS 与 Windows 客户端内置**私人服务器 `/downloads/latest.json` 首选 + GitHub Releases 备用**双源热更新。

---

## 🀄 双玩法规则速览

| 维度 | 经典东风（`classic`） | 红中百变（`hongzhong`） |
| --- | --- | --- |
| **牌张总数** | 136 张（万/条/筒 1–9 + 东南西北 + 中发白） | 112 张（万/条/筒 1–9 + 4 张百变红中） |
| **胡牌方式** | 自摸 / 点炮 / 一炮多响 / 抢补杠胡（只碰杠不吃） | **仅允许自摸**；轮到出牌手握 4 张红中可直接胡 |
| **红中百变规则** | 普通箭牌 | 万能百变替牌；**不可被他家碰/杠**；打出红中弹出二次确认 |
| **翻码 / 扎鸟** | 翻 1 张码牌：`1` 牌 +10 分，`2–5`/字牌 +5 分，`6–9` 按点数 | 固定**扎 8 码**（牌墙不足 8 张重开新牌随机抓 8 张）；命中 `1/5/9/红中` 每码 +1 分 |
| **倍数规则** | 十三幺 `13×` · 天/地胡 `10×` · 四喜/三元/七小对/混一色/碰碰胡/杠上开花/杠后点炮 `2×`（取最高） | 大牌均为 `1×`；**有红中自摸 `1×`，无红中自摸翻倍 `2×`** |
| **首轮跟张** | 开启（庄家赔付每家闲家 `1` 分） | 关闭 |
| **通用杠分与超时** | 暗杠每家 `2` 分 · 补杠每家 `1` 分 · 明杠放杠者 `3` 分；出牌 `30s` / 响应 `10s` | 同左 |

---

## 🏆 等级与抽象称号体系

登录账号参与对局即可自动累计经验（游客不累计）：**完成 1 小局 +1 EXP，胡牌额外 +1 EXP**（单局最高 +2 EXP）。随着等级提升，大厅身份卡、候场室、牌桌头像框与徽章会逐步解锁发光、脉冲、扫光、流光极光与至尊御金皇冠特效：

| 等级 | 抽象搞笑称号 | 累计所需经验 | 视觉特效阶梯 |
| :---: | --- | :---: | --- |
| **LV.1** | 纯血大冤种 | 0 | 青石素纹 |
| **LV.2** | 麻将绝缘体 | 30 | 翠竹玉绿 |
| **LV.3** | 见牌就碰怪 | 80 | 青瓷碧水 |
| **LV.4** | 已读乱胡王 | 160 | 琉璃星蓝 · 蓝光头像环 |
| **LV.5** | 暗中扣牌鼠 | 280 | 紫禁绛紫 · 呼吸脉冲环 |
| **LV.6** | 红中批发商 | 450 | 琥珀赤金 · 流光扫光徽章 |
| **LV.7** | 牌桌土匪头 | 680 | 烈焰朱金 · 赤焰双环 |
| **LV.8** | 发牌机亲戚 | 980 | 曜金翡翠 · 翡翠鎏金光晕 |
| **LV.9** | 人形自走挂 | 1400 | 极光幻彩 · 旋转极光头像环 |
| **LV.10** | 万物皆可胡 | 2000 | 至尊御金皇冠 · 全卡流金光效 |

---

## 🧭 文档导航

| 文档 | 中文 | English | 说明 |
| --- | --- | --- | --- |
| **项目介绍（README）** | [README.md](./README.md) | [README_EN.md](./README_EN.md) | 项目概览、双玩法、等级体系、多端打包与部署指南 |
| **产品文档** | [docs/PRODUCT.md](./docs/PRODUCT.md) | [docs/PRODUCT_EN.md](./docs/PRODUCT_EN.md) | 产品定位、用户旅程、页面功能与规则说明 |
| **技术实现文档** | [docs/TECHNICAL.md](./docs/TECHNICAL.md) | [docs/TECHNICAL_EN.md](./docs/TECHNICAL_EN.md) | 系统架构、状态机引擎、并发超时调度、协议与数据库实现 |
| **本地启动说明** | [START.md](./START.md) | — | 本地开发脚本与 Docker 部署速查 |
| **数据库建表脚本** | [docs/db/create.sql](./docs/db/create.sql) | — | MySQL 9 张业务表 DDL 参考（启动时亦自动迁移） |

---

## 🏛️ 架构总览

```mermaid
flowchart LR
    Clients["多端客户端<br/>Web / iOS PWA / macOS / Windows / Android<br/>(React 18 + Vite + Tauri 2.0)"]
    Nginx["Nginx 反向代理 / 直连 CORS<br/>静态资源 /api /ws"]

    subgraph Server["Go 服务端 (Gin + gorilla/websocket)"]
        HTTP["HTTP REST API<br/>注册登录 / 改资料密码 / 建房入房 / 选座 / 日志"]
        WS["WebSocket Hub & Handler<br/>视角投影 / 实时聊天 / 自动重连同步"]
        Auth["AuthService<br/>bcrypt 认证 / Base64 头像 / LV1-LV10 经验晋升"]
        Service["RoomService & SessionService<br/>房间生命周期 / 双玩法结算 / 审计日志"]
        Runtime["RoomRuntime Registry<br/>房间级互斥锁 / 版本化超时调度"]
        Engine["Engine & Rules<br/>经典东风 & 红中百变双规则引擎"]
    end

    DB[("MySQL (GORM · 9 张表)<br/>用户 / 认证会话 / 房间 / 运行态 / 对局会话 / 结算 / 日志")]

    Clients <-->|"HTTP / WS"| Nginx
    Nginx <--> HTTP
    Nginx <--> WS
    HTTP --> Auth
    HTTP --> Service
    WS <--> Service
    Service <--> Auth
    Service <--> Runtime
    Service --> Engine
    Auth <--> DB
    Service <--> DB
```

---

## 📱 多端客户端与打包指南

所有原生客户端均复用 `web/` 前端与 `src-tauri/` 工程，后端服务通过环境变量 `VITE_API_BASE_URL` 注入（**`web/.env.desktop` 已加入 `.gitignore`，不会提交或暴露真实服务器地址**）。

### 1. 本机配置打包地址（不入库）
```bash
cp web/.env.desktop.example web/.env.desktop
# 编辑 web/.env.desktop，将 VITE_API_BASE_URL 改为你的后端地址（如 https://maja.example.com）
```

### 2. 各端打包方式

| 平台 | 产物 | 构建 / 使用方式 |
| --- | --- | --- |
| **macOS** | `Maja.app` / `Maja_1.0.0_aarch64.dmg` | 本机 Mac 根目录执行：`npm --prefix web run desktop:build`（窗口调试：`npm --prefix web run desktop:dev`） |
| **Windows** | `Maja_1.0.0_x64-setup.exe`（简体中文 NSIS）/ `.msi` | Windows 本机执行 `npm --prefix web run desktop:build:win`，或在 GitHub Actions 一键构建 |
| **Android** | `Maja-1.0.0-android-arm64.apk`（已签名） | 本机执行 `npm --prefix web run android:init` 后 `android:build`，或在 GitHub Actions 一键构建签名 |
| **iOS** | 主屏全屏 PWA | 部署 Web 前端后，在 iPhone Safari 打开网址 → 点「分享 → 添加到主屏幕」即可全屏运行（支持切后台自动重连） |

### 3. GitHub Actions 云端一键构建与双源自动更新（v1.0.0）
项目内置 [.github/workflows/desktop-build.yml](./.github/workflows/desktop-build.yml)，支持 **Nginx 本站高速直连（`/downloads/`）+ GitHub Releases 自动发布** 双下载/更新源，主页和大厅顶部提供「下载客户端」弹窗供访客一键获取（原生客户端与主屏 PWA 内自动隐藏）：

1. 在 GitHub 仓库 **Settings → Secrets and variables → Actions** 中配置 Secrets：`DESKTOP_API_BASE_URL`（线上后端地址）、`DESKTOP_DOWNLOAD_BASE_URL`（可选，私人服务器 `/downloads` 地址，用于优先走国内直连自动更新）与 `TAURI_SIGNING_PRIVATE_KEY`（桌面自动更新签名私钥）；
2. 进入仓库 **Actions → App Build (Windows, macOS & Android) → Run workflow**，选择 `all` / `android` / `windows` / `macos` 运行；勾选 `publish_release`（默认 `v1.0.0`，或推送 `v*` 标签，如 `git tag v1.0.0 && git push main v1.0.0`）会自动发布安装包与签名更新清单 `latest.json` 到 [GitHub Releases (v1.0.0)](https://github.com/chaochaoxia/maja/releases/tag/v1.0.0)；
3. 如需同步到私人服务器开启高速直连与国内优先自动更新，在服务器执行 `./deploy/sync-downloads.sh v1.0.0 http://你的服务器地址 /var/www/maja/downloads`，配合 [deploy/nginx/maja.conf](./deploy/nginx/maja.conf) 中的 `location /downloads/` 即可自动下载并生成本站 `latest.json`。

---

## 🚀 快速开始

### 环境要求

- **Go** `1.26+`
- **Node.js** `22+`（含 npm）
- **MySQL** `8.0+`（可选：未配置 `MAJA_MYSQL_DSN` 时自动降级为内存模式）
- **Rust** `stable`（仅本机打包 Tauri 桌面/安卓客户端时需要）

### 1. 配置环境变量

```bash
cp .env.example .env
```

`.env` 示例：

```env
# 后端监听地址（web/vite.config.ts 开发代理默认指向 127.0.0.1:1127）
PORT=:1127

# MySQL 连接串（启动时自动建库并迁移全部 9 张业务表）
MAJA_MYSQL_DSN=root:password@tcp(127.0.0.1:3306)/maja?charset=utf8mb4&parseTime=True&loc=Local
```

### 2. 一键启动（本地开发）

- **macOS / Linux**：`chmod +x start.sh && ./start.sh`
- **Windows**：`start.bat`

启动完成后，浏览器访问 `http://127.0.0.1:5173/` 即可进入 **Maja · 塞狗红中**。

### 3. 运行测试

```bash
# 后端单元测试（涵盖领域、规则、引擎、运行时、认证/房间服务、HTTP/CORS、WS 与存储）
GO111MODULE=on go test ./...

# 前端单元测试（Vitest + Testing Library，81 项用例）
cd web && npm test -- --run
```

---

## 🐳 生产部署

### 后端容器化部署

```bash
docker compose up -d --build
curl http://127.0.0.1:1127/health
```

### 前端构建与 Nginx 代理

```bash
./deploy-web.sh
```

将 [deploy/nginx/maja.conf](./deploy/nginx/maja.conf) 放入服务器 Nginx 配置目录（确保 `/api/` 与 `/ws/` 反代至 `http://127.0.0.1:1127`），然后重载 Nginx：

```bash
sudo nginx -t && sudo nginx -s reload
```

---

## 📂 目录结构

```text
maja/
├── cmd/server/                   # 后端服务入口（配置、MySQL、AuthService、Hub、Router）
├── internal/
│   ├── config/                   # .env 与环境变量加载器
│   ├── domain/                   # 领域模型（User/LV1-LV10, Room, RoundState, Action, Result）
│   ├── rules/                    # 原子规则判定（碰/明杠/暗杠/补杠/优先级/流局）
│   ├── engine/                   # 经典东风 & 红中百变双规则状态机引擎
│   ├── runtime/                  # 房间级并发运行时与乐观版本号定时器
│   ├── service/                  # AuthService、RoomService、SessionService、经验结算与复盘日志
│   ├── store/                    # GORM MySQL 仓储与 9 张持久化表模型
│   └── transport/
│       ├── http/                 # Gin REST API（认证/资料/密码/房间）与跨域 CORS 中间件
│       └── ws/                   # WebSocket Hub、连接处理器与按视角快照投影器
├── web/                          # React 18 + TypeScript + Vite + PWA 前端工程
│   ├── public/                   # 塞狗红中图标、PWA 清单、牌面 SVG、8 款预设头像、三语语音包、3 首国潮 BGM 与语音语录
│   ├── .env.desktop.example      # 桌面/移动端打包后端地址示例模板（真实 .env.desktop 不提交）
│   └── src/
│       ├── app/                  # 路由、登录/游客认证上下文、会话与主题/特效/音效/BGM 上下文
│       ├── components/           # 伪 3D 零遮挡牌桌、分级动效、立式侧手牌、个人资料、只读名片、语音聊天与结算弹窗
│       ├── lib/                  # 环境解耦 API/WS 封装、弹性自动重连控制器、Web Audio 音效/三语报牌/BGM 闪避引擎
│       ├── pages/                # 首页入口、游戏大厅、候场选座等待室、实时牌桌与预览页
│       ├── styles/               # 伪 3D 视觉系统、多套桌布配色、LV1-LV10 分级动效与横竖屏自适应样式
│       ├── test/                 # Vitest 前端测试套件（81 项用例）
│       └── types/                # 前后端共享协议类型定义
├── src-tauri/                    # Tauri 2.0 多端壳工程（macOS / Windows / Android 配置、Info.plist 与图标）
├── scripts/prepare-android.mjs   # Android 清单修补脚本（允许明文 HTTP/WS 与设置中文桌面名）
├── .github/workflows/            # GitHub Actions 云端构建工作流（Windows / macOS / Android APK 签名）
├── deploy/nginx/maja.conf        # Nginx 生产反向代理配置模板
├── docs/                         # 产品文档、技术文档、界面截图与数据库 DDL
├── Dockerfile / docker-compose.yml / deploy-web.sh / start.sh / start.bat
└── README.md / README_EN.md      # 中英双语项目介绍
```

---

## 🗺️ 开发路线图

- [x] Web 端完整联机对战（建房 / 入房 / 候场 / 开局 / 实时牌桌 / 单局结算 / 整场总结）
- [x] 全站伪 3D 自适应牌桌（桌面宽屏 / 手机竖屏 / 手机横屏）与多套桌布/牌背主题热切换
- [x] **经典东风（136 张）+ 红中百变（112 张仅自摸、扎 8 码、四红中直胡）双玩法体系**
- [x] **账号登录 / 游客进入 / 注册系统、Base64 头像上传预览、个人资料/改密与只读他人名片**
- [x] **LV.1–LV.10 抽象搞笑称号、分级碰/杠/点炮/自摸动态特效与立体操作印章**
- [x] **退出登录、房主转让、每小局提前解散与全体确认续局（+4/+8/+16 局累计总分）**
- [x] **紧贴罗盘零遮挡四家弃牌区**（横屏 `12×2`+`6×4` / 竖屏 `12×2`+`3×8`）与竖屏零下拉交互优化
- [x] **全链路牌桌音效与语音系统**：Web Audio 物理音效、普通话/粤语/潮汕话三语报牌与碰杠胡语音、3 首无缝循环国潮 BGM（自动闪避 + 独立开关）、10 条快捷语音语录与消息重播
- [x] MySQL 持久化、服务重启现场恢复、全量局内操作日志与 24 小时过期清理
- [x] **多端覆盖与双源自动更新（v1.0.0）**：macOS（`.dmg`）、Windows（`.exe`/`.msi`）、Android（已签名 `.apk`）、iOS（全屏 PWA + 切后台自动重连与房间超时提示），桌面端支持私人服务器优先 + GitHub 备用自动更新
- [x] Docker + Nginx 一键部署与 GitHub Actions 云端自动打包
- [ ] 对局录像可视化回放器（基于现有 `/rounds/:roundIndex/log` 接口）
- [ ] 自由按住录音语音聊天（需 HTTPS 或原生客户端麦克风权限）
- [ ] iOS 原生 `.ipa` / TestFlight 分发

---

## 👤 作者

- **chase**

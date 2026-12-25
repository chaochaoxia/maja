<div align="center">

<img src="./web/public/brand-icon.png" alt="Maja · 塞狗红中" width="96" />

# 🀄 Maja · 塞狗红中

**基于 Go + React + WebSocket + Tauri 2.0 构建的多端实时在线私人麻将对战平台**

**简体中文** | [English](./README_EN.md)

[![Release](https://img.shields.io/badge/Version-v1.1.0-D97706?style=flat)](https://github.com/chaochaoxia/maja/releases)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-1.12-008ECF?logo=go&logoColor=white)](https://gin-gonic.com/)
[![GORM](https://img.shields.io/badge/GORM-1.31-38BDF8)](https://gorm.io/)
[![React](https://img.shields.io/badge/React-18.3-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-5.4-646CFF?logo=vite&logoColor=white)](https://vitejs.dev/)
[![Tauri](https://img.shields.io/badge/Tauri-2.0-FFC131?logo=tauri&logoColor=black)](https://v2.tauri.app/)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)

[项目介绍](#-项目介绍) · [核心功能全景](#-核心功能全景) · [双玩法与建房微调](#-双玩法与建房自定义微调) · [社交趣味体系](#-熟人社交趣味体系) · [管理后台与上帝视角回放](#-管理后台与上帝视角录像回放) · [架构设计](#-架构总览) · [多端打包与更新](#-多端客户端与打包指南) · [快速开始与部署](#-快速开始与生产部署)

</div>

---

## 📖 项目介绍

**Maja · 塞狗红中（SGMAJA）** 是一款面向熟人约局的实时联机私人麻将对战平台，支持 **Web / iOS（主屏全屏 PWA）/ macOS / Windows / Android** 全平台互通，采用 **Go 服务端权威状态机 + WebSocket 按视角快照投影** 架构。

项目围绕「**塞狗红中**」抽象搞笑风格打造了完整的牌桌生态：从冷启动 4.5 秒哈士奇红中开场动画、**经典东风 + 红中百变**双玩法自定义建房，到**服务端智能托管**、**上滑拖牌出牌**、**熟人趣味排行榜**、**牌桌扔道具互动**、**12 枚多阶原创矢量成就徽章**，再到自带**四方位牌桌上帝视角录像回放**的管理员后台，开箱即用、运维可控。

---

## 🖼️ 界面预览

<div align="center">
<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/table-3d-preview.png" alt="伪 3D 塞狗红中牌桌、紧贴罗盘零遮挡弃牌区、立体印章与语音聊天气泡" width="420" />
      <br />
      <sub><b>伪 3D 牌桌 · 四方位零遮挡弃牌区、选牌全局同张高亮与语音气泡</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/landscape-preview.png" alt="手机横屏 16:9 自适应 3D 牌桌与零遮挡弃牌布局" width="420" />
      <br />
      <sub><b>手机横屏自适应 · 16:9 宽屏弃牌布局、上滑拖牌出牌与悬浮 HUD</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/vfx-zimo-preview.png" alt="LV.10 至尊御金自摸全屏特效、称号横幅与流金粒子" width="420" />
      <br />
      <sub><b>LV.10 至尊御金自摸特效 · 全屏称号横幅、流金光束与粒子雨</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/vfx-gang-preview.png" alt="LV.9 极光幻彩明杠特效、能量环与六芒光阵" width="420" />
      <br />
      <sub><b>LV.9 极光幻彩明杠特效 · 专属能量光环、六芒阵与分级印章</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/lobby-preview.png" alt="塞狗红中游戏大厅、创建房间弹框与在线房间查找" width="420" />
      <br />
      <sub><b>塞狗红中大厅 · 极简入口、未结束牌局一键重连与在线房间查找</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/settlement-3d-preview.png" alt="单局结算弹窗、翻码/扎鸟、四维账单与等级经验晋升" width="420" />
      <br />
      <sub><b>本局结算 · 四家摊牌、翻码/扎鸟高亮、四维账单与成就解锁</b></sub>
    </td>
  </tr>
</table>
</div>

---

## ✨ 核心功能全景

### 1. 丝滑牌桌交互与操作体验
- **冷启动开场动画**：接入 768×768 无水印哈士奇红中开场视频（4.5s 压缩播 + 加粗鎏金进度条），检测到本地登录/游客缓存时停滞 1s 显示「正在自动登录…」后平滑进大厅；同会话仅播一次，支持右上角一键跳过，对局刷新与管理后台零打扰。
- **选牌全局同张高亮**：点击或选中任意手牌时，四家弃牌河与碰杠副露区中所有相同牌张同步鎏金高亮，算余张一眼看清。
- **手机端上滑拖牌出牌 + 误触防抖**：保留「单击起立、再点出牌」，同时支持移动端/触控屏按住手牌向上滑动超过阈值直接打出，松手低于阈值平滑回弹；内置连点防抖与出牌锁定，彻底杜绝误触连打。
- **听牌静默灯泡与实时余张预览**：听牌后底部灯泡静默点亮显示听张数；14 张出牌阶段抬起手牌即时预览「打 X 听 Y（剩 Z 张）」，全听自动折叠展示「任意」。
- **多主题与竖横屏自适应**：支持 `翡翠玉堂` / `朱漆东风` / `青瓷雅室` 3 套桌布与 3 款牌背热切换；竖屏/横屏双布局零遮挡，设置与建房弹窗均采用固定顶栏 + 独立滚动区设计。

### 2. 服务端智能托管（离线不掉链子）
- **真·服务端 AI 托管**：点击牌桌底部「托管」后由 Go 服务端接管，即使锁屏、切后台或临时掉线也会按 `0.9s` 拟人节奏自动出牌/响应；玩家手动点牌或响应时自动退出托管，绝不抢操作。
- **智能出牌策略**：能自摸胡立刻胡（含四红中直胡）→ 未听牌优先暗杠/补杠（严守不杠红中）→ 一手可听时遍历最优听牌打法（按剩余可胡张数 > 听口数 > 番数择优）→ 未听牌综合评估面子/搭子/对子价值，死保红中、优先打孤立字牌与牌河已现熟张；响应阶段能胡必胡、已听不拆听、按需碰杠。

### 3. 在线房间、密码房、登录缓存与账号安全
- **弹框化建房 + 在线房间大厅**：大厅首页保持极简，点击「创建房间」弹出配置窗口，支持设密码保护或公开创建；「在线房间」支持按房号/房主昵称/玩法筛选当前候场房间，公开房一键入座，密码房校验后入座。
- **登录态缓存与意外退出一键重连**：登录账号与游客身份均自动缓存直达大厅；若对局中意外关闭/切后台重进，大厅顶部自动弹出「检测到未结束牌局 · 一键重连」横幅，一键回到原座位继续打。
- **单端登录互踢 & 同房防重入**：同一账号在新设备登录自动失效旧端凭证；同账号禁止重复加入同一房间；同座位多开标签页触发 WS 顶号接管（旧连接收到明确提示且不误判离线）。
- **完整房间生命周期**：支持 2–4 人自由选座、单人满座练习、房主转让、单局结束后提前解散结算、整场结束发起 `+4 / +8 / +16` 局全员续局（总分累积），以及 24 小时超时房间（含 `waiting` / `playing` / `finished`）自动清理。

### 4. 音频系统与 iOS 深度兼容
- **三语报牌 + 物理音效 + 10 条快捷语音语录**：内置普通话、粤语、潮汕话完整 39 词语音包，叠加 Web Audio 合成牌桌音效与全桌同步语音聊天气泡（支持历史消息点击重播）。
- **3 首国潮 BGM + 智能压低（Audio Ducking）**：内置 `塞狗夜宴`、`红中战鼓`、`夜市搓麻` 无缝循环 BGM；报牌或语音语录响起时 `45ms` 快速压低至 `28%`，播完后 `240ms` 柔和回弹。
- **iOS 静音键与中断自愈**：显式声明 `ambient` 音频会话且 iOS 端全程走 Web Audio API，严格遵循 iPhone 物理静音开关；检测到锁屏/切后台 `interrupted` 或 `resume()` 挂起超时时自动重建 `AudioContext`，告别无声需重启。

---

## 🀄 双玩法与建房自定义微调

建房弹框支持在 **经典东风** 与 **红中百变** 之间切换，并按玩法提供实时生效的自定义微调选项（持久化至房间配置）：

| 维度 | 经典东风（`classic` · 136 张） | 红中百变（`hongzhong` · 112 张） |
| --- | --- | --- |
| **牌张与胡法** | 万/条/筒 + 东南西北 + 中发白；只碰杠不吃；支持自摸、点炮、一炮多响、抢补杠胡 | 万/条/筒 + 4 张百变红中；**仅自摸**；四红中轮到出牌直胡；打出红中二次确认且他家不可碰杠 |
| **码牌规则（可微调）** | 默认**翻 1 码**（1=+10、2–5/字=+5、6–9=面值）；**可选改为扎鸟 4 / 6 / 8 码（命中 1/5/9/东 每码 +1）** | 扎鸟多码，支持微调 **4 码 / 6 码 / 8 码（默认）**（命中 **1/5/9/红中** 每码 +1） |
| **倍数规则** | 十三幺 `13×` · 天/地胡 `10×` · 七小对/碰碰胡/混一色/三元/四喜/杠上开花/杠后点炮 `2×`（取最高） | 大牌均 `1×`；**无红中自摸翻倍 2×（建房可微调开启/关闭）** |
| **首轮跟张（可微调）** | 默认开启（庄家首打后三家依次跟同张，庄家赔每家 1 分），**建房可关闭** | 默认关闭 |
| **出牌限时（可微调）** | 支持 **15 秒 / 30 秒（默认）/ 60 秒**；响应限时固定 10 秒 | 同左 |
| **通用杠分** | 暗杠每家 `2` 分 · 补杠每家 `1` 分 · 明杠放杠者 `3` 分 | 同左 |

---

## 🎉 熟人社交趣味体系

### 1. 大厅熟人趣味排行榜（竖横屏双适配）
大厅顶部「趣味榜单」支持查看 4 个实时分榜（登录玩家底部展示「我的排名」）：
- **👑 雀神榜**：按累计胡牌数、经验与胜率排序
- **🔥 点炮慈善家**：按累计点炮次数与慈善率排序
- **✨ 红中批发王**：按累计摸/持红中张数与场均红中排序
- **🌊 流局大师**：按累计参与流局次数与流局率排序

### 2. 牌桌互动扔道具
点击任意对手头像名片，底部可一键送出 4 种互动道具：**💐 鲜花**、**🍻 干杯**、**⏰ 闹钟**、**🩴 拖鞋**。服务端全桌广播 `table.prop`，客户端按四家头像实时坐标播放二次贝塞尔抛物线飞行动画、命中气泡文案与 Web Audio 合成音效（内置 1.4s 防刷屏冷却）。

### 3. 12 枚原创矢量成就徽章（4 阶视觉升级）
所有 12 枚徽章均为独立设计的八角御牌矢量 SVG 图标，按 **未解锁 → Lv.1 墨铜 → Lv.2 霜银 → Lv.3 鎏金 → Lv.4 传说紫金（外星芒呼吸光效）** 逐级进化：
- **6 枚多阶升级徽章**（自动复用历史战绩点亮）：`天选胡牌圣体`（累计胡牌）、`点炮慈善大师`（累计点炮）、`红中进货渠道`（累计红中）、`牌墙清道夫`（累计流局）、`自摸永动机`（累计自摸）、`牌桌钉子户`（累计小局）。
- **6 枚名场面传说徽章**：`四中直接下班`（四红中直胡）、`纯血零赖战神`（无红中自摸）、`杠完就胡离谱`（杠上开花）、`一炮全桌买单`（一炮多响）、`抓鸟雷达满格`（单局扎中 ≥ 6 码）、`焊死庄家位`（同场连续坐庄 3 把）。
- 结算新解锁或升阶时牌桌顶部滑出提示横幅，个人资料卡「成就徽章」页签展示完整徽章墙，牌桌点击对手头像亦可查看对方最高阶的 4 枚精选徽章。

### 4. LV.1–LV.10 抽象称号体系
登录账号完成 1 小局 `+1 EXP`、胡牌额外 `+1 EXP`，逐步解锁抽象称号与 5 档碰杠胡全屏特效（可在「等级图鉴」随时预览各等级特效）：

| 等级 | 称号 | 所需经验 | 等级 | 称号 | 所需经验 |
| :---: | --- | :---: | :---: | --- | :---: |
| **LV.1** | 纯血大冤种 | 0 | **LV.6** | 红中批发商 | 450 |
| **LV.2** | 麻将绝缘体 | 30 | **LV.7** | 牌桌土匪头 | 680 |
| **LV.3** | 见牌就碰怪 | 80 | **LV.8** | 发牌机亲戚 | 980 |
| **LV.4** | 已读乱胡王 | 160 | **LV.9** | 人形自走挂 | 1400 |
| **LV.5** | 暗中扣牌鼠 | 280 | **LV.10** | 万物皆可胡 | 2000 |

---

## 🛡️ 管理后台与上帝视角录像回放

账号角色为 `admin`（`users.role = 'admin'`）时，大厅左上角出现「管理后台」入口（`/admin`），沿用墨玉鎏金暗色风格：
- **实时总览**：在线人数、活跃房间、注册用户与对局统计。
- **房间管理**：支持按 `joinCode` / `roomCode` 反查、分页浏览进行中/候场/已结束及已解散的历史房间，支持强制解散或提前结算。
- **玩家管理**：用户列表搜索、修改昵称/经验/角色、重置头像/密码、封禁与解封。
- **上帝视角录像回放与日志排查**：基于开局快照 + 操作日志还原真实四方位牌桌画面（明牌展示四家手牌顺序、朝向、副露、弃牌河与中央罗盘），支持**自由切换任意玩家主视角**、单步前进/后退、`0.5x / 1x / 2x` 倍速播放、进度条拖拽及异常/超时操作日志筛选。

---

## 🏛️ 架构总览

```mermaid
flowchart LR
    Clients["多端客户端<br/>Web / iOS PWA / macOS / Windows / Android<br/>(React 18 + Vite + Tauri 2.0)"]
    Nginx["Nginx 反向代理<br/>入口 HTML 禁缓存 / assets 长缓存 / /api /ws"]

    subgraph Server["Go 服务端 (Gin + gorilla/websocket)"]
        HTTP["HTTP REST API<br/>认证 / 房间 / 排行榜 / 管理员接口"]
        WS["WebSocket Hub & Handler<br/>视角快照 / 聊天 / 托管 / 扔道具 / 顶号接管"]
        Auth["AuthService<br/>bcrypt / 长期会话 / 等级 / 趣味榜单 / 12成就"]
        Service["RoomService & Trustee & AdminService<br/>房间生命周期 / 服务端智能托管 / 录像回放"]
        Runtime["RoomRuntime Registry<br/>房间级互斥锁 / 版本化超时调度"]
        Engine["Engine & Rules & TrusteeAI<br/>经典东风 & 红中百变双规则引擎 + AI 决策"]
    end

    DB[("MySQL 8.0 (GORM · 9 张表)<br/>用户 / 会话 / 房间 / 运行态 / 结算 / 开局快照 / 操作日志")]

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

原生客户端复用 `web/` 前端与 `src-tauri/` 工程，后端地址通过 `VITE_API_BASE_URL` 注入（`web/.env.desktop` 已忽略入库）：

```bash
cp web/.env.desktop.example web/.env.desktop
# 将 VITE_API_BASE_URL 修改为你的线上后端地址
```

| 平台 | 产物 | 构建 / 使用方式 |
| --- | --- | --- |
| **macOS** | `Maja.app` / `.dmg` | `npm --prefix web run desktop:build`（调试：`desktop:dev`） |
| **Windows** | `Maja_*_x64-setup.exe` / `.msi` | Windows 执行 `npm --prefix web run desktop:build:win` 或 GitHub Actions 云端构建 |
| **Android** | 已签名 `.apk` | `npm --prefix web run android:init` 后 `android:build` 或 GitHub Actions 云端构建 |
| **iOS** | 主屏全屏 PWA | Safari 打开线上地址 →「分享 → 添加到主屏幕」即可全屏运行（Nginx 已为入口 HTML 禁用缓存，杀后台重开即同步最新版） |

支持通过 [.github/workflows/desktop-build.yml](./.github/workflows/desktop-build.yml) 自动构建多端安装包并发布到 GitHub Releases，配合 [deploy/sync-downloads.sh](./deploy/sync-downloads.sh) 同步到私人服务器 `/var/www/maja/downloads/` 实现国内高速直连与桌面端双源自动更新。

---

## 🚀 快速开始与生产部署

### 环境要求
- **Go** `1.26+` · **Node.js** `22+` · **MySQL** `8.0+`（可选，未配置 DSN 时自动降级内存模式）

### 本地开发
```bash
cp .env.example .env
# macOS / Linux
chmod +x start.sh && ./start.sh
# Windows
start.bat
```
启动后访问 `http://127.0.0.1:5173/`（前端开发代理默认转发 `/api` 与 `/ws` 至 `127.0.0.1:1127`）。

### 运行测试
```bash
# 后端全量单测
GO111MODULE=on go test ./...

# 前端全量单测（Vitest + Testing Library）与生产构建
npm --prefix web test -- --run && npm --prefix web run build
```

### 生产部署
```bash
# 1. 后端 Docker 容器（支持接入外部 MySQL Docker 内网并配置连接池）
docker compose up -d --build
curl http://127.0.0.1:1127/health

# 2. 前端构建与静态产物发布
./deploy-web.sh
```
将 [deploy/nginx/maja.conf](./deploy/nginx/maja.conf) 放入服务器 Nginx 配置目录并重载 `sudo nginx -t && sudo nginx -s reload`（已内置 `/index.html` 禁缓存、`/assets/` 30 天强缓存、`/downloads/` 客户端下载与 `/ws/` 长连接代理）。

---

## 🧭 文档与目录导航

| 文档 | 说明 |
| --- | --- |
| [README_EN.md](./README_EN.md) | English README |
| [docs/PRODUCT.md](./docs/PRODUCT.md) | 产品定位、用户旅程与规则细则 |
| [docs/TECHNICAL.md](./docs/TECHNICAL.md) | 系统架构、状态机引擎、并发超时与协议实现 |
| [START.md](./START.md) | 本地开发脚本与 Docker 部署速查 |
| [docs/db/create.sql](./docs/db/create.sql) | MySQL 建表 DDL 参考（服务启动亦会自动迁移） |

```text
maja/
├── cmd/server/                   # 后端入口（配置、MySQL 连接池、AuthService、Hub、Router）
├── internal/
│   ├── config/                   # .env 与环境变量加载
│   ├── domain/                   # 领域模型（User/成就/等级、Room/RuleConfig、RoundState、Result）
│   ├── rules/                    # 原子麻将规则判定（碰/明杠/暗杠/补杠/优先级/流局）
│   ├── engine/                   # 经典东风 & 红中百变双规则引擎 + 智能托管 AI（trustee_ai.go）
│   ├── runtime/                  # 房间级互斥锁与乐观版本号超时调度
│   ├── service/                  # Auth、Room、Trustee、Leaderboard、Admin 业务服务与复盘日志
│   ├── store/                    # GORM MySQL 仓储（9 张业务表，主键索引与按需列投影优化）
│   └── transport/
│       ├── http/                 # Gin REST API（认证/房间/榜单/管理后台）与 CORS 中间件
│       └── ws/                   # WebSocket Hub、视角快照、聊天/托管/扔道具与顶号接管
├── web/                          # React 18 + TypeScript + Vite + PWA 前端工程
│   ├── public/                   # 无边框塞狗红中图标、开场动画 MP4、牌面 SVG、三语语音与国潮 BGM
│   └── src/                      # 大厅、候场、伪 3D 牌桌、排行榜、成就徽章、管理后台与上帝视角回放
├── src-tauri/                    # Tauri 2.0 跨平台原生工程（macOS / Windows / Android）
├── deploy/                       # Nginx 配置模板与客户端发布同步脚本
└── docs/                         # 产品文档、技术文档、数据库脚本与预览截图
```

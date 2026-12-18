<div align="center">

# 🀄 Maja · 东风厅

**基于 Go + React + WebSocket 构建的实时在线私人麻将对战平台**

**简体中文** | [English](./README_EN.md)

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-1.12-008ECF?logo=go&logoColor=white)](https://gin-gonic.com/)
[![GORM](https://img.shields.io/badge/GORM-1.31-38BDF8)](https://gorm.io/)
[![React](https://img.shields.io/badge/React-18.3-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-5.4-646CFF?logo=vite&logoColor=white)](https://vitejs.dev/)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)

[项目介绍](#-项目介绍) · [界面预览](#-界面预览) · [核心特性](#-核心特性) · [文档导航](#-文档导航) · [快速开始](#-快速开始) · [生产部署](#-生产部署) · [开发路线图](#-开发路线图)

</div>

---

## 📖 项目介绍

**Maja（东风厅 / SGMAJA）** 是一款面向多端扩展设计的实时联机麻将游戏项目，采用**服务端权威状态机 + WebSocket 实时视角推送**架构。

项目在架构设计上将**核心规则引擎、房间生命周期、实时通信与数据持久化**充分解耦，既为未来扩展 **PC / Web / iOS / Android** 四端客户端和多种玩法模式预留了清晰边界，又在当前版本完整落地了**全站伪 3D 自适应 Web 客户端（支持桌面宽屏、手机竖屏与手机横屏自动切换）**以及完整的**私人麻将**全流程对战体验。

无论你是想和朋友通过 6 位房号随时组局（支持 2–4 人自由选座、8 款单局唯一抽象头像与实时牌桌聊天），还是独自体验单人满座计分牌局，都可以直接通过浏览器即开即玩。

---

## 🖼️ 界面预览

<div align="center">
<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/table-3d-preview.png" alt="伪 3D 东风厅牌桌、立式侧手牌与实时聊天气泡" width="420" />
      <br />
      <sub><b>伪 3D 东风厅牌桌 · 立式侧手牌、听牌提示与实时聊天气泡</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/landscape-preview.png" alt="手机横屏 16:9 自适应 3D 牌桌" width="420" />
      <br />
      <sub><b>手机横屏自适应 · 16:9 宽屏牌桌与悬浮四角 HUD</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/lobby-preview.png" alt="东风厅入座大厅与 8 款抽象搞笑头像选择" width="420" />
      <br />
      <sub><b>入座大厅 · 3D 牌面展示与 8 款单局唯一抽象头像</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/settlement-3d-preview.png" alt="单局结算弹窗与四维得分账单" width="420" />
      <br />
      <sub><b>本局结算 · 四家摊牌、翻码与四维账单</b></sub>
    </td>
  </tr>
</table>
</div>

---

## ✨ 核心特性

- **完整私人麻将引擎**
  - 标准 136 张牌（万/条/筒 + 东南西北 + 中发白），**只碰杠不吃**，听牌后三家点炮均可胡牌。
  - 完整实现 **碰、明杠、暗杠、补杠、自摸、点炮、一炮多响、抢补杠胡（自动回滚补杠与杠分并包赔）、流局**。
  - 支持特色计分规则：**翻码底分**、**首轮跟张**、**杠上开花 / 杠后点炮（2 倍）**、**天胡 / 地胡（10 倍）**、**十三幺（13 倍）**、**碰碰胡 / 混一色 / 七小对 / 三元 / 四喜（2 倍）**（多牌型取最高倍数）。
- **实时联机、自由选座与唯一头像**
  - **好友房号模式**：创建 4 / 8 / 16 局房间，生成 6 位数字房号，支持 2–4 人任意人数开局；候场等待室支持**开局前点击空座自由切换座位**（东 / 南 / 西 / 北）。
  - **8 款抽象搞笑单局唯一头像**：支持入局及候场随时挑选 8 款抽象搞笑头像（呆头鸭 / 懵逼猫 / 发财蛙 / 胡牌狗 / 熬夜熊 / 偷牌鼠 / 外星雀 / 咸鱼王），单局房间内每个头像仅限一名玩家持有并实时锁定，未选时自动随机分配空闲头像。
  - **单人游玩模式**：一键即开，按 4 人满座比例计分，方便练习牌型与测试流程。
  - **按玩家视角隔离快照**：服务端针对每位连接玩家单独投影 `table.snapshot`，严格隐藏对手暗手牌，实时下发可执行动作与**听牌/余张提示**。
- **高可靠运行态与故障恢复**
  - **房间级串行锁 + 乐观版本号定时器**：出牌阶段 30 秒自动弃牌，响应阶段 10 秒自动过牌，防止并发竞态与旧定时器误触发。
  - **断线重连与服务重启恢复**：会话 Token、房间状态、进行中牌局与超时计划均持久化至 MySQL，服务重启后自动恢复现场并重排定时器；24 小时未关闭房间定时自动清理。
  - **完整局内操作日志**：持久化每一小局的开局快照与全量玩家/超时/系统事件流，支持按局查询复盘。
- **全站伪 3D 自适应牌桌与实时互动**
  - **伪 3D 立体牌桌与多端自适应**：胡桃木立体桌框、高清矢量瓷质麻将、上/下家相对直立 3D 暗手牌、中央电子罗盘、最新弃牌光标、飞牌出牌动效与碰杠胡大字印章；完美适配**桌面宽屏、手机竖屏与手机横屏（16:9 悬浮四角 HUD 自动切换）**。
  - **多套桌布与牌背主题热切换**：内置 3 套桌布主题（`翡翠玉堂` / `朱漆东风` / `青瓷雅室`）与 3 款牌背配色（`翡翠玉背` / `琥珀金背` / `琉璃蓝背`），牌局中随时切换。
  - **牌桌实时文字聊天**：基于 WebSocket 实时同步（`player.chat` / `table.chat`），内置 10 条经典麻将快捷语录（如「碰什么碰！」「碰走我的亮牌了！」等），同时支持自定义发言、聊天记录面板、未读红点与座位气泡弹出。

---

## 🧭 文档导航

项目提供完整的中英双语文档体系，涵盖产品规划、玩法规则与工程实现：

| 文档 | 中文 | English | 说明 |
| --- | --- | --- | --- |
| **项目介绍（README）** | [README.md](./README.md) | [README_EN.md](./README_EN.md) | 项目概览、快速启动与部署指南 |
| **产品文档** | [docs/PRODUCT.md](./docs/PRODUCT.md) | [docs/PRODUCT_EN.md](./docs/PRODUCT_EN.md) | 产品定位、用户旅程、页面功能与私人麻将完整规则说明 |
| **技术实现文档** | [docs/TECHNICAL.md](./docs/TECHNICAL.md) | [docs/TECHNICAL_EN.md](./docs/TECHNICAL_EN.md) | 系统架构、状态机引擎、并发超时调度、协议设计、数据库与前端实现 |
| **本地启动说明** | [START.md](./START.md) | — | 本地开发脚本与 Docker 部署速查 |
| **数据库建表脚本** | [docs/db/create.sql](./docs/db/create.sql) | — | MySQL 业务表 DDL 参考（启动时亦支持自动建库建表） |

---

## 🏛️ 架构总览

```mermaid
flowchart LR
    Client["Web 客户端<br/>React 18 + TypeScript + Vite"]
    Nginx["Nginx 反向代理<br/>静态资源 /api /ws"]

    subgraph Server["Go 服务端 (Gin + gorilla/websocket)"]
        HTTP["HTTP REST API<br/>建房 / 入房 / 选座换头像 / 开局 / 日志"]
        WS["WebSocket Hub & Handler<br/>视角投影 / 实时聊天 / 广播 / 断线重连"]
        Service["RoomService & SessionService<br/>房间生命周期 / 结算 / 审计日志"]
        Runtime["RoomRuntime Registry<br/>房间级互斥锁 / 版本化超时调度"]
        Engine["Engine & Rules<br/>发牌 / 响应裁决 / 胡牌听牌 / 计分"]
    end

    DB[("MySQL (GORM)<br/>房间 / 运行态 / 会话 / 结算 / 操作日志")]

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

## 🀄 私人麻将规则速览

| 维度 | 当前实现规则 |
| --- | --- |
| **牌张总数** | 136 张（万 / 条 / 筒 1–9、风牌 东南西北、箭牌 中发白，各 4 张） |
| **允许动作** | 出牌、碰、明杠、暗杠、补杠、胡（自摸 / 点炮 / 抢补杠）、过；**禁止吃牌** |
| **响应优先级** | `胡 (3)` > `明杠 (2)` > `碰 (1)` > `过 (0)`；同优先级按出牌者顺时针优先；**胡牌支持一炮多响** |
| **底分与翻码** | 单份基础分 = `1 + 码分`（1 牌 +10 分；2–5 及字牌 +5 分；6–9 牌按点数 +6~9 分） |
| **牌型与场景倍数** | 十三幺 `13x` · 天胡 / 地胡 `10x` · 四喜 / 三元 / 七小对 / 混一色 / 碰碰胡 / 杠上开花 / 杠后点炮 `2x`（取最高不叠加） |
| **杠分结算** | 暗杠每家 `2` 分；补杠每家 `1` 分（被抢补杠时自动撤销）；明杠放杠者独付 `3` 分 |
| **首轮跟张** | 首轮所有闲家依次打出与庄家首张相同的牌且未被碰杠胡打断时，庄家赔付每家闲家 `1` 分 |
| **超时托管** | 出牌阶段 `30s` 自动弃牌；响应阶段 `10s` 自动过牌 |

> 完整计分公式、连庄规则及边界场景请查阅 [产品文档 (docs/PRODUCT.md)](./docs/PRODUCT.md)。

---

## 🚀 快速开始

### 环境要求

- **Go** `1.26+`
- **Node.js** `18+`（含 npm）
- **MySQL** `8.0+`（可选：未配置 `MAJA_MYSQL_DSN` 时服务自动降级为内存模式运行）

### 1. 配置环境变量

在项目根目录复制配置模板并填写 MySQL 连接信息：

```bash
cp .env.example .env
```

`.env` 示例：

```env
# 后端监听地址（注意：web/vite.config.ts 开发代理默认指向 127.0.0.1:1127）
PORT=:1127

# MySQL 连接串（若数据库不存在，后端启动时会自动建库并迁移 7 张业务表）
MAJA_MYSQL_DSN=root:password@tcp(127.0.0.1:3306)/maja?charset=utf8mb4&parseTime=True&loc=Local
```

> 💡 提示：后端代码中 `PORT` 的默认兜底值为 `:8080`，而 `web/vite.config.ts`、`docker-compose.yml` 与 `deploy/nginx/maja.conf` 默认使用 `1127`。本地联调时建议在 `.env` 中将 `PORT` 设为 `:1127`，或同步修改 `web/vite.config.ts` 的代理端口。

### 2. 一键启动（本地开发）

- **macOS / Linux**：

```bash
chmod +x start.sh
./start.sh
```

- **Windows**：

```bat
start.bat
```

启动完成后，浏览器访问 `http://127.0.0.1:5173/` 即可进入东风厅。

### 3. 手动分别启动

```bash
# 终端 1：启动 Go 后端
GO111MODULE=on go run ./cmd/server

# 终端 2：启动 React 前端
cd web
npm install
npm run dev -- --host 127.0.0.1 --port 5173
```

### 4. 运行测试

```bash
# 后端单元测试（涵盖引擎、规则、运行时、服务、HTTP/WS 传输层与存储）
GO111MODULE=on go test ./...

# 前端单元测试（Vitest + Testing Library）
cd web && npm test -- --run
```

---

## 🐳 生产部署

项目内置多阶段构建 `Dockerfile`、`docker-compose.yml`、Nginx 反向代理模板以及前端一键发布脚本：

### 后端容器化部署

```bash
# 1. 准备生产环境 .env（宿主机 MySQL 可通过 host.docker.internal 访问）
# 2. 构建并后台启动后端服务（默认映射宿主机 1127 端口）
docker compose up -d --build

# 3. 健康检查（返回 ok 表示就绪）
curl http://127.0.0.1:1127/health
```

### 前端构建与 Nginx 代理

```bash
# 一键拉取、构建并同步 web/dist 到 /var/www/maja/dist
./deploy-web.sh
```

将 [deploy/nginx/maja.conf](./deploy/nginx/maja.conf) 放入服务器 Nginx 配置目录（如 `/etc/nginx/conf.d/maja.conf`），确保 `/api/` 与 `/ws/`（含 `Upgrade` 协议升级头）均反代至 `http://127.0.0.1:1127`，然后重载 Nginx：

```bash
sudo nginx -t && sudo nginx -s reload
```

---

## 📂 目录结构

```text
maja/
├── cmd/server/                 # 后端服务入口（加载配置、初始化 MySQL/Hub/Router）
├── internal/
│   ├── config/                 # .env 与环境变量加载器
│   ├── domain/                 # 核心领域模型（Room, RoundState, HandState, Action, Result）
│   ├── rules/                  # 原子规则判定（碰/明杠/暗杠/补杠/优先级/流局）
│   ├── engine/                 # 单局状态机（发牌、响应窗口裁决、胡牌听牌、结算计分）
│   ├── runtime/                # 房间级并发运行时与乐观版本号定时器
│   ├── service/                # 房间/会话/对局编排、雪花房号、超时处理、复盘日志
│   ├── store/                  # GORM MySQL 仓储与 7 张持久化表模型
│   └── transport/
│       ├── http/               # Gin REST API 路由与处理器
│       └── ws/                 # WebSocket Hub、连接处理器与按视角快照投影器
├── web/                        # React 18 + TypeScript + Vite 前端工程
│   ├── public/                 # 标准矢量麻将牌面（mahjong-svg/）与 8 款抽象搞笑头像（avatars/）
│   └── src/
│       ├── app/                # 路由配置、本地会话与桌布/牌背主题上下文
│       ├── components/         # 伪 3D 牌桌、立式侧手牌、聊天面板、头像选择器、主题弹窗与结算榜单
│       ├── lib/                # HTTP API 与 WebSocket 客户端封装
│       ├── pages/              # 大厅、候场选座等待室、实时牌桌与示例预览页
│       ├── styles/             # 伪 3D 视觉主题、多套桌布配色与横竖屏自适应布局样式
│       ├── test/               # Vitest 前端测试套件
│       └── types/              # 前后端共享协议类型定义
├── deploy/nginx/maja.conf      # Nginx 生产反向代理配置模板
├── docs/                       # 产品文档、技术文档、界面截图与数据库 DDL
├── Dockerfile                  # Go 后端多阶段构建镜像定义
├── docker-compose.yml          # 后端容器编排配置
├── deploy-web.sh               # 前端一键构建与发布脚本
├── start.sh / start.bat        # macOS/Linux 与 Windows 本地一键启动脚本
└── README.md / README_EN.md    # 中英双语项目介绍
```

---

## 🗺️ 开发路线图

- [x] Web 端完整联机对战（建房 / 入房 / 候场 / 开局 / 实时牌桌 / 单局结算 / 整场总结）
- [x] 全站伪 3D 自适应牌桌（桌面宽屏 / 手机竖屏 / 手机横屏自动切换）与多套桌布/牌背主题热切换
- [x] 开局前自由选座、8 款单局唯一抽象头像与牌桌实时文字聊天（快捷语录 + 自定义发言气泡）
- [x] 私人麻将完整规则引擎（碰杠胡、一炮多响、抢补杠胡、翻码、跟张、大牌倍数、听牌提示）
- [x] 单人满座计分游玩模式
- [x] MySQL 持久化、服务重启现场恢复与全量局内操作日志
- [x] Docker + Nginx 一键部署方案
- [ ] 多玩法规则插件化（支持自定义扩展更多玩法模式）
- [ ] 对局录像可视化回放器（基于现有 `/rounds/:roundIndex/log` 接口）
- [ ] 牌桌音效与碰/杠/胡语音播报
- [ ] 多端扩展（PC 桌面端 / iOS / Android 客户端）

---

## 👤 作者

- **chase**

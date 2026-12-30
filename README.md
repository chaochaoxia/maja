<div align="center">

<img src="./web/public/brand-icon.png" alt="Maja · 塞狗红中" width="96" />

# 🀄 Maja · 塞狗红中

**面向熟人局的多端实时在线私人麻将对战平台（Web / iOS PWA / Windows / macOS / Android）**

**简体中文** | [English](./README_EN.md)

[![Release](https://img.shields.io/badge/Version-v1.2.0-D97706?style=flat)](https://github.com/chaochaoxia/maja/releases)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-1.12-008ECF?logo=go&logoColor=white)](https://gin-gonic.com/)
[![GORM](https://img.shields.io/badge/GORM-1.31-38BDF8)](https://gorm.io/)
[![React](https://img.shields.io/badge/React-18.3-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Tauri](https://img.shields.io/badge/Tauri-2.0-FFC131?logo=tauri&logoColor=black)](https://v2.tauri.app/)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)

[版本迭代历程](#-版本迭代历程) · [界面预览](#-界面预览) · [双玩法规则速查](#-双玩法规则速查) · [多端打包与更新](#-多端打包与更新) · [快速开始与部署](#-快速开始与生产部署)

</div>

---

## 📋 版本迭代历程

### `v1.2.0` — 好友系统、实时私聊、短语音与战绩海报
- **好友系统 & 6 位好友号**：新老注册账号自动分配唯一 6 位数字好友号；注册表单新增账号实时可用性检测；支持按好友号或登录账号搜索添加与申请审批，大厅顶栏实时红点提醒。
- **好友实时私聊 & 10 秒邀房弹窗**：竖屏单栏切换 / 横屏左右双栏好友中心，支持文字私聊、按住说话短语音条与房间邀请卡片；候场室可一键邀请好友，对方全局弹出 **10 秒倒计时邀房弹窗**（支持跨候场室自动切房，并针对房间已满、游戏中、已开局、重复进房等场景提供友好提示）；候场室点已登录玩家头像按关系互斥显示「发私聊」或「添加好友」，游客全面隔离。
- **牌桌按住说话短语音**：服务端新增短语音上传与自动清理存储（牌桌 24h / 私聊 30 天）；38px 鎏金圆麦（竖屏左下 / 横屏右侧零遮挡），支持松开发送、上滑取消、动态声波 HUD、同桌声波气泡自动播放与历史回放，自动注入 Android 录音权限，游客禁止发语音。
- **好友房补人机（混合对战）**：候场室空位支持房主一键补位 `塞狗肥 / 油 / 头家 / 外省` 人机并随时移除腾位，续局投票自动跳过人机且禁止转让房主给人机。
- **个人历史战绩 & 国风战绩海报**：大厅新增「战绩」弹窗汇总完赛场次、大赢家次数、累计净分与单场最高；整场结算与历史战绩均支持纯 Canvas 2D 一键生成墨玉鎏金国风战绩海报（含大赢家 / 点炮慈善家 / 胡牌王荣誉栏），支持保存图片与移动端分享。
- **Android 端版本更新提示**：`latest.json` 扩展 `android` 字段，APK 启动静默检测或设置页手动检查新版并一键下载安装。

### `v1.1.1` — 动画提速、发布自动化与 Android 联网修复
- **开场提速与资源缓存**：开场精灵图动画缩至 2 秒、四字出场时长减半；Nginx 为图片与音视频补充 7 天浏览器缓存。
- **发版说明自动同步**：新增 [RELEASE_NOTES.md](./RELEASE_NOTES.md)，自动同步至 GitHub Releases 发布页与桌面端更新弹窗。
- **修复 Android 正式包联网失败**：修正 Tauri 2 Android 模板默认 `usesCleartextTraffic="false"` 导致的注册/登录 `Failed to fetch` 与 WebSocket 连接失败，并补充 `network_security_config.xml` 兼容各国产 ROM。

### `v1.1.0` — 单人游玩人机对战、大厅重构与全机型适配
- **单人游玩 · 专属人机对战**：内置 `塞狗肥 / 油 / 头家 / 外省` 4 位随机人机与三档难度 AI，支持 18 句方言快捷语与扔道具彩蛋，可随时暂停/提前结束牌局，纯内存运行自动回收、不计经验与排行榜。
- **大厅与视觉焕新**：重构大厅为游戏级 HUD 顶栏 + 2.5D 国风立体牌卡，重绘 4 枚塞狗红中原创矢量图标；开场动画升级为 384×384 高清 64 帧精灵图并加入塞狗趣味随机启动提示语；统一 `#042921` 无边框图标。
- **全机型移动端适配**：优化竖屏/横屏候场室、个人资料、单人结算页与大厅导航栏交互，做到少下拉/零滚动、无横拉。
- **性能与自动更新优化**：优化会话持久化（内存命中跳过重复写库 + 单条 Upsert）消除慢 SQL；桌面端自动更新新增国内服务器优先源并支持 HTTP 通道；修复 macOS 打包图标 RGBA 校验报错。

### `v1.0.0` — 核心双玩法、社交趣味体系与多端互通
- **双玩法引擎与自定义建房**：支持 **经典东风（136 张）** 与 **红中百变（112 张）**，建房可自定义局数、出牌限时、翻码/扎鸟码数、首轮跟张、无红中翻倍与密码房；支持在线房间大厅筛选与一键入座。
- **伪 3D 牌桌与流畅交互**：四方位零遮挡弃牌区、选牌全局同张高亮、手机端上滑拖牌出牌与防误触、听牌静默灯泡与实时余张预览、3 套桌布与牌背热切换。
- **服务端智能托管与房间生命周期**：真·服务端 AI 托管（离线/锁屏不中断）、意外退出一键重连、单端登录互踢、同座位顶号接管、房主转让、整场 `+4/+8/+16` 续局投票及 24 小时超时房间自动清理。
- **三语音频与 iOS 兼容**：普通话 / 粤语 / 潮汕话三语报牌、3 首国潮 BGM 与智能压低（Audio Ducking）、iOS 物理静音键与锁屏中断自愈。
- **社交趣味与成长体系**：4 榜趣味排行榜（雀神榜 / 点炮慈善家 / 红中批发王 / 流局大师）、12 枚 4 阶原创矢量成就徽章、LV.1–LV.10 抽象称号与全屏碰杠胡特效、牌桌扔互动道具（鲜花 / 干杯 / 闹钟 / 拖鞋）。
- **管理后台与上帝视角回放**：管理员总览、房间与玩家管理、基于开局快照与操作日志的四方位牌桌上帝视角录像回放（支持切视角、倍速与单步）。

---

## 🖼️ 界面预览

<div align="center">
<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/table-3d-preview.png" alt="伪 3D 塞狗红中牌桌" width="420" />
      <br />
      <sub><b>伪 3D 牌桌 · 四方位弃牌区、全局同张高亮与语音气泡</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/landscape-preview.png" alt="手机横屏自适应牌桌" width="420" />
      <br />
      <sub><b>手机横屏自适应 · 宽屏弃牌布局与上滑拖牌出牌</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/assets/vfx-zimo-preview.png" alt="自摸全屏特效" width="420" />
      <br />
      <sub><b>LV.10 至尊御金自摸特效 · 称号横幅与粒子光束</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/assets/settlement-3d-preview.png" alt="单局结算与翻码" width="420" />
      <br />
      <sub><b>本局结算 · 四家摊牌、翻码/扎鸟与成就解锁</b></sub>
    </td>
  </tr>
</table>
</div>

---

## 🀄 双玩法规则速查

| 维度 | 经典东风（`classic` · 136 张） | 红中百变（`hongzhong` · 112 张） |
| --- | --- | --- |
| **牌张与胡法** | 万/条/筒 + 东南西北 + 中发白；碰杠不吃；支持自摸、点炮、一炮多响、抢补杠胡 | 万/条/筒 + 4 张百变红中；**仅自摸**；四红中直胡；打出红中二次确认且他家不可碰杠 |
| **码牌规则（可微调）** | 默认翻 1 码（1=+10、2–5/字=+5、6–9=面值）；可选扎鸟 4/6/8 码（1/5/9/东） | 扎鸟 4 / 6 / 8 码（默认 8 码，命中 1/5/9/红中 每码 +1） |
| **倍数与杠分** | 十三幺 `13×` · 天/地胡 `10×` · 七小对/碰碰胡/混一色等 `2×`（取最高）；暗杠 2 / 补杠 1 / 明杠 3 | 无红中自摸 `2×`（可关闭）；暗杠 2 / 补杠 1 / 明杠 3 |
| **出牌限时** | 15 / 30（默认）/ 60 秒；响应限时 10 秒 | 同左 |

---

## 📱 多端打包与更新

客户端复用 `web/` 前端与 `src-tauri/` 工程，后端地址通过 `VITE_API_BASE_URL` 注入：

```bash
cp web/.env.desktop.example web/.env.desktop
```

| 平台 | 产物 | 构建 / 使用方式 |
| --- | --- | --- |
| **macOS** | `.dmg` / `.app.tar.gz` | `npm --prefix web run desktop:build` |
| **Windows** | `.exe` / `.msi` | `npm --prefix web run desktop:build:win` 或 GitHub Actions |
| **Android** | 已签名 `.apk` | `npm --prefix web run android:init` 后 `android:build` 或 GitHub Actions |
| **iOS** | 主屏全屏 PWA | Safari 打开线上地址 →「添加到主屏幕」 |

通过 [.github/workflows/desktop-build.yml](./.github/workflows/desktop-build.yml) 支持全平台或单平台构建发布至 GitHub Releases，配合 [deploy/sync-downloads.sh](./deploy/sync-downloads.sh) 同步到私人服务器实现国内直连下载与双源更新。

---

## 🚀 快速开始与生产部署

### 环境要求
- **Go** `1.26+` · **Node.js** `22+` · **MySQL** `8.0+`（可选，未配置 DSN 时自动降级内存模式）

### 本地开发与测试
```bash
cp .env.example .env
# macOS / Linux 启动前后端
chmod +x start.sh && ./start.sh
# Windows 启动前后端
start.bat

# 后端与前端测试及构建
GO111MODULE=on go test ./...
npm --prefix web test -- --run && npm --prefix web run build
```

### 生产部署
```bash
# 1. 启动后端 Docker 容器
docker compose up -d --build
curl http://127.0.0.1:1127/health

# 2. 构建并发布前端静态资源
./deploy-web.sh
```
Nginx 参考配置见 [deploy/nginx/maja.conf](./deploy/nginx/maja.conf)，数据库建表参考见 [docs/db/create.sql](./docs/db/create.sql)（服务启动时 GORM 亦会自动迁移全部 11 张表）。

---

## 📁 目录结构

```text
maja/
├── cmd/server/                   # Go 后端入口（配置、MySQL、Auth/Room/Social 服务与 WS Hub）
├── internal/
│   ├── domain/                   # 领域模型（用户/好友/私聊/成就、房间、牌局状态、结算）
│   ├── rules/ & engine/          # 经典东风 & 红中百变双规则引擎与 AI 决策
│   ├── runtime/                  # 房间级互斥锁与版本化超时调度
│   ├── service/                  # Auth、Room、Bot、Trustee、History、Social、Leaderboard、Admin 服务
│   ├── store/                    # GORM MySQL 仓储（11 张表）
│   └── transport/                # Gin REST API（含短语音存储与好友接口）与 Room/User WebSocket
├── web/                          # React 18 + TypeScript + Vite + PWA 前端工程
├── src-tauri/                    # Tauri 2.0 跨端工程（macOS / Windows / Android）
├── scripts/                      # Tauri 构建、Android 权限/明文策略修补、latest.json 生成脚本
├── deploy/                       # Nginx 配置模板与安装包同步脚本
└── docs/                         # 界面预览图与数据库初始化脚本
```

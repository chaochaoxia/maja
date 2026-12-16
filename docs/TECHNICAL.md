<div align="center">

# ⚙️ Maja · 东风厅 — 技术实现文档

**简体中文** | [English](./TECHNICAL_EN.md) · [返回 README](../README.md) · [产品文档](./PRODUCT.md)

<sub>作者：chase</sub>

</div>

---

## 1. 技术栈与系统架构

### 1.1 技术选型

| 层级 | 技术栈 | 说明 |
| --- | --- | --- |
| **后端语言与框架** | Go `1.26` · Gin `v1.12.0` | 高并发轻量级 HTTP 服务与路由 |
| **实时通信** | `gorilla/websocket v1.5.3` | 全双工房间事件推送与玩家动作提交 |
| **数据持久化** | MySQL · GORM `v1.31.1` (`gorm.io/driver/mysql v1.6.0`) | 自动建库、AutoMigrate、运行态快照与复盘日志存储 |
| **前端框架** | React `18.3` · TypeScript `5.6` · Vite `5.4` | 响应式 SPA、模块化牌桌与动效 |
| **前端路由与测试** | React Router `6.30` · Vitest `2.1` · Testing Library | 页面路由控制与组件/模型单测 |
| **部署运维** | Docker（多阶段 Alpine 构建）· Docker Compose · Nginx | 容器化后端 + Nginx 静态资源与 `/api`、`/ws` 反向代理 |

### 1.2 系统分层架构

```mermaid
flowchart TB
    subgraph Client["前端层 (web/)"]
        Pages["Pages: JoinRoom / WaitingRoom / Table"]
        UI["Components: DongfengTable / SelfHand / Modals"]
        Net["Clients: lib/api.ts (HTTP) + lib/ws.ts (WS)"]
    end

    subgraph Edge["接入层 (deploy/nginx)"]
        Nginx["Nginx: Static SPA + /api Proxy + /ws Upgrade"]
    end

    subgraph Transport["传输层 (internal/transport)"]
        HTTP["http/router.go + room_handler.go"]
        WS["ws/handler.go + hub.go + table_snapshot_builder.go"]
    end

    subgraph App["应用编排层 (internal/service + internal/runtime)"]
        RS["RoomService: 房态 / 结算 / 恢复 / 过期清理 / 日志"]
        SS["SessionService: Token 签发与持久化映射"]
        GS["GameService: 响应窗口与动作合法性校验"]
        RT["RoomRuntime Registry: 房间级互斥锁 + 版本化超时器"]
    end

    subgraph Core["核心领域层 (internal/engine + rules + domain)"]
        ENG["Engine: 发牌 / 出牌 / 暗杠补杠 / 响应裁决 / 胡牌听牌 / 计分"]
        RUL["Rules: CanPong / CanMingKong / CanAnKong / CanBuKong / Priority / Liuju"]
        DOM["Domain: Room / RoundState / HandState / Action / RoundResult / MatchSummary"]
    end

    subgraph Storage["存储层 (internal/store)"]
        REPO["MySQLRepository (GORM) — 7 张业务表"]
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

## 2. 后端模块职责拆分

| 目录 | 核心文件 | 职责边界 |
| --- | --- | --- |
| `cmd/server` | `main.go` | 加载 `.env`/环境变量、打开 MySQL 并自动迁移、组装 `SessionService` / `Hub` / `RoomService` / `ws.Handler` / `gin.Engine`，启动时执行 `RestoreFromRepository()` 与 `StartExpiredRoomSweep()` |
| `internal/config` | `config.go` | 向上递归查找 `.env` 并解析配置（进程环境变量优先级高于 `.env`），默认 `PORT=:8080` |
| `internal/domain` | `room.go`, `round.go`, `tile.go`, `action.go`, `reaction.go`, `result.go`, `match.go`, `player.go` | 纯数据结构与状态枚举，不依赖任何框架与外部库 |
| `internal/rules` | `meld.go`, `kong.go`, `priority.go`, `liuju.go` | 原子规则判定：碰/明杠/暗杠/补杠条件、响应优先级比较、活跃座位环顺时针裁决、流局判定 |
| `internal/engine` | `engine.go`, `round_start.go`, `reaction_flow.go`, `settlement.go` | 确定性单局牌局推进器：洗牌发牌、出牌与响应窗口生成、暗杠/补杠/抢补杠、自摸与点炮结算、胡牌与听牌回溯算法 |
| `internal/runtime` | `registry.go`, `room_runtime.go` | 按 `roomCode` 隔离的运行时容器，提供互斥串行修改入口与带乐观版本号的 `time.AfterFunc` 超时调度 |
| `internal/service` | `room_service.go`, `session_service.go`, `game_service.go`, `room_code_generator.go`, `round_log.go` | 房间全生命周期编排、雪花算法内部编码 + 6 位公开房号映射、整场汇总计算、重启恢复、24h 过期清理、局内开局快照与顺序日志 |
| `internal/store` | `repository.go`, `models.go`, `mysql.go` | 定义抽象 `Repository` 接口及 GORM MySQL 实现；启动时自动 `CREATE DATABASE IF NOT EXISTS`、执行 `AutoMigrate` 并写入中文表/主键注释 |
| `internal/transport/http` | `router.go`, `room_handler.go`, `dto.go` | RESTful HTTP 接口、Bearer Token 鉴权提取、参数校验与响应封装 |
| `internal/transport/ws` | `handler.go`, `hub.go`, `client.go`, `messages.go`, `table_snapshot_builder.go` | WebSocket 握手鉴权、上下线状态同步、按玩家视角投影完整牌桌快照、深拷贝缓存回放、错误码映射 |

---

## 3. 核心牌局引擎设计

### 3.1 小局状态机（`RoundPhase`）

```mermaid
stateDiagram-v2
    [*] --> dealing: NewRound()
    dealing --> acting: StartRound() 洗牌发牌 (庄14 / 闲13)
    acting --> acting: 暗杠 / 补杠(无抢杠) → 补摸并标记杠上下文
    acting --> responding: 补杠触发抢补杠胡 (windowID = rw-bu-kong)
    acting --> responding: 出牌触发他家可碰/明杠/胡 (windowID = rw-1)
    acting --> acting: 出牌无人响应 → 下家摸牌
    acting --> settling: 自摸胡 或 牌墙摸空流局
    responding --> acting: 碰 / 明杠胜出 或 全员Pass且非流局
    responding --> settling: 点炮胡 / 一炮多响 / 抢补杠胡 / 摸空流局
    settling --> [*]: StartNextRound() 开启下一局或结束整场
```

### 3.2 响应窗口裁决流程（`reaction_flow.go`）

当发生出牌或补杠时，引擎按以下步骤推进：

1. **构建响应窗口**：扫描除发起者外的所有活跃座位（`otherActiveSeats`），收集每位座位的合法候选动作（`hu` / `pong` / `ming_kong`；补杠窗口仅收集可抢补杠胡的 `hu`）。
2. **无候选快速推进**：若候选表为空，处理首轮跟张延迟结算，推进到下一个活跃座位摸牌；若牌墙为空则切入流局结算。
3. **收集响应与裁决**：
   - `ApplyReaction` 仅验证阶段与 `windowID` 并写入 `ResponsesBySeat[seatIndex]`。
   - `ResolveReactionWindow` 在满足结算条件（全员响应或高优先级动作提前锁定）时计算最高优先级动作（`hu:3 > ming_kong:2 > pong:1 > pass:0`）：
     - **`hu` 胜出**：保留全部选择胡牌的座位（天然支持**一炮多响**）；若为 `rw-bu-kong` 窗口，自动调用 `rollbackBuKongMeld` 与 `revertBuKongScore` 将补杠回退为碰组并撤销杠分，支付类型设为 `qiang_bugang`。
     - **`ming_kong` / `pong` 胜出**：调用 `rules.ResolveClockwiseTie` 按活跃座位环顺时针取胜者，从弃牌者牌河末尾移走被吃进的牌并生成公开副露；明杠额外累计 `±3` 杠分、执行补摸并开启 `GangContext`。
     - **全员 `pass`**：若是抢补杠窗口则恢复补杠者补摸与杠上下文；否则推进至下家摸牌并检查流局。

### 3.3 胡牌判定与听牌计算（`settlement.go`）

- **`CanHu(hand, winningTile, selfDraw)`**：
  1. 无副露时优先判定特殊牌型：`isShiSanYao`（十三幺）与 `isQiXiaoDui`（七小对）。
  2. 标准胡牌 `isStandardHu`：校验暗手牌张数为 $(4 - \text{len(Melds)}) \times 3 + 2$，枚举所有张数 $\ge 2$ 的牌作为将牌，对剩余牌调用递归回溯 `canFormMelds`：
     - 每次取排序键最小的牌 `smallestTile`（避免重复搜索排列）。
     - 优先尝试拆刻子（数量 $\ge 3$）；若为数牌且点数 $\le 7$，再尝试拆顺子 $(n, n+1, n+2)$。
- **大牌倍数识别（`resolveHuMultiplier`）**：
  - 依次检查天胡（10x）、地胡（10x）、十三幺（13x）、四喜（2x）、三元（2x）、七小对（2x）、混一色（2x）、碰碰胡（2x），并与场景倍数（杠上开花 2x / 杠后点炮 2x）通过 `chooseHigherMultiplier` 取最大值。
- **实时听牌提示（`ListWaits`）**：
  - 当暗手张数满足听牌形态 $(4 - \text{len(Melds)}) \times 3 + 1$ 时，遍历全部 34 种标准牌张调用 `CanHu` 与 `resolveHuMultiplier`，并通过 `remainingTileCount` 扣除自己暗手与全场明牌（副露 + 弃牌）计算剩余未现张数（`4 - seen`）。

### 3.4 杠上下文与首轮跟张追踪

- **杠后上下文（`GangContextActive` / `GangContextSeat` / `GangContextDiscarded`）**：
  - 暗杠、明杠或补杠成功补摸后标记 `GangContextActive = true`。
  - 若当回合直接自摸胡，命中 `isGangShangHua`（杠上开花 `2x`）。
  - 若当回合打出弃牌，标记 `GangContextDiscarded = true`；若该张牌被他家胡牌，命中 `isGangHouDianPao`（杠后点炮 `2x`）；一旦进入下一回合或结算则立即清理。
- **首轮跟张追踪**：
  - 庄家打出本局第一张弃牌时启动追踪；随后每位活跃闲家若在首张弃牌中连续打出同一张牌，累计 `FollowDealerMatchedCount`。
  - 直到所有闲家均跟牌且最后一轮响应未被碰/杠/胡打断时，才在安全窗口结算每家闲家 `+1`、庄家 `-(活跃人数-1)`，确保中途出现碰杠胡时立即中止（`stopFollowDealerTracking`）。

---

## 4. 并发模型、超时调度与房间生命周期

### 4.1 房间级串行化与版本化定时器（`internal/runtime`）

麻将牌局对状态变更顺序极其敏感，高并发下客户端动作与服务端超时回调可能同时到达。项目采用 **Per-Room Mutex + 乐观版本号定时器** 方案彻底避免竞态：

- `Registry` 按 `roomCode` 持有独立的 `*RoomRuntime`，不同房间之间完全无锁竞争。
- 所有玩家动作必须通过 `RoomRuntime.MutateCurrentRound(mutate, nextTimeout)` 在房间互斥锁内串行执行：
  1. 执行状态变更；
  2. 递增 `timeout.Version` 并根据最新阶段生成下一个 `TimeoutPlan`（`acting` → `30s auto_discard`；`responding` → `10s auto_pass`；其余阶段清空）；
  3. 停止旧 `time.Timer`，用新 `version` 重新调度 `time.AfterFunc`。
- 当定时器到期触发回调 `ProcessRoundTimeout(roomCode, version)` 时，必须通过 `ApplyTimeoutMutation(version, ...)` 校验 `r.timeout.Version == version`：
  - 若玩家在极短时间窗口内已先行操作，版本号已递增，旧定时器回调直接安全丢弃，**杜绝误弃牌/误过牌**。

### 4.2 双编码体系（雪花内部编码 + 6 位公开房号）

- **`RoomCode`（内部唯一编码）**：由 `snowflakeRoomCodeGenerator` 生成（毫秒时间戳增量 + 10 位进程 PID 节点号 + 12 位同毫秒序列号），保证全局唯一且单调，用于数据库主键关联、URL 路由与日志索引。
- **`JoinCode`（6 位数字房号）**：供玩家口头分享和前端输入；`RoomService` 维护 `joinCodes` 映射，`resolveRoom` 兼容通过 `JoinCode` 或 `RoomCode` 查找房间。

### 4.3 房间自动过期巡检

`main.go` 启动后调用 `roomService.StartExpiredRoomSweep()`：
- 启动独立后台 Goroutine，每 `10 分钟`（`roomExpiryCheckInterval`）扫描一次所有未关闭房间；
- 对创建超过 `24 小时`（`roomOpenLimit`）的房间执行 `closeExpiredRoom`，更新状态为 `closed`、删除运行态并释放内存与 `joinCode` 映射。

---

## 5. HTTP API 与 WebSocket 通信协议

### 5.1 RESTful HTTP 接口

| 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- |
| `GET` | `/health` | 无 | 健康检查，返回纯文本 `ok` |
| `POST` | `/api/rooms` | 无 | 创建好友房间（Body: `{ nickname, totalRounds }`），返回 `{ room, playerId, playerToken }` |
| `POST` | `/api/rooms/solo` | 无 | 创建单人满座计分房并立刻开局，返回 `{ room, playerId, playerToken }` |
| `POST` | `/api/rooms/join` | 无 | 加入房间（Body: `{ roomCode, nickname }`，支持 6 位房号），返回 `{ room, playerId, playerToken }` |
| `GET` | `/api/rooms/:roomCode` | 无 | 查询房间当前基础信息与座位占用 |
| `GET` | `/api/rooms/:roomCode/summary` | 无 | 查询整场结束后的排行榜与统计汇总 |
| `GET` | `/api/rooms/:roomCode/rounds/:roundIndex/log` | 无 | 查询指定小局的开局快照、座位列表与顺序操作日志 |
| `POST` | `/api/rooms/:roomCode/start` | `Bearer <token>` | 房主开启首局对局（至少 2 人入座） |
| `POST` | `/api/rooms/:roomCode/rounds/next` | `Bearer <token>` | 房主推进至下一小局（或在最后一局结算后生成整场总结） |
| `POST` | `/api/rooms/:roomCode/leave` | `Bearer <token>` | 候场阶段退出房间（房主退出自动顺延移交或解散） |
| `POST` | `/api/rooms/:roomCode/dismiss` | `Bearer <token>` | 房主解散房间并广播 `room.dismissed` |

### 5.2 WebSocket 协议

- **连接地址**：`ws(s)://<host>/ws/rooms/:roomCode?token=<playerToken>`
- **握手行为**：
  1. 校验 `token` 并还原 `playerID`，标记该座位为在线；
  2. 立即单播当前 `room.snapshot`；
  3. 若房间正在对局中，立即按当前玩家视角重建并补发最新 `table.snapshot`（保障刷新与断线重连零丢帧）；
  4. 若整场已结束，立即补发 `match.summary`；
  5. 注册至 `Hub` 房间订阅集合；连接断开时自动取消订阅并标记离线。

#### 服务端下行事件（`Event { type, data }`）

| 事件类型 | 触发时机 | 负载结构 |
| --- | --- | --- |
| `room.snapshot` | 入房、离开、上下线、切局、整场结束 | `domain.Room` |
| `room.match_started` | 房主点击开局 | `domain.Room` |
| `table.snapshot` | 开局、任意合法玩家动作、超时托管、重连补发 | 按玩家视角投影的 `TableSnapshot` |
| `match.summary` | 全部局数结束 | `MatchSummarySnapshot` |
| `action.rejected` | 客户端动作校验失败 | `ActionRejected { reason, message }` |
| `room.dismissed` | 房主解散房间 | `{ roomCode }` |

#### 客户端上行事件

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

#### `action.rejected` 错误码

- `stale_action`：响应窗口已过期或窗口 ID 不匹配
- `room_not_playing`：房间当前未处于对局中
- `invalid_phase`：当前牌局阶段不允许此动作
- `not_your_turn`：非当前行动座位
- `illegal_action`：手牌或规则条件不满足

### 5.3 防作弊视角投影（`table_snapshot_builder.go`）

`Hub.PublishTableSnapshotWithTimeoutForRoom` 不会将原始 `RoundState` 广播给所有客户端，而是：
1. 先深拷贝 `Room` 与 `RoundState` 存入房间最新缓存；
2. 遍历房间内的每个连接 `client`，单独调用 `BuildTableSnapshotWithScores(room, round, client.playerID, scores, timeout)`：
   - **仅下发当前玩家自己的 `handTiles` 与 `latestDraw`**，对手的暗手牌绝不暴露在网络报文中（直到进入 `settling` 阶段在 `roundResult.hands` 中统一摊牌）；
   - 按顺时针相对距离重排 `opponents` 与 `centerDiscards`（`bottom / right / top / left`）；
   - 仅计算并下发当前玩家此刻合法的 `selfActions` 与 `waits`（听牌列表）。

---

## 6. 数据持久化、服务恢复与复盘日志

### 6.1 MySQL 数据表设计（7 张表）

完整 DDL 见 [docs/db/create.sql](./db/create.sql)。后端启动时通过 `store.OpenMySQL(dsn)` 自动建库（`CREATE DATABASE IF NOT EXISTS`）并执行 GORM `AutoMigrate`：

| 表名 | 对应模型 | 用途 |
| --- | --- | --- |
| `room_models` | `RoomModel` | 房间基础信息、6 位房号、状态、总局数与座位 JSON 快照（支持软删除） |
| `room_runtime_models` | `RoomRuntimeModel` | 进行中牌局的完整 `RoundState` JSON 及超时计划（截止时间、超时动作、版本号） |
| `session_models` | `SessionModel` | 玩家 `token -> player_id` 会话映射，支持重启后无感鉴权 |
| `round_result_models` | `RoundResultModel` | 每一小局的结算明细 JSON（用于累计总分与整场统计） |
| `match_summary_models` | `MatchSummaryModel` | 整场结束后的最终排名与统计 JSON |
| `round_opening_models` | `RoundOpeningModel` | 每小局发牌后的完整开局快照（牌墙顺序 + 初始手牌 + 座位信息） |
| `round_action_log_models` | `RoundActionLogModel` | 按 `(room_code, round_index, seq)` 严格递增的全量操作日志，区分 `player` / `timeout` / `system` 来源，同时记录接受与被拒绝的动作 |

> 若启动时未设置 `MAJA_MYSQL_DSN`，服务自动回退至纯内存运行（包括开局快照与操作日志），方便本地快速单测与无依赖演示。

### 6.2 服务重启自动恢复（`RestoreFromRepository`）

服务进程重启时，`cmd/server/main.go` 自动执行 `roomService.RestoreFromRepository()`：
1. 从 `session_models` 恢复所有玩家会话凭证；
2. 从 `room_models` 恢复未关闭房间、重建 `joinCodes` 映射并推进内部玩家编号种子；
3. 从 `round_result_models` 恢复各房间历史单局成绩；
4. 对处于 `playing` 状态的房间，从 `room_runtime_models` 反序列化当前小局与 `TimeoutSnapshot`，调用 `RoomRuntime.Restore(...)` 重新挂载超时回调并按剩余时间自动重排定时器（若停机期间已过期则立即触发超时动作）。

### 6.3 确定性复盘日志设计（`round_log.go`）

采用「**开局快照 + 顺序事件流**」模式：
- 开局/切局发牌后写入 `round_opening_models`（同局幂等不覆盖）；
- 每次玩家提交动作（无论成功或拒绝）、系统超时托管、摸牌/补牌及小局结算，均分配严格递增 `seq` 写入 `round_action_log_models`；
- 通过 `GET /api/rooms/:roomCode/rounds/:roundIndex/log` 即可获取完整复盘数据包，可直接用于后续构建前端录像回放器或排查规则问题。

---

## 7. 前端工程实现

### 7.1 模块结构（`web/src/`）

- **路由与会话（`src/app/`）**：
  - `router.tsx`：声明大厅 `/`、候场 `/room/:roomCode/waiting`、实时牌桌 `/room/:roomCode/table` 及静态示例路由 `/hall`、`/hall/settle`、`/hall/finish`。
  - `session-context.tsx`：持久化保存 `{ roomCode, playerId, playerToken }`，支撑刷新与断线重连。
- **实时牌桌架构（`src/pages/TablePage.tsx` + `src/components/dongfeng/`）**：
  - **协议适配层（`fromTableState.ts`）**：将后端下发的 `TableSnapshot` 转换为渲染友好的 `DongfengTableModel`。
  - **视觉组件拆分**：`DongfengTable`（顶栏 + 桌布 + 底栏 + 听牌提示）、`TableCloth`、`Compass`、`PlayerAvatar`、`DiscardArea`、`MeldGroups`、`SelfHand`、`tiles.tsx`。
  - **出牌飞牌动效规划器（`tableMotion.ts`）**：对比前后两次快照的手牌与本家牌河变化，计算起点牌元素与目标牌河槽位的精确屏幕坐标，渲染平滑 `transform` 过渡的 `TileFlyer`，并在动画落地前暂存最后一张牌河占位（`holdLastDiscard`）避免画面闪烁。
  - **手牌理牌（`tileOrder.ts`）**：固定按「万 → 筒 → 条 → 东南西北 → 中发白」排序；当处于自己出牌阶段时自动将 `latestDraw` 独立抽离至最右侧高亮展示。
  - **防漂移倒计时同步**：优先基于服务端下发的绝对时间 `deadlineAt` 计算 `Math.ceil((deadline - Date.now()) / 1000)`，避免因客户端节流导致倒计时偏差。
  - **视觉素材库（`web/public/`）**：默认使用 `mahjong-default/` 牌面，并已内置 `mahjong-majsoul/`、`mahjong-svg/`、`mahjong-transparent/` 等多套高清素材供后续主题切换。

---

## 8. 构建、测试与部署架构

### 8.1 开发代理与端口约定

- Go 服务端通过 `PORT` 环境变量配置监听地址（兜底 `:8080`）。
- 前端开发服务器 `web/vite.config.ts` 将 `/api` 与 `/ws`（开启 `ws: true`）反向代理至 `http://127.0.0.1:1127`。
- Docker 容器与 `deploy/nginx/maja.conf` 同样约定后端端口为 `1127`。建议本地与生产 `.env` 均保持 `PORT=:1127`。

### 8.2 容器化与静态发布流水线

1. **后端镜像（`Dockerfile`）**：
   - 构建阶段使用 `golang:1.26-alpine`，`CGO_ENABLED=0` 静态编译单二进制 `/maja`；
   - 运行阶段使用精简 `alpine:3.21`（仅含 `ca-certificates` 与 `tzdata`），通过 `docker-compose.yml` 注入 `.env`、`GIN_MODE=release`、`TZ=Asia/Shanghai` 与 `host.docker.internal:host-gateway`。
2. **前端部署（`deploy-web.sh` + `deploy/nginx/maja.conf`）**：
   - 执行 `npm ci && npm run build` 生成带内容哈希的静态产物 `web/dist`；
   - 通过 `rsync -av --delete` 同步至 `/var/www/maja/dist`；
   - Nginx 配置对 `/assets/` 开启 30 天不可变长缓存，对 SPA 路由兜底 `try_files $uri $uri/ /index.html`，并对 `/ws/` 配置 HTTP/1.1 `Upgrade` 头及 `3600s` 长连接超时。

### 8.3 自动化测试覆盖

- **后端测试（`GO111MODULE=on go test ./...`）**：覆盖配置解析、领域状态、碰/杠/优先级规则、发牌/胡牌/听牌/抢补杠/一炮多响/跟张/翻码结算、房间运行时与版本化超时、房间服务完整生命周期、MySQL 仓储及 HTTP/WS 端到端集成测试。
- **前端测试（`cd web && npm test -- --run`）**：基于 Vitest + jsdom + React Testing Library，覆盖大厅入座、候场室同步、实时牌桌交互与东风厅模型转换。

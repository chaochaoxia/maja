# 后端开发交接摘要

## 当前代码位置
- 主工作分支：`dev`
- 已合入提交：`76f6529`
- 提交信息：`feat: add room lifecycle and realtime backend`

## 当前已完成

### HTTP
已接通以下接口：
- `POST /api/rooms` 建房
- `POST /api/rooms/join` 入房
- `GET /api/rooms/:roomCode` 查房
- `POST /api/rooms/:roomCode/start` 开局
- `GET /health` 健康检查

### MySQL
已接通：
- `MAJA_MYSQL_DSN`
- `store.OpenMySQL(...)`
- `AutoMigrate`
- 房间快照持久化

当前主要文件：
- `internal/store/mysql.go`
- `internal/store/models.go`
- `internal/config/config.go`
- `cmd/server/main.go`

### WebSocket
已接通：
- 握手鉴权
- 初始 `room.snapshot`
- 已开局房间连接时补发 `table.snapshot`
- 服务端广播 `room.match_started`
- 服务端广播 `table.snapshot`
- `player.action` 最小入站链路
- `action.rejected`

当前主要文件：
- `internal/transport/ws/handler.go`
- `internal/transport/ws/hub.go`
- `internal/transport/ws/messages.go`
- `internal/transport/ws/handler_test.go`

### 当前 `action.rejected` 已覆盖原因
- `stale_action`
- `room_not_playing`
- `invalid_phase`
- `not_your_turn`
- `illegal_action`

### 当前 `player.action` 已实际落地的动作
- `discard`
  - 走真实引擎 `ApplyDiscard`
  - 成功后广播新的 `table.snapshot`

## 下一步要做什么

**下一任务：先做 `pong` 走 `ApplyReaction`，然后在成功后广播新的 `table.snapshot`。**

也就是把当前只做了校验的响应动作，补成真正的执行链路。

## 下次继续时优先修改的文件
- `internal/transport/ws/handler.go`
  - 这里已经有 `player.action` 分发逻辑
  - `discard` 已走真实引擎
  - `pong` 目前还只有阶段与窗口校验，没有真正调用 `ApplyReaction`
- `internal/engine/reaction_flow.go`
  - 这里已经有 `ApplyReaction(...)`
- `internal/transport/ws/handler_test.go`
  - 下一步先补红灯测试，再补最小实现

## 建议的 TDD 顺序
1. 在 `internal/transport/ws/handler_test.go` 增加红灯测试
   - `player.action = pong`
   - `reactionWindowId` 正确
   - 不返回 `action.rejected`
   - 客户端收到新的 `table.snapshot`
   - `table.snapshot.phase == acting`
   - `round.CurrentTurnSeatIndex` 切到碰牌玩家

2. 在 `internal/transport/ws/handler.go` 中把 `pong` 接到真实引擎
   - 调用 `ApplyReaction(...)`

3. 成功后广播：
   - `hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)`

4. 跑测试：
   - `go test ./internal/transport/ws -v`
   - `go test ./internal/service ./internal/transport/http ./internal/engine -v`

## 当前实现状态的关键说明
- `discard` 成功路径已经是“真实引擎 + 广播快照”的范式
- 下一个 `pong` 最好完全复用这个模式
- 先不要扩复杂 payload，先把“响应动作真正落地 + 广播最新快照”做通

## 后续排队任务
1. `pong` 走 `ApplyReaction`
2. `ming_kong` 走 `ApplyReaction`
3. `pass` 走响应窗口提交
4. 多家响应后的结算推进
5. `hu / 一炮多响 / 抢杠胡`
6. `round result / match summary` 持久化真正接线

## 下次可直接贴给 Claude 的续做提示词
继续后端，当前做到 discard 已走 ApplyDiscard 并广播 table.snapshot；下一步先做 pong 走 ApplyReaction，并在成功后广播新的 table.snapshot，继续按 TDD。

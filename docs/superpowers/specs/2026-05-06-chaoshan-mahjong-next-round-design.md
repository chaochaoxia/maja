# 结算后显式推进下一小局设计

## 1. 本次范围与已确认决策

本文只定义“当前一小局已结算后，如何显式推进到下一小局”的后端设计。

本次已确认规则：
- 结算后不自动开始下一小局，必须显式触发
- 只有房主可以触发开始下一小局
- 下一小局庄家取上一小局赢家
- 当下一小局局数将超过 `TotalRounds` 时，不再创建新小局，整场结束

本次纳入范围：
- 结算态下的下一小局启动入口
- 房主权限校验
- 房间是否还能继续下一小局的判定
- 新 `RoundState` 的创建与 runtime 替换
- 成功后的房间/牌桌广播
- 对应的服务层、HTTP 层与测试策略

本次暂不纳入：
- 整场 `MatchSummary` 排名明细
- 跨小局累计积分持久化重构
- 自动开始下一小局
- WebSocket 内联“开始下一局”动作入口

## 2. 设计目标

这次设计要解决的是“结算已完成，但整场还没结束”这一段房间生命周期。

目标：
- 保持当前 `engine` 只负责单局状态推进，不把整场流程塞进引擎
- 把“能不能开下一局、由谁开、何时结束整场”放在 `RoomService`
- 让前端通过一个明确的一次性接口触发下一局，而不是依赖隐式状态跳转
- 继续复用已有 `runtime.Registry`、`RoomRuntime` 与 `roomBroadcaster`

## 3. 分层职责

### 3.1 Engine 负责什么

`engine` 继续只负责单个 `RoundState`：
- 当前小局的出牌、响应、结算
- 产生 `round.Result`
- 在结算完成后把 `round.Phase` 置于 `settling`

`engine` 不负责：
- 判定谁有权开始下一局
- 判定整场是否结束
- 替换 runtime 中的当前小局
- 广播房间级生命周期事件

### 3.2 RoomService 负责什么

`RoomService` 负责整场与房间级编排：
- 从 token 恢复调用者身份
- 校验是否房主
- 读取当前房间与当前小局
- 校验当前小局是否已经结算完成
- 判定是否还能继续下一小局
- 计算下一小局庄家
- 创建新的 `RoundState`
- 调用 `engine.StartRound(...)`
- 更新 `room.CurrentRound` / `room.Status`
- 替换 runtime 当前小局
- 广播最新 `room.snapshot` 与 `table.snapshot`

这个边界的好处是：单局规则仍留在 engine，而“跨局推进”保持在 service 编排层。

## 4. 推荐入口

第一版采用 HTTP 显式入口：

`POST /api/rooms/:roomCode/rounds/next`

原因：
- 它是一次性房间生命周期动作，不是高频实时指令
- 权限与状态错误更适合走普通请求响应
- 便于前端在结算弹层中明确调用
- 不会把 WS `player.action` 扩展成混合房间动作与牌桌动作的通道

请求身份：
- 继续沿用 token 恢复玩家身份
- token 来源与开局接口保持一致

建议响应：
```json
{
  "roomCode": "824613",
  "currentRound": 2,
  "status": "playing"
}
```

## 5. 服务接口设计

新增服务方法：

```go
func (s *RoomService) StartNextRoundByToken(roomCode string, token string) (*domain.RoundState, error)
```

内部私有编排方法：

```go
func (s *RoomService) startNextRound(roomCode string, playerID string) (*domain.Room, *domain.RoundState, error)
```

其中：
- `StartNextRoundByToken` 负责 token -> playerID 恢复
- `startNextRound` 负责真正的房间状态推进

## 6. 状态流转规则

### 6.1 可进入下一小局的前置条件

必须同时满足：
- 房间存在
- 调用者是房主
- 房间当前状态为 `playing`
- 当前 `RoundState` 存在
- 当前 `RoundState.Phase == settling`
- 当前 `RoundState.Result != nil`

若任一条件不满足，应拒绝启动。

### 6.2 整场结束判定

当房主显式触发下一局时，服务层按下面规则分支：
- 若 `room.CurrentRound + 1 > room.TotalRounds`，则不创建新的 `RoundState`
- 把房间状态改为 `finished`
- 后续由独立切片补上 `MatchSummary`

注意：
- 本次设计里，不把“最后一局结算完成”与“点击下一局按钮”混成同一步
- 最后一局结算后，房间仍先停留在当前结算结果可见状态
- 只有当房主显式触发下一局时，服务层才会发现已超出 `TotalRounds`，并把整场收束为 `finished`

### 6.3 下一小局庄家计算

优先规则：
- 若 `round.Result.WinnerSeats` 非空，使用 `round.Result.WinnerSeats[0]` 作为下一小局庄家
- 若本局为流局或没有赢家，继续沿用当前小局 `DealerSeatIndex`

约束：
- 本次先沿用当前 `WinnerSeats` 的顺序作为权威顺序
- 若未来需要更细化多家胡庄家规则，再单独扩展，不在本切片内展开

### 6.4 成功推进后的状态

若还能继续下一小局：
- 新建 `nextRound := domain.NewRound(room.CurrentRound+1, nextDealerSeatIndex)`
- 调用 `engine.StartRound(nextRound)`
- `room.CurrentRound = nextRound.RoundIndex`
- `room.Status = playing`
- `runtime.SetCurrentRound(nextRound)`

结果上表现为：
- 前一小局停在 `settling`
- 显式触发后切换为新的 `acting` 小局

## 7. 广播行为

### 7.1 成功开始下一小局时

服务层应依次触发：
- `PublishRoomSnapshot(room)`
- `PublishTableSnapshot(room.RoomCode, room.TotalRounds, nextRound)`

这样前端可以同时拿到：
- 房间当前局数变化
- 新一小局牌桌快照

### 7.2 整场结束时

当触发下一局但判定已超出 `TotalRounds`：
- 更新 `room.Status = finished`
- 广播 `PublishRoomSnapshot(room)`
- 暂不创建新的 `table.snapshot`

第一版先不新增专门的 `match.finished` 事件，避免扩大切片；前端可先依据 `room.status == finished` 收束页面。

## 8. 错误语义

建议沿用当前字符串错误风格，先保持简单直接：
- `room not found`
- `invalid token`
- `only owner can start next round`
- `room not playing`
- `round not found`
- `round is not settled`
- `round result not found`
- `match already finished`

其中关键区分：
- `room not playing`：房间还没开局，或已经不在对局态
- `round is not settled`：当前小局还没到允许推进下一局的阶段
- `match already finished`：再也不能创建下一小局

## 9. HTTP 层映射

新增路由：

`POST /api/rooms/:roomCode/rounds/next`

建议处理流程：
1. 从请求中取 `roomCode`
2. 从 header 或 query 中取 token（保持与现有 start 接口一致）
3. 调用 `roomService.StartNextRoundByToken(...)`
4. 成功时返回 200 与当前房间轮次信息
5. 失败时按现有 handler 风格映射为业务错误响应

这层不做麻将规则判断，只做：
- 参数形状读取
- token 提取
- 服务错误到 HTTP 响应的映射

## 10. 对现有代码结构的最小改动

建议最小增量如下：
- `internal/service/room_service.go`
  - 增加 `StartNextRoundByToken`
  - 增加 `startNextRound`
- `internal/transport/http/room_handler.go`
  - 增加下一小局启动 handler
- `internal/transport/http/router.go`
  - 注册 `POST /api/rooms/:roomCode/rounds/next`
- 测试补齐：service / http

暂不要求修改：
- `internal/engine/reaction_flow.go`
- `internal/transport/ws/handler.go`

因为这次不是在现有动作流里插入新动作，而是在结算后增加新的房间级入口。

## 11. 测试策略

### 11.1 Service 层测试

至少覆盖：

1. 房主可在结算后开启下一小局
   - 断言新 `RoundState.RoundIndex`
   - 断言新庄家
   - 断言 `room.CurrentRound` 已推进
   - 断言 runtime 已替换为新 round

2. 非房主不能开启下一小局

3. 未结算时不能开启下一小局
   - 例如当前 phase 仍是 `acting` 或 `responding`

4. 已到最后一局后再次触发
   - 不创建新 round
   - 房间状态变为 `finished`

5. token 无效时拒绝

6. 缺少赢家结果时拒绝
   - 防止仅 `phase == settling` 但 `Result == nil` 的不完整状态被推进

### 11.2 HTTP 层测试

至少覆盖：
- 成功调用返回 200
- 非房主返回权限错误
- 未结算返回业务错误
- 最后一局后触发时返回成功并体现 `finished` 状态

## 12. 实现顺序

推荐按 TDD 小步推进：

1. 先写 service 测试：房主在结算后成功开启下一小局
2. 看红灯后补 `StartNextRoundByToken` 最小实现
3. 再补 service 失败路径测试
4. 完成 service 层后写 HTTP handler 测试
5. 最后接路由

这样可以把“跨局推进”的业务规则先锁在服务层，再接入传输层。

## 13. 明确非目标

这次不做：
- 自动进入下一小局
- WebSocket `player.action` 触发下一小局
- 结算后自动生成完整 `MatchSummary`
- 多家胡时更复杂的连庄/抢庄变体规则
- 把整场累计状态整体下沉为新的 `MatchState` 编排重构

## 14. 完成标准

本切片完成的标准是：
- 当前小局结算后，房主可通过显式接口开始下一小局
- 下一小局局数正确递增
- 下一小局庄家取上一小局赢家
- 非房主、未结算、无效 token 等情况会被拒绝
- 当局数将超过 `TotalRounds` 时，不再创建新小局，并把房间状态收束为 `finished`
- 成功推进后，前端可通过现有 `room.snapshot` 与 `table.snapshot` 完成界面切换

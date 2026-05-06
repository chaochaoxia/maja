# 潮汕麻将整场汇总与结算设计

## 1. 本次范围与已确认决策

本文定义“单局结算如何标准化落地，以及整场结束后如何生成 `MatchSummary`”的后端设计。

本次已确认规则：
- 胡牌先算底分 1 分，再加码分
- 码分规则：
  - `1` 记 10 分，合计 11 分
  - `2/3/4/5` 记 5 分，合计 6 分
  - `6/7/8/9` 按牌面数字记分，合计分别为 7/8/9/10 分
  - `东南西北中发白` 记 5 分，合计 6 分
- 海底捞月或最后一轮放炮时，若场上已无牌可翻码，则直接以胡的那张牌作为码牌
- 所有胡牌倍数类规则都不叠加，只取命中的最高倍数
- 普通大胡项命中任一项即 2 倍：碰碰胡、混一色、七小对、三元、四喜、杠上开花、杠后弃牌放炮
- 天胡、地胡按 10 倍结算
- 十三幺按 13 倍结算
- 抢杠仅指抢补杠，由被抢补杠者承包三家后再按胡牌倍数结算
- 自摸时由其余三家各支付一份完整分数
- 点炮时由点炮者单独支付完整分数
- 一炮多响时由放炮者分别向每个胡牌者单独支付完整分数
- 暗杠按其余三家各支付 2 分
- 补杠按其余三家各支付 1 分
- 放杠按放杠者单独支付 2 分
- 杠分纳入整场汇总
- 跟张规则：庄家打出本局第一张牌后，若其余三家都在各自第一轮选择跟张，则庄家向这三家各支付 1 分；若期间出现碰或杠，则视为过轮，不结算跟张分
- 天胡定义：庄家起手 14 张直接胡
- 地胡定义：闲家起手 13 张后摸到第一张牌即自摸

本次纳入范围：
- 单局结算结果模型扩展
- 单局内杠分、跟张分、胡牌分的统一落账方式
- 整场结束时的 `MatchSummary` 聚合与持久化
- `RoundResult` 与 `MatchSummary` 的最小可用字段设计
- 对应测试策略与落地顺序

本次暂不纳入：
- 前端展示样式与交互细节
- 新的 WebSocket 汇总事件
- 更复杂的同分排名细则
- 完整复盘明细接口

## 2. 设计目标

这次设计要解决两个问题：
1. 单局内所有分数来源要有统一、可复用、可持久化的真相源
2. 整场结束时要基于这些单局结果稳定聚合出 `MatchSummary`

目标：
- 让 `RoundResult` 成为单局结算的唯一真相源
- 让 `MatchSummary` 只负责聚合，不重新发明结算规则
- 把杠分、跟张分、胡牌分统一折叠进可回放的 `ScoreDeltas`
- 保持 `engine` 负责单局规则推进，`service` 负责整场结束编排与落库

## 3. 总体方案

推荐方案为“先标准化单局结算，再聚合整场汇总”。

### 3.1 单局结算

每一小局在结束时输出一份完整 `RoundResult`，其中既保留赢家、来源座位等粗结果，也包含：
- 本局实际采用的码牌
- 本局采用的最高倍数及原因
- 杠分、跟张分、胡牌分的分项结果
- 本局最终 `ScoreDeltas`

### 3.2 整场汇总

整场结束时，服务层收集该房间所有已完成小局的 `RoundResult`，把每个座位的累计结果折叠成 `MatchSummary`：
- 总分
- 排名
- 胡牌次数
- 放炮次数
- 自摸次数
- 大胡次数
- 抢杠获胜次数
- 杠分累计
- 跟张分累计

## 4. 分层职责

### 4.1 Engine 负责什么

`engine` 继续只负责单个 `RoundState` 内的规则推进：
- 出牌、响应、摸牌、结算阶段切换
- 判定是否满足天胡、地胡、大胡、十三幺、抢补杠、杠后放炮等结算条件
- 在本局过程中累计杠分与跟张分账本
- 在结算时生成完整 `RoundResult`

`engine` 不负责：
- 整场最终排名
- `MatchSummary` 聚合
- `MatchSummary` 持久化
- 房间完成后的对外编排

### 4.2 RoomService 负责什么

`RoomService` 负责整场级编排：
- 在整场结束分支触发 `MatchSummary` 生成
- 收集所有已完成小局结果
- 聚合出 `MatchSummary`
- 调用 `SaveMatchSummary`
- 维护房间状态与生命周期收束

### 4.3 Store 负责什么

`store.Repository` 继续只负责持久化：
- 保存单局 `RoundResult`
- 保存整场 `MatchSummary`

仓储层不参与算分，不解释麻将规则。

## 5. 单局结算字段设计

### 5.1 `RoundResult`

建议扩展 `internal/domain/result.go` 中的 `RoundResult`，保留现有字段并新增：

```go
type RoundResult struct {
    WinnerSeats             []int
    WinType                 string
    SourceSeat              int
    ScoreDeltas             map[int]int
    IsLiuju                 bool

    PaymentType             string
    BonusTile               Tile
    BonusTileSource         string
    BaseScore               int
    AppliedMultiplier       int
    AppliedMultiplierReason string
    HuScoreDeltas           map[int]int
    GangScoreDeltas         map[int]int
    FollowDealerScoreDeltas map[int]int
}
```

字段含义：
- `PaymentType`：本次胡牌支付关系，建议值为 `zimo`、`dianpao`、`multi_hu`、`qiang_bugang`
- `BonusTile`：本局实际使用的码牌
- `BonusTileSource`：`wall` 或 `winning_tile`
- `BaseScore`：底分加码分后的单份基础分
- `AppliedMultiplier`：实际采用的最高倍数
- `AppliedMultiplierReason`：最终生效倍数的原因，如 `pengpenghu`、`tianhu`、`shisanyao`
- `HuScoreDeltas`：胡牌部分分数变化
- `GangScoreDeltas`：本局杠分累计变化
- `FollowDealerScoreDeltas`：本局跟张分变化
- `ScoreDeltas`：最终总分变化，必须等于 `HuScoreDeltas + GangScoreDeltas + FollowDealerScoreDeltas`

### 5.2 倍数原因建议值

建议统一枚举：
- `normal`
- `pengpenghu`
- `hunyise`
- `qixiaodui`
- `sanyuan`
- `sixi`
- `gangshangkaihua`
- `ganghoupao`
- `tianhu`
- `dihu`
- `shisanyao`

## 6. 整场汇总字段设计

### 6.1 `MatchSummary`

建议保持 `MatchSummary` 为整场顶层结果：

```go
type MatchSummary struct {
    Rankings []PlayerRanking
}
```

### 6.2 `PlayerRanking`

建议在现有基础上扩展：

```go
type PlayerRanking struct {
    Rank               int
    Nickname           string
    Score              int
    HuCount            int
    DiscardLossCount   int
    WinRounds          int
    ZimoCount          int
    BigHuCount         int
    QiangGangWinCount  int
    HuScore            int
    GangScore          int
    FollowDealerScore  int
}
```

字段含义：
- `Score`：整场总分
- `HuCount`：胡牌次数
- `DiscardLossCount`：点炮或一炮多响中作为支付方的次数
- `WinRounds`：获胜小局数
- `ZimoCount`：自摸获胜次数
- `BigHuCount`：命中普通大胡 2 倍的次数
- `QiangGangWinCount`：抢补杠获胜次数
- `HuScore`：胡牌部分累计得分
- `GangScore`：杠分累计得分
- `FollowDealerScore`：跟张分累计得分

## 7. 结算口径

### 7.1 码分与基础分

基础分计算方式：
- `BaseScore = 1 + bonusScore(BonusTile)`

码分函数：
- `1` -> 10
- `2/3/4/5` -> 5
- `6/7/8/9` -> 数字本身
- `东南西北中发白` -> 5

若海底捞月或最后一轮放炮时无法从牌墙取码：
- `BonusTileSource = winning_tile`
- 直接使用胡牌那张牌作为 `BonusTile`

### 7.2 倍数选择

所有胡牌倍数类规则都不叠加，只取最高倍数：
- 普通大胡任一项：2 倍
- 天胡 / 地胡：10 倍
- 十三幺：13 倍

因此：
- `AppliedMultiplier` 只记录最终最高值
- `AppliedMultiplierReason` 只记录最终生效原因

### 7.3 支付关系

- 自摸：其余三家各支付一份完整胡牌分
- 点炮：点炮者支付一份完整胡牌分
- 一炮多响：放炮者分别向每个胡牌者支付一份完整胡牌分
- 抢杠：仅指抢补杠，被抢补杠者承包三家
- 杠后摸牌再弃牌被胡：按杠后弃牌放炮处理，属于普通大胡 2 倍来源之一

### 7.4 杠分

- 暗杠：其余三家各付 2 分
- 补杠：其余三家各付 1 分
- 放杠：放杠者单独付 2 分

杠分在小局进行过程中即可落到账本，不必等到最终胡牌时才计算。

### 7.5 跟张分

在本局开局后的第一轮内：
- 庄家打出第一张牌后，若其余三家都在各自第一轮选择跟张，则庄家向这三家各支付 1 分
- 若期间发生碰或杠，则视为过轮，不结算跟张分

跟张分同样在小局过程中落到账本。

## 8. 单局运行时账本设计

为了把胡牌分、杠分、跟张分统一合并，建议在 `RoundState` 运行时新增本局累计账本：

```go
type RoundState struct {
    ...
    PendingGangScoreDeltas         map[int]int
    PendingFollowDealerScoreDeltas map[int]int
}
```

用途：
- 当暗杠、补杠、放杠发生时，立即更新 `PendingGangScoreDeltas`
- 当跟张条件满足时，立即更新 `PendingFollowDealerScoreDeltas`
- 小局结算时，再由胡牌结算器产出 `HuScoreDeltas`
- 最终三者合并为 `ScoreDeltas`

这样可以避免把杠分和跟张分重算一遍，也能让小局内积分变化来源更清楚。

## 9. 整场结束生成链路

当 `RoomService` 判定整场结束时：
1. 房间状态切换为 `finished`
2. 收集该房间所有已完成小局的 `RoundResult`
3. 按座位聚合累计结果，生成 `MatchSummary`
4. 调用 `SaveMatchSummary`
5. 继续保留房间最终状态供前端读取

`MatchSummary` 聚合原则：
- `Score`：累加每局 `ScoreDeltas[seat]`
- `HuScore`：累加每局 `HuScoreDeltas[seat]`
- `GangScore`：累加每局 `GangScoreDeltas[seat]`
- `FollowDealerScore`：累加每局 `FollowDealerScoreDeltas[seat]`
- `HuCount`：该座位出现在 `WinnerSeats` 的次数
- `DiscardLossCount`：该座位作为点炮者、被抢补杠承包者或一炮多响支付方的次数
- `WinRounds`：该座位获胜的小局数
- `ZimoCount`：`PaymentType == zimo` 且该座位为赢家的次数
- `BigHuCount`：`AppliedMultiplier == 2` 且获胜的次数
- `QiangGangWinCount`：`PaymentType == qiang_bugang` 且该座位为赢家的次数

## 10. 排名规则

第一版排名按 `Score` 降序排列。

若出现同分：
- 先允许并列分数
- 为了保证输出稳定，实际排序时按座位索引升序打破顺序并列

这样可以保持结果稳定，同时不额外引入复杂同分细则。

## 11. 对现有代码结构的最小改动

建议最小增量如下：
- `internal/domain/result.go`
  - 扩展 `RoundResult`
  - 扩展 `PlayerRanking`
- `internal/domain/round.go`
  - 为 `RoundState` 增加本局累计账本字段
- `internal/engine/...`
  - 增加单局分数账本更新逻辑
  - 增加完整结算输出逻辑
- `internal/service/room_service.go`
  - 在整场结束分支触发 `MatchSummary` 聚合与持久化
- `internal/store/models.go`
  - 视结果结构需要调整 `SummaryJSON` 序列化内容对应的领域结构
- `internal/store/...`
  - 复用现有 `SaveMatchSummary`

## 12. 测试策略

### 12.1 结算规则测试

至少覆盖：
1. 码分规则
   - `1`、`2`、`7`、字牌
2. 海底无码取胡牌作码
3. 普通大胡取 2 倍
4. 天胡取 10 倍
5. 地胡取 10 倍
6. 十三幺取 13 倍
7. 多种倍数同时命中时只取最高倍
8. 自摸支付三家
9. 点炮支付一家
10. 一炮多响分别结算
11. 抢补杠承包三家
12. 杠后弃牌放炮归为大胡 2 倍

### 12.2 杠分与跟张测试

至少覆盖：
1. 暗杠三家各付 2 分
2. 补杠三家各付 1 分
3. 放杠单家付 2 分
4. 庄家第一张后其余三家全部跟张，庄家各付 1 分
5. 第一轮中出现碰或杠，不触发跟张分

### 12.3 MatchSummary 聚合测试

至少覆盖：
1. 多局 `ScoreDeltas` 正确累加为总分
2. 胡牌次数、放炮次数、自摸次数正确统计
3. 杠分与跟张分正确拆分到分项统计
4. 一炮多响时单局对多赢家的统计正确
5. 同分时按座位索引稳定排序
6. 整场结束时调用 `SaveMatchSummary`

## 13. 实现顺序

推荐按 TDD 小步推进：
1. 先写纯结算规则测试，锁住码分、倍数、支付关系
2. 再写杠分与跟张账本测试
3. 补 `RoundResult` 与 `RoundState` 字段
4. 实现单局结算器与账本合并逻辑
5. 再写 `MatchSummary` 聚合测试
6. 在 `RoomService` 整场结束分支接入聚合与保存
7. 最后补 HTTP 或 WS 的读取入口（若需要）

## 14. 明确非目标

这次不做：
- 前端战绩页完整展示实现
- 汇总结果的 WebSocket 主动广播
- 更复杂的战绩回放与牌谱功能
- 重新设计整套房间持久化模型

## 15. 完成标准

本切片完成的标准是：
- 单局结束后可生成完整、可解释的 `RoundResult`
- 杠分、跟张分、胡牌分都能统一合并为权威 `ScoreDeltas`
- 整场结束时可自动聚合出 `MatchSummary`
- `MatchSummary` 能正确反映总分、排名和核心统计项
- 相关规则都由自动化测试覆盖，而不是散落在 service 或 handler 中隐式计算

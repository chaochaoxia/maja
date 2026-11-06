import { toDongfengTable } from '../components/dongfeng/fromTableState'
import { planTableMotion } from '../components/dongfeng/tableMotion'
import type { TableState } from '../types/protocol'

function state(overrides: Partial<TableState> = {}): TableState {
  return {
    roomCode: '824613',
    roundIndex: 2,
    totalRounds: 8,
    remainingTiles: 31,
    phase: 'acting',
    networkStatus: '网络正常',
    phaseText: '当前阶段：出牌中',
    currentEvent: '当前事件：轮到你出牌',
    opponents: [
      { seatIndex: 1, nickname: '下家', score: 1, online: true, melds: [['1万', '1万', '1万']] },
      { seatIndex: 2, nickname: '对家', score: 2, online: true, melds: [] },
      { seatIndex: 3, nickname: '上家', score: 3, online: true, melds: [['东', '东', '东', '东']] },
    ],
    selfPlayer: { seatIndex: 0, nickname: '本家', score: 4, online: true, melds: [] },
    selfMelds: [['白', '白', '白']],
    handTiles: ['2万', '9筒'],
    latestDraw: '9筒',
    selfActions: [],
    centerDiscards: {
      top: ['3万'],
      left: ['1筒'],
      right: ['9条'],
      bottom: ['东'],
    },
    countdown: 8,
    ...overrides,
  }
}

describe('toDongfengTable', () => {
  it('seats the next player on the right and the previous player on the left', () => {
    const model = toDongfengTable({
      state: state(),
      displayHand: ['2万', '9筒'],
      separateDraw: true,
      countdown: 8,
    })

    expect(model.right.name).toBe('下家')
    expect(model.right.discards).toEqual(['1筒'])
    expect(model.right.melds).toEqual([['1万', '1万', '1万']])
    expect(model.left.name).toBe('上家')
    expect(model.left.discards).toEqual(['9条'])
    expect(model.top.name).toBe('对家')
    expect(model.top.discards).toEqual(['3万'])
    expect(model.top.concealed).toBe(13)
    expect(model.right.concealed).toBe(10)
    expect(model.left.concealed).toBe(10)
    expect(model.self.discards).toEqual(['东'])
    expect(model.self.hand.map((card) => card.tile)).toEqual(['2万'])
    expect(model.self.draw?.tile).toBe('9筒')
    expect(model.centerValue).toBe('31')
  })

  it('keeps the drawn tile in the closed hand outside your acting turn', () => {
    const model = toDongfengTable({
      state: state(),
      displayHand: ['2万', '9筒'],
      separateDraw: false,
      countdown: 5,
    })

    expect(model.self.draw).toBeNull()
    expect(model.self.hand.map((card) => card.tile)).toEqual(['2万', '9筒'])
  })
})

describe('planTableMotion', () => {
  it('flies the discarded tile and deals the replacement draw', () => {
    expect(planTableMotion({
      previousHand: ['1万', '2万'],
      previousDiscards: [],
      nextHand: ['1万', '3万'],
      nextDiscards: ['2万'],
      nextLatestDraw: '3万',
      acting: true,
    })).toEqual({ discardTile: '2万', dealDraw: true })
  })

  it('does not animate a full hand replacement', () => {
    expect(planTableMotion({
      previousHand: ['1万', '2万', '3万', '9万', '7筒'],
      previousDiscards: ['东', '白'],
      nextHand: ['5条'],
      nextDiscards: ['9筒'],
      nextLatestDraw: '5条',
      acting: true,
    })).toEqual({ discardTile: null, dealDraw: false })
  })

  it('does not fly a tile that left the hand for a meld', () => {
    expect(planTableMotion({
      previousHand: ['5条', '5条', '1万'],
      previousDiscards: ['9筒'],
      nextHand: ['1万'],
      nextDiscards: ['9筒'],
      nextLatestDraw: '',
      acting: false,
    })).toEqual({ discardTile: null, dealDraw: false })
  })
})

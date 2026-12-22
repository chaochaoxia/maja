import type { TableState } from '../types/protocol'

const table: TableState = {
  roomCode: '824613',
  roundIndex: 3,
  totalRounds: 8,
  remainingTiles: 0,
  phase: 'settling',
  networkStatus: '网络正常',
  phaseText: '当前阶段：结算中',
  currentEvent: '当前事件：你 · 自摸胡',
  opponents: [
    { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [['5条', '5条', '5条']] },
    { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: [['东', '东', '东', '东']] },
    { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: [['8筒', '8筒', '8筒']] },
  ],
  selfPlayer: { seatIndex: 0, nickname: '你', score: 4, online: true, melds: [['1万', '1万', '1万']] },
  selfMelds: [['1万', '1万', '1万']],
  handTiles: ['2万', '3万', '4万', '6筒', '7筒', '8筒', '9筒', '东', '东', '白'],
  latestDraw: '',
  selfActions: [],
  centerDiscards: {
    top: ['3万', '7万', '2条'],
    left: ['1筒', '5筒'],
    right: ['8筒', '9条'],
    bottom: ['东', '白', '5条'],
  },
  countdown: 0,
}

export const roundSettleExample: TableState = {
  ...table,
  roundResult: {
    title: '本局结算',
    winnerLine: '你 · 自摸胡',
    bonusTile: '5筒',
    patternLabel: '碰碰胡',
    multiplierLabel: '2倍',
    gangScores: [
      { nickname: '你', delta: 3 },
      { nickname: '林叔', delta: -3 },
      { nickname: '阿强', delta: 0 },
      { nickname: '阿发', delta: 0 },
    ],
    huScores: [
      { nickname: '你', delta: 3 },
      { nickname: '林叔', delta: 1 },
      { nickname: '阿强', delta: -2 },
      { nickname: '阿发', delta: -2 },
    ],
    hands: [
      {
        seatLabel: '本家',
        nickname: '你',
        delta: 6,
        winner: true,
        melds: [
          ['1万', '1万', '1万'],
          ['5条', '5条', '5条'],
          ['东', '东', '东', '东'],
        ],
        concealed: ['6筒', '6筒', '6筒', '白'],
        winningTile: '白',
      },
      {
        seatLabel: '下家',
        nickname: '林叔',
        delta: -2,
        melds: [['2筒', '2筒', '2筒']],
        concealed: ['4万', '5万', '6万', '9筒', '9筒', '1条', '2条', '3条', '南', '南'],
      },
      {
        seatLabel: '对家',
        nickname: '阿强',
        delta: -2,
        melds: [['中', '中', '中', '中']],
        concealed: ['2万', '3万', '4万', '7筒', '8筒', '9筒', '1条', '2条', '3条'],
      },
      {
        seatLabel: '上家',
        nickname: '阿发',
        delta: -2,
        melds: [['8筒', '8筒', '8筒']],
        concealed: ['7万', '8万', '9万', '4条', '5条', '6条', '北', '北', '发', '发'],
      },
    ],
    deltas: [
      { nickname: '你', delta: 6 },
      { nickname: '林叔', delta: -2 },
      { nickname: '阿强', delta: -2 },
      { nickname: '阿发', delta: -2 },
    ],
    roundScores: [
      { nickname: '你', delta: 6 },
      { nickname: '林叔', delta: -2 },
      { nickname: '阿强', delta: -2 },
      { nickname: '阿发', delta: -2 },
    ],
    totalScores: [
      { nickname: '你', score: 10 },
      { nickname: '林叔', score: 0 },
      { nickname: '阿强', score: -3 },
      { nickname: '阿发', score: -1 },
    ],
    expRewards: [
      {
        seatIndex: 0,
        userId: 'u-self',
        nickname: '你',
        gained: 2,
        wonHu: true,
        totalExp: 451,
        levelBefore: 5,
        levelAfter: 6,
        titleAfter: '红中批发商',
        leveledUp: true,
      },
      {
        seatIndex: 1,
        userId: 'u-1',
        nickname: '林叔',
        gained: 1,
        totalExp: 185,
        levelBefore: 4,
        levelAfter: 4,
        titleAfter: '已读乱胡王',
      },
    ],
  },
}

export const matchEndExample: TableState = {
  ...table,
  roundIndex: 8,
  phaseText: '当前阶段：整场结束',
  currentEvent: '当前事件：本场已结束',
  matchSummary: {
    rankings: [
      { rank: 1, nickname: '你', score: 10, huCount: 4, discardLossCount: 1, winRounds: 4 },
      { rank: 2, nickname: '林叔', score: 2, huCount: 2, discardLossCount: 1, winRounds: 2 },
      { rank: 3, nickname: '阿发', score: -4, huCount: 1, discardLossCount: 2, winRounds: 1 },
      { rank: 4, nickname: '阿强', score: -8, huCount: 1, discardLossCount: 4, winRounds: 1 },
    ],
  },
}

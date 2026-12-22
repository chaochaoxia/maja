import type { DongfengTableModel, HandCard } from './types'

export const sampleHand: HandCard[] = [
  { id: 'h1', tile: '1万' },
  { id: 'h2', tile: '2万' },
  { id: 'h3', tile: '3万' },
  { id: 'h4', tile: '4万' },
  { id: 'h5', tile: '5万' },
  { id: 'h6', tile: '6万' },
  { id: 'h7', tile: '7万', lack: true },
  { id: 'h8', tile: '8万' },
  { id: 'h9', tile: '9万' },
  { id: 'h10', tile: '1筒' },
  { id: 'h11', tile: '2筒' },
  { id: 'h12', tile: '5筒' },
  { id: 'h13', tile: '9筒' },
]

export const sampleDraw: HandCard = { id: 'd0', tile: '8筒' }

export const sampleSelfDiscards = ['6万', '4万', '8万', '2筒', '9万', '1万', '5筒', '东']

export function sampleDeck() {
  return ['3万', '6筒', '4条', '东', '8万', '2条', '中', '4万', '1筒', '2万']
}

export function createSampleTable(input: {
  hand: HandCard[]
  draw: HandCard | null
  selfDiscards: string[]
  rightWall: number
}): DongfengTableModel {
  return {
    windLabel: '东风圈',
    countdown: '55',
    centerValue: '26',
    caption: '塞狗红中',
    captionDetail: '底分：1分',
    selfScore: '7.95万',
    selfAvatar: 'avatar-1',
    selfLevel: 10,
    selfTitle: '万物皆可胡',
    selfWind: '东',
    selfIsDealer: true,
    activeDirection: 'self',
    latestDiscardSeat: 'self',
    walls: { top: 14, left: 14, right: input.rightWall, bottom: 14 },
    self: {
      melds: [
        ['1万', '1万', '1万'],
        ['5万', '5万', '5万'],
      ],
      hand: input.hand,
      draw: input.draw,
      discards: input.selfDiscards,
      currentTurn: true,
    },
    top: {
      name: '对家',
      score: '4800',
      avatar: 'avatar-3',
      level: 9,
      title: '人形自走挂',
      badge: '万',
      wind: '西',
      online: true,
      concealed: 13,
      melds: [
        ['1万', '1万', '1万'],
        ['9万', '9万', '9万', '9万'],
      ],
      discards: ['1万', '2万', '3万', '4万', '5万', '6万', '7万', '8万', '9万', '1筒', '2筒', '5筒', '9筒', '东', '中', '6筒'],
    },
    left: {
      name: '上家',
      score: '4800',
      avatar: 'avatar-4',
      level: 7,
      title: '牌桌土匪头',
      badge: '万',
      wind: '北',
      online: true,
      concealed: 7,
      melds: [
        ['2筒', '2筒', '2筒'],
        ['5万', '5万', '5万'],
      ],
      discards: ['2筒', '东', '5万', '9万', '1万', '3万', '8万', '中', '4条', '6筒', '7万', '2万', '9筒'],
    },
    right: {
      name: '下家',
      score: '6000',
      avatar: 'avatar-2',
      level: 6,
      title: '红中批发商',
      wind: '南',
      online: true,
      concealed: 7,
      melds: [
        ['中', '中', '中', '中'],
        ['1万', '1万', '1万'],
      ],
      discards: ['5筒', '中', '7万', '2万', '9筒', '1筒', '4万', '东', '8万', '2条', '6万', '3万', '1万'],
    },
  }
}

export type LevelTierMeta = {
  level: number
  title: string
  minExp: number
  styleName: string
  perk: string
}

export const LEVEL_TIERS: LevelTierMeta[] = [
  { level: 1, title: '纯血大冤种', minExp: 0, styleName: '青石素纹', perk: '坐下即开启点炮做慈善模式' },
  { level: 2, title: '麻将绝缘体', minExp: 30, styleName: '翠竹玉绿', perk: '十三张牌各过各的，互相不认识' },
  { level: 3, title: '见牌就碰怪', minExp: 80, styleName: '青瓷碧水', perk: '毁顺子也要碰，主打一个响亮' },
  { level: 4, title: '已读乱胡王', minExp: 160, styleName: '琉璃星蓝', perk: '牌没看明白，手先点胡了' },
  { level: 5, title: '暗中扣牌鼠', minExp: 280, styleName: '紫禁绛紫', perk: '宁可自己不胡，也要卡死下家绝张' },
  { level: 6, title: '红中批发商', minExp: 450, styleName: '琥珀赤金', perk: '别人求一张红中，你手里跟进货一样' },
  { level: 7, title: '牌桌土匪头', minExp: 680, styleName: '烈焰朱金', perk: '连庄刮地皮，三家筹码全进你兜里' },
  { level: 8, title: '发牌机亲戚', minExp: 980, styleName: '曜金翡翠', perk: '要啥来啥，牌墙疑似被你暗中充值' },
  { level: 9, title: '人形自走挂', minExp: 1400, styleName: '极光星穹', perk: '牌友连夜查你代码，怀疑开了透视' },
  { level: 10, title: '万物皆可胡', minExp: 2000, styleName: '至尊御金', perk: '终极抽象雀神：随便抓把牌都能硬胡' },
]

export function getLevelTier(level?: number): LevelTierMeta | null {
  if (!level || level < 1) {
    return null
  }
  const clamped = Math.min(LEVEL_TIERS.length, Math.max(1, Math.floor(level)))
  return LEVEL_TIERS[clamped - 1]
}

export function levelClassName(level?: number): string {
  if (!level || level < 1) {
    return ''
  }
  const clamped = Math.min(10, Math.max(1, Math.floor(level)))
  return `df-lv-${clamped}`
}

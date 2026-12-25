import { useId } from 'react'

type Props = {
  id: string
  tier: number
  size?: number
}

export function achievementTierLabel(tier: number, category?: 'tiered' | 'legend'): string {
  if (tier <= 0) return '未解锁'
  if (category === 'legend') return '传说'
  switch (tier) {
    case 1:
      return 'Lv.1 铜阶'
    case 2:
      return 'Lv.2 银阶'
    case 3:
      return 'Lv.3 金阶'
    default:
      return 'Lv.4 传说'
  }
}

export function achievementTierClass(tier: number): string {
  if (tier <= 0) return 'tier-0'
  if (tier === 1) return 'tier-1'
  if (tier === 2) return 'tier-2'
  if (tier === 3) return 'tier-3'
  return 'tier-4'
}

type Palette = {
  rimA: string
  rimB: string
  bgA: string
  bgB: string
  ink: string
  accent: string
}

function tierPalette(tier: number): Palette {
  switch (tier) {
    case 1: // 墨铜
      return {
        rimA: '#e09f67',
        rimB: '#7a451f',
        bgA: '#2a1a12',
        bgB: '#160d09',
        ink: '#f5cfa8',
        accent: '#d9833f',
      }
    case 2: // 霜银
      return {
        rimA: '#f1f5f9',
        rimB: '#64748b',
        bgA: '#1d2834',
        bgB: '#0f1722',
        ink: '#f8fafc',
        accent: '#94c5ff',
      }
    case 3: // 鎏金
      return {
        rimA: '#fef08a',
        rimB: '#b45309',
        bgA: '#2b200d',
        bgB: '#140e06',
        ink: '#fff7cc',
        accent: '#fbbf24',
      }
    case 4: // 传说紫金
      return {
        rimA: '#f5d0fe',
        rimB: '#9333ea',
        bgA: '#2c113d',
        bgB: '#120821',
        ink: '#fef08a',
        accent: '#e879f9',
      }
    default: // 未解锁暗玉
      return {
        rimA: '#4b5e57',
        rimB: '#26332e',
        bgA: '#131d19',
        bgB: '#0a110e',
        ink: '#647870',
        accent: '#4d615a',
      }
  }
}

function renderGlyph(id: string, p: Palette) {
  switch (id) {
    case 'hu_saint': // 天选胡牌圣体：双翼帝冠 + 宝石
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <path d="M13 33 L16 18 L24 25 L32 14 L40 25 L48 18 L51 33 Z" fill={p.accent} fillOpacity="0.28" />
          <path d="M14 37 H50" strokeWidth="2.6" />
          <circle cx="32" cy="12" r="2.6" fill={p.ink} stroke="none" />
          <circle cx="15" cy="16" r="2" fill={p.ink} stroke="none" />
          <circle cx="49" cy="16" r="2" fill={p.ink} stroke="none" />
          <path d="M27 42 H37" stroke={p.accent} strokeWidth="2.4" />
        </g>
      )
    case 'dianpao_charity': // 点炮慈善大师：礼炮筒 + 飞出金币与火花
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <path d="M15 44 L29 24 L40 33 L24 48 Z" fill={p.accent} fillOpacity="0.28" />
          <path d="M35 24 L42 17 M42 25 L49 23 M39 14 L40 19" stroke={p.accent} strokeWidth="2.2" />
          <circle cx="47" cy="15" r="4.5" fill={p.ink} fillOpacity="0.25" />
          <path d="M47 12.5 V17.5 M45 15 H49" strokeWidth="1.6" />
          <circle cx="20" cy="46" r="3" />
        </g>
      )
    case 'hongzhong_wholesale': // 红中进货渠道：叠摞麻将牌 + 红中印
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <rect x="14" y="20" width="22" height="28" rx="4" fill={p.bgA} />
          <rect x="24" y="14" width="24" height="32" rx="4.5" fill={p.accent} fillOpacity="0.24" />
          <path d="M30 24 H42 V32 H30 Z" strokeWidth="2" />
          <path d="M36 19 V39" strokeWidth="2.4" />
        </g>
      )
    case 'wall_cleaner': // 牌墙清道夫：扫帚横扫牌墙与浪纹
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <path d="M44 13 L28 31" strokeWidth="2.6" />
          <path d="M22 29 L33 38 L24 47 L13 38 Z" fill={p.accent} fillOpacity="0.3" />
          <path d="M16 41 L21 45 M20 37 L25 41" strokeWidth="1.6" />
          <path d="M34 45 Q40 41 46 45 T52 45" stroke={p.accent} strokeWidth="2.2" />
        </g>
      )
    case 'zimo_engine': // 自摸永动机：循环光环 + 中心发光麻将牌
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <rect x="24" y="19" width="16" height="24" rx="3.5" fill={p.accent} fillOpacity="0.26" />
          <circle cx="32" cy="31" r="3" fill={p.ink} stroke="none" />
          <path d="M14 27 A19 19 0 0 1 46 18" stroke={p.accent} strokeWidth="2.2" />
          <path d="M45 13 L47 19 L41 19" stroke={p.accent} strokeWidth="2" />
          <path d="M50 37 A19 19 0 0 1 18 46" stroke={p.accent} strokeWidth="2.2" />
          <path d="M19 51 L17 45 L23 45" stroke={p.accent} strokeWidth="2" />
        </g>
      )
    case 'table_regular': // 牌桌钉子户：牌桌菱形 + 牢牢铆钉
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <polygon points="32,26 51,36 32,46 13,36" fill={p.accent} fillOpacity="0.22" />
          <ellipse cx="32" cy="18" rx="9" ry="3.6" fill={p.ink} fillOpacity="0.25" />
          <path d="M32 22 V36" strokeWidth="3.2" />
          <circle cx="32" cy="36" r="2.2" fill={p.accent} stroke="none" />
        </g>
      )
    case 'four_hongzhong': // 四中直接下班：四张扇形红中 + 射线
      return (
        <g stroke={p.ink} strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <rect x="13" y="21" width="13" height="22" rx="3" transform="rotate(-18 19 32)" fill={p.bgA} />
          <rect x="21" y="17" width="13" height="22" rx="3" transform="rotate(-6 27 28)" fill={p.bgA} />
          <rect x="30" y="17" width="13" height="22" rx="3" transform="rotate(6 36 28)" fill={p.bgA} />
          <rect x="38" y="21" width="13" height="22" rx="3" transform="rotate(18 44 32)" fill={p.accent} fillOpacity="0.32" />
          <path d="M32 10 V14 M22 12 L24 15 M42 12 L40 15" stroke={p.accent} strokeWidth="2.2" />
          <path d="M27 31 H37 V37 H27 Z M32 27 V41" strokeWidth="2" />
        </g>
      )
    case 'pure_no_wild': // 纯血零赖战神：战盾 + 闪耀纯星
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <path d="M32 13 L48 19 V32 C48 41 41 47 32 51 C23 47 16 41 16 32 V19 Z" fill={p.accent} fillOpacity="0.24" />
          <path d="M32 21 L34.6 27.6 L41.5 28.4 L36.2 33 L37.8 39.8 L32 36.2 L26.2 39.8 L27.8 33 L22.5 28.4 L29.4 27.6 Z" fill={p.ink} fillOpacity="0.88" stroke="none" />
        </g>
      )
    case 'gang_bloom': // 杠完就胡离谱：四连杠底 + 绽放莲花
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <rect x="14" y="38" width="8" height="10" rx="2" fill={p.bgA} />
          <rect x="23" y="38" width="8" height="10" rx="2" fill={p.bgA} />
          <rect x="32" y="38" width="8" height="10" rx="2" fill={p.bgA} />
          <rect x="41" y="38" width="8" height="10" rx="2" fill={p.bgA} />
          <path d="M32 14 C37 21 37 29 32 35 C27 29 27 21 32 14 Z" fill={p.accent} fillOpacity="0.4" />
          <path d="M32 35 C23 32 19 25 22 19 C27 22 30 27 32 35 Z" fill={p.ink} fillOpacity="0.22" />
          <path d="M32 35 C41 32 45 25 42 19 C37 22 34 27 32 35 Z" fill={p.ink} fillOpacity="0.22" />
        </g>
      )
    case 'multi_hu': // 一炮全桌买单：三向冲击星爆
      return (
        <g stroke={p.ink} strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <polygon points="32,14 36,24 47,21 41,31 50,39 38,39 36,49 30,40 19,45 24,34 14,27 25,25" fill={p.accent} fillOpacity="0.34" />
          <circle cx="32" cy="32" r="4.2" fill={p.ink} stroke="none" />
        </g>
      )
    case 'bird_radar': // 抓鸟雷达满格：雷达同心环 + 玉鸟剪影
      return (
        <g stroke={p.ink} strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <circle cx="32" cy="32" r="17" strokeOpacity="0.45" />
          <circle cx="32" cy="32" r="10.5" stroke={p.accent} strokeDasharray="3 3" />
          <path d="M32 13 V19 M32 45 V51 M13 32 H19 M45 32 H51" stroke={p.accent} strokeWidth="1.8" />
          <path d="M23 35 C26 27 33 24 41 25 C38 29 38 35 32 38 C28 40 24 38 23 35 Z" fill={p.ink} fillOpacity="0.88" stroke="none" />
          <circle cx="35.5" cy="28.5" r="1.2" fill={p.bgB} stroke="none" />
        </g>
      )
    case 'dealer_weld': // 焊死庄家位：烈焰徽章 + 三连庄折线
      return (
        <g stroke={p.ink} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none">
          <path d="M32 12 C39 19 46 25 46 34 C46 43 40 49 32 49 C24 49 18 43 18 34 C18 27 22 22 25 19 C25 23 27 25 29 24 C29 19 30 15 32 12 Z" fill={p.accent} fillOpacity="0.3" />
          <path d="M25 32 L32 26 L39 32 M25 38 L32 32 L39 38 M25 44 L32 38 L39 44" strokeWidth="2.2" />
        </g>
      )
    default:
      return <circle cx="32" cy="32" r="10" stroke={p.ink} strokeWidth="2" fill="none" />
  }
}

export function AchievementIcon({ id, tier, size = 44 }: Props) {
  const uid = useId().replace(/:/g, '')
  const p = tierPalette(tier)
  const isLegend = tier >= 4

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      className={`df-ach-svg ${achievementTierClass(tier)}`}
      aria-hidden="true"
    >
      <defs>
        <linearGradient id={`rim-${uid}`} x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor={p.rimA} />
          <stop offset="100%" stopColor={p.rimB} />
        </linearGradient>
        <radialGradient id={`bg-${uid}`} cx="35%" cy="28%" r="72%">
          <stop offset="0%" stopColor={p.bgA} />
          <stop offset="100%" stopColor={p.bgB} />
        </radialGradient>
      </defs>

      {/* 八角御牌底座（高阶带外星芒装饰） */}
      {isLegend ? (
        <polygon
          points="32,2 44,7 57,15 62,32 57,49 44,57 32,62 20,57 7,49 2,32 7,15 20,7"
          fill="none"
          stroke={`url(#rim-${uid})`}
          strokeWidth="1.4"
          strokeOpacity="0.7"
        />
      ) : null}
      <polygon
        points="20,5 44,5 59,20 59,44 44,59 20,59 5,44 5,20"
        fill={`url(#bg-${uid})`}
        stroke={`url(#rim-${uid})`}
        strokeWidth={tier >= 3 ? '2.8' : '2.2'}
      />
      <polygon
        points="22,9 42,9 55,22 55,42 42,55 22,55 9,42 9,22"
        fill="none"
        stroke={p.rimA}
        strokeWidth="0.9"
        strokeOpacity={tier > 0 ? '0.42' : '0.18'}
      />

      {renderGlyph(id, p)}
    </svg>
  )
}

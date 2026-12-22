import { useMemo, type CSSProperties } from 'react'
import { Crown, Sparkles } from 'lucide-react'
import type { VfxQuality } from '../../app/theme-context'
import type { TableEffect, TableEffectKind } from '../../types/protocol'
import { avatarImageSrc } from './avatars'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'
import { Face } from './tiles'
import type { SeatDirection } from './types'
import '../../styles/callEffects.css'

export type VfxTier = 0 | 1 | 2 | 3 | 4

export function resolveVfxTier(level?: number, quality: VfxQuality = 'fancy'): VfxTier {
  if (quality === 'simple') {
    return 0
  }
  const lv = Math.max(0, Math.floor(level ?? 0))
  if (lv >= 9) return 4
  if (lv >= 7) return 3
  if (lv >= 5) return 2
  if (lv >= 3) return 1
  return 0
}

export function resolveEffectTiming(
  level: number | undefined,
  kind: TableEffectKind,
  quality: VfxQuality = 'fancy',
): { durationMs: number; settleDelayMs: number } {
  if (quality === 'off') {
    return { durationMs: 0, settleDelayMs: 0 }
  }
  const isHu = kind === 'dianpao' || kind === 'zimo'
  if (quality === 'simple') {
    return isHu ? { durationMs: 950, settleDelayMs: 750 } : { durationMs: 850, settleDelayMs: 0 }
  }
  const tier = resolveVfxTier(level, quality)
  if (!isHu) {
    const callDurations: Record<VfxTier, number> = {
      0: 920,
      1: 1050,
      2: 1180,
      3: 1280,
      4: 1380,
    }
    return { durationMs: callDurations[tier], settleDelayMs: 0 }
  }
  const huTimings: Record<VfxTier, { durationMs: number; settleDelayMs: number }> = {
    0: { durationMs: 1150, settleDelayMs: 850 },
    1: { durationMs: 1350, settleDelayMs: 1050 },
    2: { durationMs: 1500, settleDelayMs: 1200 },
    3: { durationMs: 1650, settleDelayMs: 1350 },
    4: { durationMs: 1850, settleDelayMs: 1550 },
  }
  return huTimings[tier]
}

export function seatToDirection(seatIndex: number, selfSeat: number): SeatDirection {
  const distance = (((seatIndex - selfSeat) % 4) + 4) % 4
  if (distance === 0) return 'self'
  if (distance === 1) return 'right'
  if (distance === 2) return 'top'
  return 'left'
}

const SEAT_ANCHOR_COORDS: Record<SeatDirection, { x: number; y: number }> = {
  self: { x: 50, y: 73 },
  right: { x: 83, y: 46 },
  top: { x: 50, y: 18 },
  left: { x: 17, y: 46 },
}

const CENTER_ANCHOR = { x: 50, y: 46 }

function buildCurvedBeamPath(from: { x: number; y: number }, to: { x: number; y: number }): string {
  const mx = (from.x + to.x) / 2
  const my = (from.y + to.y) / 2
  const dx = to.x - from.x
  const dy = to.y - from.y
  const bend = 9
  const len = Math.max(1, Math.hypot(dx, dy))
  const cx = mx - (dy / len) * bend
  const cy = my + (dx / len) * bend
  return `M ${from.x} ${from.y} Q ${cx.toFixed(1)} ${cy.toFixed(1)} ${to.x} ${to.y}`
}

function mainStampLabel(effect: TableEffect): string {
  if (effect.kind === 'peng') return '碰'
  if (effect.kind === 'gang') return effect.subLabel || '杠'
  if (effect.kind === 'zimo') return effect.subLabel === '杠上开花' ? '杠花' : '自摸'
  if (effect.subLabel === '抢杠胡') return '抢杠'
  if (effect.subLabel === '一炮多响') return '多响'
  return '胡'
}

function secondaryTagLabel(effect: TableEffect): string {
  const parts: string[] = []
  if (effect.kind === 'dianpao' || effect.kind === 'zimo') {
    if (effect.subLabel && effect.subLabel !== mainStampLabel(effect)) {
      parts.push(effect.subLabel)
    }
    if (effect.patternLabel) {
      parts.push(effect.patternLabel)
    }
    if (effect.multiplier && effect.multiplier > 1) {
      parts.push(`${effect.multiplier}倍`)
    }
  }
  return parts.join(' · ')
}

type ParticleSpec = {
  id: number
  angleDeg: number
  distPx: number
  sizePx: number
  delayMs: number
  durationMs: number
  shape: 'dot' | 'star' | 'foil'
  fallX?: number
}

function generateParticles(tier: VfxTier, kind: TableEffectKind): ParticleSpec[] {
  const isHu = kind === 'dianpao' || kind === 'zimo'
  const countMap: Record<VfxTier, number> = isHu
    ? { 0: 4, 1: 10, 2: 16, 3: 24, 4: 36 }
    : { 0: 4, 1: 8, 2: 12, 3: 18, 4: 24 }
  const count = countMap[tier]
  const items: ParticleSpec[] = []
  for (let i = 0; i < count; i += 1) {
    const ratio = i / count
    const angleDeg = Math.round(ratio * 360 + ((i * 37) % 19) - 9)
    const baseDist = isHu ? 78 + tier * 24 : 52 + tier * 16
    const distPx = baseDist + ((i * 29) % 44)
    const sizePx = tier >= 3 ? 6 + (i % 5) * 1.6 : 4 + (i % 4) * 1.4
    const delayMs = (i % 6) * 32
    const durationMs = 620 + (i % 5) * 90 + tier * 40
    const shape: ParticleSpec['shape'] =
      tier >= 4 && i % 2 === 0 ? 'foil' : tier >= 1 && i % 3 === 0 ? 'star' : 'dot'
    items.push({ id: i, angleDeg, distPx, sizePx, delayMs, durationMs, shape })
  }
  return items
}

type RainPiece = {
  id: number
  leftPct: number
  delayMs: number
  durationMs: number
  rotDeg: number
  sizePx: number
}

function generateRain(tier: VfxTier, isHu: boolean): RainPiece[] {
  if (!isHu || tier < 4) {
    return []
  }
  return Array.from({ length: 22 }, (_, i) => ({
    id: i,
    leftPct: ((i * 19 + 7) % 92) + 4,
    delayMs: (i % 7) * 80,
    durationMs: 1100 + (i % 5) * 180,
    rotDeg: ((i * 53) % 360) - 180,
    sizePx: 7 + (i % 4) * 2,
  }))
}

type Props = {
  effect: TableEffect | null
  selfSeat: number
  quality?: VfxQuality
  skippable?: boolean
  onSkip?: () => void
}

export function CallEffectOverlay({ effect, selfSeat, quality = 'fancy', skippable = false, onSkip }: Props) {
  const tier = useMemo(() => (effect ? resolveVfxTier(effect.actorLevel, quality) : 0), [effect, quality])
  const isHu = effect?.kind === 'dianpao' || effect?.kind === 'zimo'
  const particles = useMemo(() => (effect ? generateParticles(tier, effect.kind) : []), [effect, tier])
  const rain = useMemo(() => (effect ? generateRain(tier, Boolean(isHu)) : []), [effect, isHu, tier])

  if (!effect || quality === 'off') {
    return null
  }

  const actorDir = seatToDirection(effect.actorSeat, selfSeat)
  const sourceDir = effect.sourceSeat !== undefined ? seatToDirection(effect.sourceSeat, selfSeat) : null
  const isSelfActor = actorDir === 'self'
  const isSelfSource = sourceDir === 'self'
  const lvClass = levelClassName(effect.actorLevel)
  const isLv9 = effect.actorLevel === 9 && quality === 'fancy'
  const isLv10 = effect.actorLevel >= 10 && quality === 'fancy'

  // Anchor coordinates: 碰/杠 anchor at the actor's seat; 点炮/自摸 anchor at center
  const anchor = isHu ? CENTER_ANCHOR : SEAT_ANCHOR_COORDS[actorDir]
  const stampText = mainStampLabel(effect)
  const metaTag = secondaryTagLabel(effect)
  const actorAvatarSrc = avatarImageSrc(effect.actorAvatar)

  // Beams for 点炮 (source -> each winner + center) or 明杠/碰 (T1+ source -> actor)
  const beams: Array<{ id: string; path: string; strong: boolean }> = []
  if (sourceDir && sourceDir !== actorDir) {
    const fromPt = SEAT_ANCHOR_COORDS[sourceDir]
    if (effect.kind === 'dianpao' && tier >= 1) {
      const winnerSeats = effect.actorSeats && effect.actorSeats.length > 0 ? effect.actorSeats : [effect.actorSeat]
      winnerSeats.forEach((seatIdx, idx) => {
        const wDir = seatToDirection(seatIdx, selfSeat)
        const targetPt = wDir === sourceDir ? CENTER_ANCHOR : SEAT_ANCHOR_COORDS[wDir]
        beams.push({ id: `beam-w-${idx}`, path: buildCurvedBeamPath(fromPt, targetPt), strong: true })
      })
      beams.push({ id: 'beam-center', path: buildCurvedBeamPath(fromPt, CENTER_ANCHOR), strong: true })
    } else if ((effect.kind === 'gang' || effect.kind === 'peng') && tier >= 1) {
      beams.push({ id: 'beam-call', path: buildCurvedBeamPath(fromPt, SEAT_ANCHOR_COORDS[actorDir]), strong: false })
    }
  } else if (effect.kind === 'zimo' && tier >= 2 && actorDir !== 'self') {
    beams.push({ id: 'beam-zimo', path: buildCurvedBeamPath(SEAT_ANCHOR_COORDS[actorDir], CENTER_ANCHOR), strong: true })
  }

  const rootClasses = [
    'df-vfx-layer',
    `is-kind-${effect.kind}`,
    `is-tier-${tier}`,
    `is-actor-${actorDir}`,
    lvClass || 'df-lv-0',
    isLv9 ? 'is-lv9-aurora' : '',
    isLv10 ? 'is-lv10-imperial' : '',
    tier >= 2 && (effect.kind === 'gang' || isHu) ? 'has-shake' : '',
    skippable ? 'is-skippable' : '',
  ]
    .filter(Boolean)
    .join(' ')

  return (
    <div
      key={effect.id}
      className={rootClasses}
      role="status"
      aria-live="polite"
      aria-label={`${effect.actorName} ${stampText}`}
      onClick={skippable ? onSkip : undefined}
    >
      {/* T3-T4 Vignette spotlight + edge aura */}
      {tier >= 3 && isHu ? <div className="df-vfx-vignette" aria-hidden="true" /> : null}
      {tier >= 4 ? <div className="df-vfx-edge-glow" aria-hidden="true" /> : null}

      {/* T4 Golden / Aurora foil rain */}
      {rain.length > 0 ? (
        <div className="df-vfx-rain" aria-hidden="true">
          {rain.map((piece) => (
            <i
              key={piece.id}
              className="df-vfx-rain-piece"
              style={
                {
                  left: `${piece.leftPct}%`,
                  width: `${piece.sizePx}px`,
                  height: `${piece.sizePx * 1.45}px`,
                  animationDelay: `${piece.delayMs}ms`,
                  animationDuration: `${piece.durationMs}ms`,
                  '--rain-rot': `${piece.rotDeg}deg`,
                } as CSSProperties
              }
            />
          ))}
        </div>
      ) : null}

      {/* Directional SVG energy beams (放炮者 -> 赢家 / 出牌者 -> 碰杠者) */}
      {beams.length > 0 ? (
        <svg className="df-vfx-beams" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
          <defs>
            <linearGradient id="dfVfxBeamGrad" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stopColor="var(--vfx-beam-start, #ff7a59)" />
              <stop offset="50%" stopColor="var(--vfx-primary, #f7d074)" />
              <stop offset="100%" stopColor="var(--vfx-accent, #fff4c4)" />
            </linearGradient>
          </defs>
          {beams.map((beam) => (
            <g key={beam.id}>
              <path
                d={beam.path}
                className={beam.strong ? 'df-vfx-beam-glow is-strong' : 'df-vfx-beam-glow'}
                stroke="url(#dfVfxBeamGrad)"
              />
              <path
                d={beam.path}
                className={beam.strong ? 'df-vfx-beam-core is-strong' : 'df-vfx-beam-core'}
                stroke="url(#dfVfxBeamGrad)"
              />
            </g>
          ))}
        </svg>
      ) : null}

      {/* Source seat warning marker on 点炮 (放炮警示裂环) */}
      {effect.kind === 'dianpao' && sourceDir ? (
        <div
          className={`df-vfx-source-mark${isSelfSource ? ' is-self-source' : ''}`}
          style={{ left: `${SEAT_ANCHOR_COORDS[sourceDir].x}%`, top: `${SEAT_ANCHOR_COORDS[sourceDir].y}%` }}
          aria-hidden="true"
        >
          <span className="df-vfx-source-ring" />
          <em>{isSelfSource ? '点炮' : `${effect.sourceName || '放炮'} 点炮`}</em>
        </div>
      ) : null}

      {/* Hu/Zimo Honor Banner (Title banner ONLY on 点炮/自摸, keeping 碰/杠 crisp!) */}
      {isHu && (tier >= 2 || effect.actorTitle || metaTag) ? (
        <div className="df-vfx-banner" aria-hidden="true">
          <span className={`df-vfx-banner-avatar ${lvClass}`}>
            {actorAvatarSrc ? (
              <img src={actorAvatarSrc} alt="" draggable={false} />
            ) : (
              <b>{(effect.actorName || '雀').slice(0, 1)}</b>
            )}
          </span>
          <div className="df-vfx-banner-copy">
            <div className="df-vfx-banner-top">
              <strong>{effect.actorName}</strong>
              {effect.actorLevel > 0 ? (
                <LevelBadge level={effect.actorLevel} title={effect.actorTitle} showTitle size="sm" />
              ) : null}
            </div>
            {metaTag ? <small className="df-vfx-banner-meta">{metaTag}</small> : null}
          </div>
          {isLv10 ? <Crown size={18} className="df-vfx-banner-crown" /> : <Sparkles size={15} className="df-vfx-banner-spark" />}
        </div>
      ) : null}

      {/* Main Burst Anchor (Seat-anchored for 碰/杠, Center-anchored for 点炮/自摸) */}
      <div className="df-vfx-anchor" style={{ left: `${anchor.x}%`, top: `${anchor.y}%` }}>
        {/* Expanding shockwave rings */}
        <span className="df-vfx-ring df-vfx-ring-1" aria-hidden="true" />
        {tier >= 1 ? <span className="df-vfx-ring df-vfx-ring-2" aria-hidden="true" /> : null}
        {tier >= 3 ? <span className="df-vfx-ring df-vfx-ring-3" aria-hidden="true" /> : null}

        {/* Rotating sacred SVG glyph / astral array for T2+ */}
        {tier >= 2 ? (
          <svg className="df-vfx-array" viewBox="0 0 120 120" aria-hidden="true">
            <circle cx="60" cy="60" r="46" className="df-vfx-array-outer" />
            <polygon points="60,12 102,84 18,84" className="df-vfx-array-poly" />
            <polygon points="60,108 18,36 102,36" className="df-vfx-array-poly" />
            {tier >= 4 ? <circle cx="60" cy="60" r="54" className="df-vfx-array-crown-ring" /> : null}
          </svg>
        ) : null}

        {/* Wing sweep rays for T3-T4 */}
        {tier >= 3 ? (
          <span className="df-vfx-wings" aria-hidden="true">
            <i className="is-left" />
            <i className="is-right" />
          </span>
        ) : null}

        {/* Burst Particles */}
        <div className="df-vfx-particles" aria-hidden="true">
          {particles.map((p) => (
            <i
              key={p.id}
              className={`df-vfx-particle is-${p.shape}`}
              style={
                {
                  width: `${p.sizePx}px`,
                  height: p.shape === 'foil' ? `${p.sizePx * 1.45}px` : `${p.sizePx}px`,
                  animationDelay: `${p.delayMs}ms`,
                  animationDuration: `${p.durationMs}ms`,
                  '--vfx-angle': `${p.angleDeg}deg`,
                  '--vfx-dist': `${p.distPx}px`,
                } as CSSProperties
              }
            />
          ))}
        </div>

        {/* Winning Tile 3D Showcase on Zimo/Dianpao (T2+) */}
        {isHu && effect.tile && tier >= 2 ? (
          <div className="df-vfx-tile-showcase" aria-hidden="true">
            <Face tile={effect.tile} variant="stand" />
          </div>
        ) : null}

        {/* Main Crest / Stamp */}
        <div className="df-vfx-crest">
          {isLv10 ? <Crown size={18} className="df-vfx-crest-crown" aria-hidden="true" /> : null}
          <span>{stampText}</span>
        </div>

        {/* Compact Actor Tag for 碰 / 杠 (Snappy: avatar + name + LV badge, NO verbose title!) */}
        {!isHu ? (
          <div className="df-vfx-call-actor" aria-hidden="true">
            {actorAvatarSrc ? <img src={actorAvatarSrc} alt="" draggable={false} /> : null}
            <span>{isSelfActor ? '本家' : effect.actorName}</span>
            {effect.actorLevel > 0 ? <LevelBadge level={effect.actorLevel} showTitle={false} size="xs" /> : null}
            {effect.tile ? (
              <span className="df-vfx-call-tile">
                <Face tile={effect.tile} variant="mini" />
              </span>
            ) : null}
          </div>
        ) : null}
      </div>

      {/* Tap-to-skip hint while holding RoundResultModal */}
      {skippable ? (
        <span className="df-vfx-skip-hint" aria-hidden="true">
          轻触任意处跳过
        </span>
      ) : null}
    </div>
  )
}

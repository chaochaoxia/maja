import { Crown, Flame, Gem, Shield, Sparkles, Star } from 'lucide-react'
import { getLevelTier, levelClassName } from './levels'

type Props = {
  level?: number
  title?: string
  showTitle?: boolean
  size?: 'xs' | 'sm' | 'md'
}

function LevelGlyph({ level, size }: { level: number; size: number }) {
  if (level >= 10) {
    return <Crown size={size} className="df-lv-glyph" aria-hidden="true" />
  }
  if (level >= 8) {
    return <Sparkles size={size} className="df-lv-glyph" aria-hidden="true" />
  }
  if (level >= 7) {
    return <Flame size={size} className="df-lv-glyph" aria-hidden="true" />
  }
  if (level >= 5) {
    return <Gem size={size} className="df-lv-glyph" aria-hidden="true" />
  }
  if (level >= 3) {
    return <Star size={size} className="df-lv-glyph" aria-hidden="true" />
  }
  return <Shield size={size} className="df-lv-glyph" aria-hidden="true" />
}

export function LevelBadge({ level, title, showTitle = false, size = 'sm' }: Props) {
  const tier = getLevelTier(level)
  if (!tier) {
    return null
  }
  const resolvedTitle = title || tier.title
  const iconSize = size === 'xs' ? 9 : size === 'md' ? 13 : 11

  return (
    <span
      className={`df-lv-badge ${levelClassName(tier.level)} is-${size}`}
      title={`LV.${tier.level} ${resolvedTitle}`}
    >
      <LevelGlyph level={tier.level} size={iconSize} />
      <b>LV.{tier.level}</b>
      {showTitle ? <i>{resolvedTitle}</i> : null}
    </span>
  )
}

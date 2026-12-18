import { useState } from 'react'
import { BookOpen, Check, Palette, X } from 'lucide-react'
import { TABLE_THEMES, TILE_BACKS, useTheme } from '../../app/theme-context'

type Props = {
  open: boolean
  onClose: () => void
}

export function SettingsModal({ open, onClose }: Props) {
  const { tableTheme, tileBack, setTableTheme, setTileBack } = useTheme()
  const [tab, setTab] = useState<'theme' | 'rules'>('theme')

  if (!open) {
    return null
  }

  return (
    <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="牌桌设置" onClick={onClose}>
      <div className="df-modal-panel df-settings-panel" onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-settings-tabs">
            <button type="button" className={tab === 'theme' ? 'is-active' : undefined} onClick={() => setTab('theme')}>
              <Palette size={15} />
              <span>牌桌风格</span>
            </button>
            <button type="button" className={tab === 'rules' ? 'is-active' : undefined} onClick={() => setTab('rules')}>
              <BookOpen size={15} />
              <span>玩法速查</span>
            </button>
          </div>
          <button type="button" className="df-icon-close" aria-label="关闭设置" onClick={onClose}>
            <X size={18} />
          </button>
        </header>

        {tab === 'theme' ? (
          <div className="df-settings-body">
            <div className="df-settings-group">
              <h3>桌布主题</h3>
              <div className="df-theme-grid">
                {TABLE_THEMES.map((item) => {
                  const active = tableTheme === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      className={active ? 'df-theme-card is-active' : 'df-theme-card'}
                      onClick={() => setTableTheme(item.id)}
                    >
                      <span className="df-theme-swatch" style={{ background: item.swatch, borderColor: item.accent }}>
                        {active ? <Check size={14} /> : null}
                      </span>
                      <strong>{item.name}</strong>
                      <small>{item.subtitle}</small>
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="df-settings-group">
              <h3>麻将牌背</h3>
              <div className="df-back-grid">
                {TILE_BACKS.map((item) => {
                  const active = tileBack === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      className={active ? 'df-back-chip is-active' : 'df-back-chip'}
                      onClick={() => setTileBack(item.id)}
                    >
                      <span className="df-back-dot" style={{ background: item.swatch }} />
                      <span>{item.name}</span>
                    </button>
                  )
                })}
              </div>
            </div>
          </div>
        ) : (
          <div className="df-settings-body df-rules-body">
            <div className="df-rule-row">
              <strong>基础规则</strong>
              <p>136 张标准牌，只碰杠不吃；听牌后三家点炮均可胡，支持一炮多响与抢补杠胡。</p>
            </div>
            <div className="df-rule-row">
              <strong>翻码底分</strong>
              <p>单份基础分 = 1 + 码分：1 牌 +10 分；2–5 及字牌 +5 分；6–9 按点数 +6~9 分。</p>
            </div>
            <div className="df-rule-row">
              <strong>番型倍数（取最高不叠加）</strong>
              <div className="df-rule-tags">
                <span>十三幺 13×</span>
                <span>天胡/地胡 10×</span>
                <span>七小对 2×</span>
                <span>碰碰胡 2×</span>
                <span>混一色 2×</span>
                <span>三元/四喜 2×</span>
                <span>杠上开花/杠后点炮 2×</span>
              </div>
            </div>
            <div className="df-rule-row">
              <strong>杠分与跟张</strong>
              <p>暗杠每家 2 分 · 补杠每家 1 分 · 明杠放杠者 3 分；首轮全员跟张庄家赔每家 1 分。</p>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

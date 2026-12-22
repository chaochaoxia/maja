import { useEffect, useState } from 'react'
import { BookOpen, Check, Music, Palette, RefreshCw, Volume2, VolumeX, X } from 'lucide-react'
import {
  BGM_TRACK_OPTIONS,
  TABLE_THEMES,
  TILE_BACKS,
  VFX_QUALITY_OPTIONS,
  VOICE_PACK_OPTIONS,
  useTheme,
} from '../../app/theme-context'
import { playVoicePreview, setBgmConfig, setBgmPreviewActive, setSoundConfig } from '../../lib/sound'
import { isTauriDesktop, triggerDesktopUpdateCheck } from './DesktopUpdater'

type Props = {
  open: boolean
  onClose: () => void
}

export function SettingsModal({ open, onClose }: Props) {
  const {
    tableTheme,
    tileBack,
    vfxQuality,
    soundEnabled,
    voicePack,
    soundVolume,
    bgmEnabled,
    bgmTrack,
    bgmVolume,
    setTableTheme,
    setTileBack,
    setVfxQuality,
    setSoundEnabled,
    setVoicePack,
    setSoundVolume,
    setBgmEnabled,
    setBgmTrack,
    setBgmVolume,
  } = useTheme()
  const [tab, setTab] = useState<'theme' | 'rules'>('theme')
  const desktopApp = isTauriDesktop()

  useEffect(() => {
    if (!open) {
      setBgmPreviewActive(false)
    }
    return () => {
      setBgmPreviewActive(false)
    }
  }, [open])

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
              <div className="df-audio-head">
                <h3>音效与语音播报</h3>
                <div className="df-audio-head-actions">
                  <button
                    type="button"
                    className={soundEnabled ? 'df-audio-toggle is-on' : 'df-audio-toggle'}
                    aria-pressed={soundEnabled}
                    onClick={() => {
                      const next = !soundEnabled
                      setSoundEnabled(next)
                      setSoundConfig({ enabled: next, voicePack, volume: soundVolume })
                    }}
                  >
                    {soundEnabled ? <Volume2 size={13} aria-hidden="true" /> : <VolumeX size={13} aria-hidden="true" />}
                    <span>{soundEnabled ? '音效已开' : '音效已关'}</span>
                  </button>
                  <button
                    type="button"
                    className="df-audio-preview-btn"
                    disabled={!soundEnabled}
                    onClick={() => {
                      setSoundConfig({ enabled: soundEnabled, voicePack, volume: soundVolume })
                      playVoicePreview(voicePack)
                    }}
                  >
                    试听
                  </button>
                </div>
              </div>

              <label className="df-audio-volume-row">
                <span>音量</span>
                <input
                  type="range"
                  aria-label="音效音量"
                  min={0}
                  max={100}
                  step={5}
                  disabled={!soundEnabled}
                  value={Math.round(soundVolume * 100)}
                  onChange={(event) => {
                    const next = Number(event.target.value) / 100
                    setSoundVolume(next)
                    setSoundConfig({ enabled: soundEnabled, voicePack, volume: next })
                  }}
                />
                <em>{soundEnabled ? `${Math.round(soundVolume * 100)}%` : '已关'}</em>
              </label>

              <div className="df-voice-pack-grid" role="group" aria-label="麻将语音包">
                {VOICE_PACK_OPTIONS.map((item) => {
                  const active = voicePack === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      className={active ? 'df-vfx-quality-chip is-active' : 'df-vfx-quality-chip'}
                      aria-pressed={active}
                      disabled={!soundEnabled}
                      onClick={() => {
                        setVoicePack(item.id)
                        setSoundConfig({ enabled: soundEnabled, voicePack: item.id, volume: soundVolume })
                        if (soundEnabled) {
                          playVoicePreview(item.id)
                        }
                      }}
                    >
                      <strong>{item.name}</strong>
                      <small>{item.desc}</small>
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="df-settings-group">
              <div className="df-audio-head">
                <h3>背景音乐</h3>
                <div className="df-audio-head-actions">
                  <button
                    type="button"
                    className={bgmEnabled && bgmTrack !== 'off' ? 'df-audio-toggle is-on' : 'df-audio-toggle'}
                    aria-pressed={bgmEnabled && bgmTrack !== 'off'}
                    onClick={() => {
                      const nextEnabled = !(bgmEnabled && bgmTrack !== 'off')
                      const nextTrack = nextEnabled && bgmTrack === 'off' ? 'feast' : bgmTrack
                      setBgmEnabled(nextEnabled)
                      if (nextTrack !== bgmTrack) {
                        setBgmTrack(nextTrack)
                      }
                      setBgmConfig({ enabled: nextEnabled, track: nextTrack, volume: bgmVolume })
                      setBgmPreviewActive(nextEnabled)
                    }}
                  >
                    <Music size={13} aria-hidden="true" />
                    <span>{bgmEnabled && bgmTrack !== 'off' ? '音乐已开' : '音乐已关'}</span>
                  </button>
                </div>
              </div>

              <label className="df-audio-volume-row">
                <span>音量</span>
                <input
                  type="range"
                  aria-label="背景音乐音量"
                  min={0}
                  max={100}
                  step={5}
                  disabled={!bgmEnabled || bgmTrack === 'off'}
                  value={Math.round(bgmVolume * 100)}
                  onChange={(event) => {
                    const next = Number(event.target.value) / 100
                    setBgmVolume(next)
                    setBgmConfig({ enabled: bgmEnabled, track: bgmTrack, volume: next })
                    if (bgmEnabled && bgmTrack !== 'off') {
                      setBgmPreviewActive(true)
                    }
                  }}
                />
                <em>{bgmEnabled && bgmTrack !== 'off' ? `${Math.round(bgmVolume * 100)}%` : '已关'}</em>
              </label>

              <div className="df-voice-pack-grid" role="group" aria-label="背景音乐曲目">
                {BGM_TRACK_OPTIONS.map((item) => {
                  const active = (bgmEnabled ? bgmTrack : 'off') === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      className={active ? 'df-vfx-quality-chip is-active' : 'df-vfx-quality-chip'}
                      aria-pressed={active}
                      onClick={() => {
                        const nextEnabled = item.id !== 'off'
                        setBgmEnabled(nextEnabled)
                        setBgmTrack(item.id)
                        setBgmConfig({ enabled: nextEnabled, track: item.id, volume: bgmVolume })
                        setBgmPreviewActive(nextEnabled)
                      }}
                    >
                      <strong>{item.name}</strong>
                      <small>{item.desc}</small>
                    </button>
                  )
                })}
              </div>
            </div>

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

            <div className="df-settings-group">
              <h3>牌桌特效</h3>
              <div className="df-vfx-quality-grid" role="group" aria-label="牌桌特效强度">
                {VFX_QUALITY_OPTIONS.map((item) => {
                  const active = vfxQuality === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      className={active ? 'df-vfx-quality-chip is-active' : 'df-vfx-quality-chip'}
                      aria-pressed={active}
                      onClick={() => setVfxQuality(item.id)}
                    >
                      <strong>{item.name}</strong>
                      <small>{item.desc}</small>
                    </button>
                  )
                })}
              </div>
            </div>

            {desktopApp ? (
              <div className="df-settings-group df-settings-update-row">
                <div>
                  <h3>客户端版本</h3>
                  <small>检测并自动安装最新桌面客户端</small>
                </div>
                <button
                  type="button"
                  className="df-btn df-btn-secondary df-update-check-btn"
                  onClick={() => {
                    onClose()
                    triggerDesktopUpdateCheck()
                  }}
                >
                  <RefreshCw size={14} aria-hidden="true" />
                  <span>检查更新</span>
                </button>
              </div>
            ) : null}
          </div>
        ) : (
          <div className="df-settings-body df-rules-body">
            <div className="df-rule-row">
              <strong>经典东风（136 张）</strong>
              <p>标准 136 张牌，只碰杠不吃；听牌后三家点炮均可胡，支持一炮多响与抢补杠胡。翻码底分 = 1 + 码分（1牌 +10、2–5及字牌 +5、6–9按点数）。</p>
            </div>
            <div className="df-rule-row">
              <strong>经典东风 · 番型倍数（取最高不叠加）</strong>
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
              <strong>红中百变（112 张 · 仅自摸）</strong>
              <p>去除东南西北发白，保留万/条/筒 + 4 张红中。红中为万能百变牌，不可被碰/杠，打出红中时需二次确认；轮到出牌时手握 4 张红中可直接胡牌；关闭首轮跟张。</p>
            </div>
            <div className="df-rule-row">
              <strong>红中百变 · 扎鸟 8 码与倍数</strong>
              <p>自摸胡牌固定抓 8 张码牌（牌墙不足 8 张重开新牌随机抓 8 张），命中 1 / 5 / 9 或红中即中码。每家基础 1 分 + 每中 1 码 +1 分；所有大牌均为 1 倍，有红中自摸 1×，无红中自摸翻倍 2×。</p>
            </div>
            <div className="df-rule-row">
              <strong>通用杠分</strong>
              <p>暗杠每家 2 分 · 补杠每家 1 分 · 明杠放杠者 3 分（经典模式另含首轮全员跟张庄家赔每家 1 分）。</p>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

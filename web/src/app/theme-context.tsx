import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { bindAudioUnlock, setSoundConfig, VOICE_PACK_OPTIONS, type VoicePack } from '../lib/sound'

export type TableTheme = 'emerald' | 'crimson' | 'celadon'
export type TileBackTheme = 'jade' | 'amber' | 'sapphire'
export type VfxQuality = 'fancy' | 'simple' | 'off'
export { VOICE_PACK_OPTIONS, type VoicePack }

export const VFX_QUALITY_OPTIONS: Array<{
  id: VfxQuality
  name: string
  desc: string
}> = [
  { id: 'fancy', name: '炫酷', desc: '完整分等级特效与光束粒子' },
  { id: 'simple', name: '简约', desc: '轻量玉印提示，无震动遮罩' },
  { id: 'off', name: '关闭', desc: '不播放碰杠胡牌特效' },
]

export const TABLE_THEMES: Array<{
  id: TableTheme
  name: string
  subtitle: string
  swatch: string
  accent: string
  defaultBack: TileBackTheme
}> = [
  { id: 'emerald', name: '翡翠玉堂', subtitle: '墨玉绒布 · 胡桃木框', swatch: '#0e5240', accent: '#e5c470', defaultBack: 'jade' },
  { id: 'crimson', name: '朱漆东风', subtitle: '绛红漆面 · 鎏金雕框', swatch: '#7a2019', accent: '#f0ca72', defaultBack: 'amber' },
  { id: 'celadon', name: '青瓷雅室', subtitle: '黛青绒布 · 浅檀木框', swatch: '#183f4d', accent: '#dfcda5', defaultBack: 'sapphire' },
]

export const TILE_BACKS: Array<{
  id: TileBackTheme
  name: string
  swatch: string
}> = [
  { id: 'jade', name: '翡翠玉背', swatch: '#1e8c58' },
  { id: 'amber', name: '琥珀金背', swatch: '#c57b24' },
  { id: 'sapphire', name: '琉璃蓝背', swatch: '#2965a8' },
]

const THEME_KEY = 'maja.tableTheme'
const BACK_KEY = 'maja.tileBack'
const VFX_QUALITY_KEY = 'maja.vfxQuality'
const SOUND_ENABLED_KEY = 'maja.soundEnabled'
const VOICE_PACK_KEY = 'maja.voicePack'
const SOUND_VOLUME_KEY = 'maja.soundVolume'

type ThemeContextValue = {
  tableTheme: TableTheme
  tileBack: TileBackTheme
  vfxQuality: VfxQuality
  soundEnabled: boolean
  voicePack: VoicePack
  soundVolume: number
  setTableTheme: (theme: TableTheme) => void
  setTileBack: (back: TileBackTheme) => void
  setVfxQuality: (quality: VfxQuality) => void
  setSoundEnabled: (enabled: boolean) => void
  setVoicePack: (pack: VoicePack) => void
  setSoundVolume: (volume: number) => void
}

const ThemeContext = createContext<ThemeContextValue>({
  tableTheme: 'emerald',
  tileBack: 'jade',
  vfxQuality: 'fancy',
  soundEnabled: true,
  voicePack: 'mandarin',
  soundVolume: 0.85,
  setTableTheme: () => {},
  setTileBack: () => {},
  setVfxQuality: () => {},
  setSoundEnabled: () => {},
  setVoicePack: () => {},
  setSoundVolume: () => {},
})

function readStoredTheme(): TableTheme {
  try {
    const raw = window.localStorage.getItem(THEME_KEY)
    if (raw === 'emerald' || raw === 'crimson' || raw === 'celadon') {
      return raw
    }
  } catch {
    // ignore storage errors
  }
  return 'emerald'
}

function readStoredBack(): TileBackTheme {
  try {
    const raw = window.localStorage.getItem(BACK_KEY)
    if (raw === 'jade' || raw === 'amber' || raw === 'sapphire') {
      return raw
    }
  } catch {
    // ignore storage errors
  }
  return 'jade'
}

function readStoredVfxQuality(): VfxQuality {
  try {
    const raw = window.localStorage.getItem(VFX_QUALITY_KEY)
    if (raw === 'fancy' || raw === 'simple' || raw === 'off') {
      return raw
    }
  } catch {
    // ignore storage errors
  }
  return 'fancy'
}

function readStoredSoundEnabled(): boolean {
  try {
    const raw = window.localStorage.getItem(SOUND_ENABLED_KEY)
    if (raw === 'false') {
      return false
    }
    if (raw === 'true') {
      return true
    }
  } catch {
    // ignore storage errors
  }
  return true
}

function readStoredVoicePack(): VoicePack {
  try {
    const raw = window.localStorage.getItem(VOICE_PACK_KEY)
    if (raw === 'mandarin' || raw === 'cantonese' || raw === 'teochew' || raw === 'off') {
      return raw
    }
  } catch {
    // ignore storage errors
  }
  return 'mandarin'
}

function readStoredSoundVolume(): number {
  try {
    const raw = window.localStorage.getItem(SOUND_VOLUME_KEY)
    if (raw !== null) {
      const parsed = Number(raw)
      if (Number.isFinite(parsed) && parsed >= 0 && parsed <= 1) {
        return parsed
      }
    }
  } catch {
    // ignore storage errors
  }
  return 0.85
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [tableTheme, setTableThemeState] = useState<TableTheme>(() => readStoredTheme())
  const [tileBack, setTileBackState] = useState<TileBackTheme>(() => readStoredBack())
  const [vfxQuality, setVfxQualityState] = useState<VfxQuality>(() => readStoredVfxQuality())
  const [soundEnabled, setSoundEnabledState] = useState<boolean>(() => readStoredSoundEnabled())
  const [voicePack, setVoicePackState] = useState<VoicePack>(() => readStoredVoicePack())
  const [soundVolume, setSoundVolumeState] = useState<number>(() => readStoredSoundVolume())

  useEffect(() => {
    bindAudioUnlock()
  }, [])

  useEffect(() => {
    document.documentElement.dataset.tableTheme = tableTheme
    try {
      window.localStorage.setItem(THEME_KEY, tableTheme)
    } catch {
      // ignore storage errors
    }
  }, [tableTheme])

  useEffect(() => {
    document.documentElement.dataset.tileBack = tileBack
    try {
      window.localStorage.setItem(BACK_KEY, tileBack)
    } catch {
      // ignore storage errors
    }
  }, [tileBack])

  useEffect(() => {
    try {
      window.localStorage.setItem(VFX_QUALITY_KEY, vfxQuality)
    } catch {
      // ignore storage errors
    }
  }, [vfxQuality])

  useEffect(() => {
    setSoundConfig({
      enabled: soundEnabled,
      voicePack,
      volume: soundVolume,
    })
    try {
      window.localStorage.setItem(SOUND_ENABLED_KEY, String(soundEnabled))
      window.localStorage.setItem(VOICE_PACK_KEY, voicePack)
      window.localStorage.setItem(SOUND_VOLUME_KEY, String(soundVolume))
    } catch {
      // ignore storage errors
    }
  }, [soundEnabled, voicePack, soundVolume])

  const setTableTheme = (next: TableTheme) => {
    setTableThemeState(next)
    const preset = TABLE_THEMES.find((item) => item.id === next)
    if (preset) {
      setTileBackState(preset.defaultBack)
    }
  }

  const setTileBack = (next: TileBackTheme) => {
    setTileBackState(next)
  }

  const setVfxQuality = (next: VfxQuality) => {
    setVfxQualityState(next)
  }

  const setSoundEnabled = (next: boolean) => {
    setSoundEnabledState(next)
  }

  const setVoicePack = (next: VoicePack) => {
    setVoicePackState(next)
  }

  const setSoundVolume = (next: number) => {
    setSoundVolumeState(Math.max(0, Math.min(1, next)))
  }

  return (
    <ThemeContext.Provider
      value={{
        tableTheme,
        tileBack,
        vfxQuality,
        soundEnabled,
        voicePack,
        soundVolume,
        setTableTheme,
        setTileBack,
        setVfxQuality,
        setSoundEnabled,
        setVoicePack,
        setSoundVolume,
      }}
    >
      {children}
    </ThemeContext.Provider>
  )
}

export function useTheme() {
  return useContext(ThemeContext)
}

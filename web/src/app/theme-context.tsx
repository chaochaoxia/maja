import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'

export type TableTheme = 'emerald' | 'crimson' | 'celadon'
export type TileBackTheme = 'jade' | 'amber' | 'sapphire'
export type VfxQuality = 'fancy' | 'simple' | 'off'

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

type ThemeContextValue = {
  tableTheme: TableTheme
  tileBack: TileBackTheme
  vfxQuality: VfxQuality
  setTableTheme: (theme: TableTheme) => void
  setTileBack: (back: TileBackTheme) => void
  setVfxQuality: (quality: VfxQuality) => void
}

const ThemeContext = createContext<ThemeContextValue>({
  tableTheme: 'emerald',
  tileBack: 'jade',
  vfxQuality: 'fancy',
  setTableTheme: () => {},
  setTileBack: () => {},
  setVfxQuality: () => {},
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

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [tableTheme, setTableThemeState] = useState<TableTheme>(() => readStoredTheme())
  const [tileBack, setTileBackState] = useState<TileBackTheme>(() => readStoredBack())
  const [vfxQuality, setVfxQualityState] = useState<VfxQuality>(() => readStoredVfxQuality())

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

  return (
    <ThemeContext.Provider value={{ tableTheme, tileBack, vfxQuality, setTableTheme, setTileBack, setVfxQuality }}>
      {children}
    </ThemeContext.Provider>
  )
}

export function useTheme() {
  return useContext(ThemeContext)
}

import { useCallback, useEffect, useRef, useState } from 'react'
import { readAuthToken, readAuthUser, readGuestIdentity } from '../../app/auth-context'
import { bindAudioUnlock } from '../../lib/sound'

const SPLASH_SESSION_KEY = 'maja.splashShown'
const SPRITE_URL = '/splash-intro-sprite.jpg'
const SPRITE_COLS = 8
const SPRITE_ROWS = 8
const SPRITE_FRAMES = SPRITE_COLS * SPRITE_ROWS
const SPRITE_DURATION_MS = 2960
const SPRITE_LOAD_TIMEOUT_MS = 5000
const AUTO_LOGIN_HOLD_MS = 1000
const EXIT_FADE_MS = 480

const SPLASH_BOOT_HINTS = [
  '正在给塞狗塞红中…',
  '塞狗正在叼红中赶来…',
  '正在掰塞狗嘴塞牌…',
  '塞狗把红中藏沙发底了…',
  '正在哄塞狗把红中吐出来…',
  '塞狗偷吃了两张红中…',
  '正在给塞狗顺毛开局…',
] as const

type SplashStage = 'video' | 'reveal' | 'ready' | 'autologin' | 'exiting'

function shouldShowSplash(): boolean {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') {
    return false
  }
  if (/jsdom/i.test(navigator.userAgent)) {
    return false
  }
  if (typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    return false
  }
  const path = window.location.pathname || '/'
  if (path.startsWith('/room/') || path.startsWith('/admin')) {
    return false
  }
  try {
    if (window.sessionStorage.getItem(SPLASH_SESSION_KEY) === '1') {
      return false
    }
  } catch {
    // ignore storage errors
  }
  return true
}

function hasAutoLoginIdentity(): boolean {
  return Boolean(readAuthToken() || readAuthUser() || readGuestIdentity())
}

export function SplashIntro() {
  const [visible, setVisible] = useState<boolean>(() => shouldShowSplash())
  const [stage, setStage] = useState<SplashStage>('video')
  const [shownCount, setShownCount] = useState(0) // 0..4: 塞 -> 狗 -> 红 -> 中
  const [shaking, setShaking] = useState(false)
  const [autoLoginDone, setAutoLoginDone] = useState(false)
  const [autoLoginEnabled] = useState<boolean>(() => hasAutoLoginIdentity())
  const [spriteReady, setSpriteReady] = useState(false)
  const [bootHint] = useState<string>(
    () => SPLASH_BOOT_HINTS[Math.floor(Math.random() * SPLASH_BOOT_HINTS.length)],
  )

  const spriteImgRef = useRef<HTMLImageElement | null>(null)
  const progressFillRef = useRef<HTMLSpanElement | null>(null)
  const progressPctRef = useRef<HTMLElement | null>(null)
  const stageRef = useRef<SplashStage>('video')
  const timersRef = useRef<number[]>([])
  const rafRef = useRef<number | null>(null)

  const setProgressVisual = useCallback((pct: number) => {
    const clamped = Math.max(0, Math.min(100, pct))
    if (progressFillRef.current) {
      progressFillRef.current.style.width = `${clamped.toFixed(2)}%`
    }
    if (progressPctRef.current) {
      progressPctRef.current.textContent = `${Math.round(clamped)}%`
    }
  }, [])

  const clearTimers = useCallback(() => {
    for (const id of timersRef.current) {
      window.clearTimeout(id)
    }
    timersRef.current = []
    if (rafRef.current !== null) {
      window.cancelAnimationFrame(rafRef.current)
      rafRef.current = null
    }
  }, [])

  const schedule = useCallback((fn: () => void, ms: number) => {
    const id = window.setTimeout(fn, ms)
    timersRef.current.push(id)
    return id
  }, [])

  const triggerShake = useCallback(() => {
    setShaking(false)
    window.requestAnimationFrame(() => {
      setShaking(true)
      schedule(() => setShaking(false), 360)
    })
  }, [schedule])

  const beginExit = useCallback(() => {
    if (stageRef.current === 'exiting') {
      return
    }
    stageRef.current = 'exiting'
    setStage('exiting')
    clearTimers()
    try {
      window.sessionStorage.setItem(SPLASH_SESSION_KEY, '1')
    } catch {
      // ignore
    }
    schedule(() => {
      setVisible(false)
    }, EXIT_FADE_MS)
  }, [clearTimers, schedule])

  const startCharacterReveal = useCallback(() => {
    if (stageRef.current !== 'video') {
      return
    }
    stageRef.current = 'reveal'
    setStage('reveal')
    setProgressVisual(50)

    // 1. 左上「塞」：重锤砸墙 + 震屏
    schedule(() => {
      setShownCount(1)
      setProgressVisual(62)
      triggerShake()
    }, 240)

    // 2. 右上「狗」：二哈 Q 弹跳歪头
    schedule(() => {
      setShownCount(2)
      setProgressVisual(75)
    }, 840)

    // 3. 左下「红」：朱砂大印盖章 + 震屏
    schedule(() => {
      setShownCount(3)
      setProgressVisual(88)
      triggerShake()
    }, 1440)

    // 4. 右下「中」：720° 飞牌暴击
    schedule(() => {
      setShownCount(4)
      setProgressVisual(100)
    }, 2040)

    // 100% 停顿一下 → 切换为「点击任意处进入游戏」并持续等待用户点击
    schedule(() => {
      stageRef.current = 'ready'
      setStage('ready')
    }, 2800)
  }, [schedule, setProgressVisual, triggerShake])

  useEffect(() => {
    if (!visible) {
      return
    }
    try {
      window.sessionStorage.setItem(SPLASH_SESSION_KEY, '1')
    } catch {
      // ignore
    }

    let cancelled = false
    let started = false

    const applyFrame = (frame: number) => {
      const el = spriteImgRef.current
      if (!el) return
      const col = frame % SPRITE_COLS
      const row = Math.floor(frame / SPRITE_COLS)
      const tx = -((col / SPRITE_COLS) * 100)
      const ty = -((row / SPRITE_ROWS) * 100)
      el.style.transform = `translate3d(${tx}%, ${ty}%, 0)`
    }

    const startSpritePlayback = () => {
      if (cancelled || started || stageRef.current !== 'video') {
        return
      }
      started = true
      applyFrame(0)
      setSpriteReady(true)
      const t0 = performance.now()
      let lastFrame = 0
      let lastPct = -1
      const step = (now: number) => {
        if (cancelled || stageRef.current !== 'video') {
          return
        }
        const elapsed = now - t0
        if (elapsed >= SPRITE_DURATION_MS) {
          applyFrame(SPRITE_FRAMES - 1)
          setProgressVisual(50)
          startCharacterReveal()
          return
        }
        const ratio = elapsed / SPRITE_DURATION_MS
        const nextFrame = Math.min(SPRITE_FRAMES - 1, Math.floor(ratio * SPRITE_FRAMES))
        if (nextFrame !== lastFrame) {
          lastFrame = nextFrame
          applyFrame(nextFrame)
        }
        const pctFloat = Math.min(50, ratio * 50)
        if (progressFillRef.current) {
          progressFillRef.current.style.width = `${pctFloat.toFixed(2)}%`
        }
        const nextPct = Math.round(pctFloat)
        if (nextPct !== lastPct) {
          lastPct = nextPct
          if (progressPctRef.current) {
            progressPctRef.current.textContent = `${nextPct}%`
          }
        }
        rafRef.current = window.requestAnimationFrame(step)
      }
      rafRef.current = window.requestAnimationFrame(step)
    }

    const img = spriteImgRef.current
    const onDecoded = () => {
      if (!cancelled) {
        startSpritePlayback()
      }
    }
    const triggerDecode = (el: HTMLImageElement) => {
      if (typeof el.decode === 'function') {
        el.decode().catch(() => undefined).finally(onDecoded)
      } else {
        onDecoded()
      }
    }

    if (img) {
      const handleLoad = () => triggerDecode(img)
      const handleError = () => {
        if (!cancelled && !started) {
          startCharacterReveal()
        }
      }
      img.addEventListener('load', handleLoad)
      img.addEventListener('error', handleError)
      if (img.complete && img.naturalWidth > 0) {
        triggerDecode(img)
      }

      // 极端弱网兜底：若 5s 仍未加载出精灵图，直接进入定格图标与四字阶段
      schedule(() => {
        if (!cancelled && !started && stageRef.current === 'video') {
          startCharacterReveal()
        }
      }, SPRITE_LOAD_TIMEOUT_MS)

      return () => {
        cancelled = true
        img.removeEventListener('load', handleLoad)
        img.removeEventListener('error', handleError)
        clearTimers()
      }
    }

    startCharacterReveal()
    return () => {
      cancelled = true
      clearTimers()
    }
  }, [clearTimers, schedule, setProgressVisual, startCharacterReveal, visible])

  const handleEnterClick = () => {
    if (stageRef.current !== 'ready') {
      return
    }
    // 借用户点击完成移动端音频解锁
    bindAudioUnlock()
    if (!autoLoginEnabled) {
      beginExit()
      return
    }
    stageRef.current = 'autologin'
    setStage('autologin')
    schedule(() => {
      setAutoLoginDone(true)
      schedule(() => {
        beginExit()
      }, 360)
    }, AUTO_LOGIN_HOLD_MS)
  }

  if (!visible) {
    return null
  }

  const showIcon = stage !== 'video'
  const showBootHint = stage === 'video' && !spriteReady
  const showProgress = stage === 'video' || stage === 'reveal'
  const showTapPrompt = stage === 'ready'
  const showTopAutoLogin = stage === 'autologin' || (stage === 'exiting' && autoLoginEnabled)

  return (
    <div
      className={[
        'df-splash-overlay',
        stage === 'ready' ? 'is-ready' : '',
        stage === 'exiting' ? 'is-exiting' : '',
        shaking ? 'is-shaking' : '',
      ]
        .filter(Boolean)
        .join(' ')}
      role={stage === 'ready' ? 'button' : 'presentation'}
      tabIndex={stage === 'ready' ? 0 : undefined}
      aria-label={stage === 'ready' ? '点击任意处进入游戏' : '塞狗红中开场动画'}
      onClick={handleEnterClick}
      onKeyDown={(event) => {
        if (stage === 'ready' && (event.key === 'Enter' || event.key === ' ')) {
          event.preventDefault()
          handleEnterClick()
        }
      }}
    >
      <div
        className={`df-splash-top-autologin${showTopAutoLogin ? ' is-visible' : ''}${autoLoginDone ? ' is-done' : ''}`}
        role="status"
        aria-live="polite"
      >
        {autoLoginDone ? (
          <span className="df-splash-check" aria-hidden="true">
            ✓
          </span>
        ) : (
          <span className="df-splash-spinner" aria-hidden="true" />
        )}
        <span>{autoLoginDone ? '自动登录成功，进入大厅' : '正在自动登录…'}</span>
      </div>

      <div className="df-splash-arena">
        <div className="df-splash-media-box">
          <div className={`df-splash-boot-hint${showBootHint ? ' is-visible' : ''}`} role="status" aria-live="polite">
            <span className="df-splash-spinner" aria-hidden="true" />
            <span>{bootHint}</span>
          </div>
          <div
            className={`df-splash-sprite-mask${spriteReady ? ' is-ready' : ''}${showIcon ? ' is-hidden' : ''}`}
            aria-hidden="true"
          >
            <img
              ref={spriteImgRef}
              className="df-splash-sprite-img"
              src={SPRITE_URL}
              alt=""
              draggable={false}
              decoding="async"
            />
          </div>
          <img
            className={`df-splash-brand-static${showIcon ? ' is-shown' : ''}${stage === 'ready' ? ' is-idle' : ''}`}
            src="/brand-icon.png"
            alt="塞狗红中"
            draggable={false}
          />
        </div>

        {/* 左上：塞（重锤砸墙） */}
        <div className={`df-splash-char df-splash-char-sai${shownCount >= 1 ? ' is-in' : ''}`} aria-hidden="true">
          <svg className="df-splash-crack" width="96" height="96" viewBox="0 0 96 96">
            <path
              d="M48 48 L12 18 M48 48 L22 72 M48 48 L82 28 M48 48 L72 80 M30 33 L16 42"
              stroke="#fce3a6"
              strokeWidth="2"
              strokeOpacity="0.72"
              strokeLinecap="round"
              fill="none"
            />
            <circle cx="16" cy="24" r="2.6" fill="#fde047" />
            <circle cx="80" cy="30" r="2.2" fill="#fb923c" />
          </svg>
          <svg width="72" height="72" viewBox="0 0 72 72">
            <defs>
              <linearGradient id="dfSplashSai" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#fff8d6" />
                <stop offset="55%" stopColor="#facc15" />
                <stop offset="100%" stopColor="#d97706" />
              </linearGradient>
            </defs>
            <rect x="6" y="8" width="60" height="56" rx="14" fill="#133d2e" stroke="#facc15" strokeWidth="3" />
            <text
              x="36"
              y="49"
              textAnchor="middle"
              fontSize="38"
              fontWeight="900"
              fill="url(#dfSplashSai)"
              stroke="#231204"
              strokeWidth="3.2"
              paintOrder="stroke"
            >
              塞
            </text>
          </svg>
        </div>

        {/* 右上：狗（二哈 Q 弹跳歪头） */}
        <div className={`df-splash-char df-splash-char-gou${shownCount >= 2 ? ' is-in' : ''}`} aria-hidden="true">
          <svg width="72" height="72" viewBox="0 0 72 72">
            <defs>
              <linearGradient id="dfSplashGou" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stopColor="#ffffff" />
                <stop offset="60%" stopColor="#bae6fd" />
                <stop offset="100%" stopColor="#38bdf8" />
              </linearGradient>
            </defs>
            <path
              d="M14 14 L24 4 L29 14 H43 L48 4 L58 14 C64 16 66 22 66 30 V48 C66 58 58 64 48 64 H24 C14 64 6 58 6 48 V30 C6 22 8 16 14 14 Z"
              fill="#102d3a"
              stroke="#7dd3fc"
              strokeWidth="3"
            />
            <text
              x="36"
              y="51"
              textAnchor="middle"
              fontSize="37"
              fontWeight="900"
              fill="url(#dfSplashGou)"
              stroke="#082032"
              strokeWidth="3.2"
              paintOrder="stroke"
            >
              狗
            </text>
          </svg>
        </div>

        {/* 左下：红（朱砂大印盖章） */}
        <div className={`df-splash-char df-splash-char-hong${shownCount >= 3 ? ' is-in' : ''}`} aria-hidden="true">
          <span className="df-splash-stamp-ring" />
          <svg width="72" height="72" viewBox="0 0 72 72">
            <defs>
              <linearGradient id="dfSplashHong" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#ffe4e6" />
                <stop offset="50%" stopColor="#fb7185" />
                <stop offset="100%" stopColor="#e11d48" />
              </linearGradient>
            </defs>
            <rect
              x="6"
              y="6"
              width="60"
              height="60"
              rx="12"
              fill="#4c0a18"
              stroke="#fb7185"
              strokeWidth="3.5"
              strokeDasharray="10 3"
            />
            <text
              x="36"
              y="49"
              textAnchor="middle"
              fontSize="38"
              fontWeight="900"
              fill="url(#dfSplashHong)"
              stroke="#2b040c"
              strokeWidth="3.2"
              paintOrder="stroke"
            >
              红
            </text>
          </svg>
        </div>

        {/* 右下：中（720° 飞牌暴击） */}
        <div className={`df-splash-char df-splash-char-zhong${shownCount >= 4 ? ' is-in' : ''}`} aria-hidden="true">
          <svg className="df-splash-burst" width="104" height="104" viewBox="0 0 104 104">
            <polygon
              points="52,4 58,34 88,16 70,46 100,52 70,58 88,88 58,70 52,100 46,70 16,88 34,58 4,52 34,46 16,16 46,34"
              fill="none"
              stroke="#fde047"
              strokeWidth="2.2"
              strokeOpacity="0.85"
            />
          </svg>
          <svg width="70" height="76" viewBox="0 0 70 76">
            <rect x="7" y="5" width="56" height="66" rx="12" fill="#fbf5e6" stroke="#f59e0b" strokeWidth="3.2" />
            <rect x="7" y="5" width="56" height="11" rx="6" fill="#0f766e" />
            <text
              x="35"
              y="55"
              textAnchor="middle"
              fontSize="40"
              fontWeight="900"
              fill="#dc2626"
              stroke="#7f1d1d"
              strokeWidth="1.6"
              paintOrder="stroke"
            >
              中
            </text>
          </svg>
        </div>
      </div>

      <div className="df-splash-bottom-zone">
        <div className={`df-splash-progress-wrap${showProgress ? ' is-visible' : ' is-hidden'}`} aria-label="加载进度">
          <div className="df-splash-progress-rail">
            <span
              ref={progressFillRef}
              className={`df-splash-progress-fill${stage === 'video' ? ' is-live' : ''}`}
            />
          </div>
          <em ref={progressPctRef} className="df-splash-progress-pct">
            0%
          </em>
        </div>
        <div className={`df-splash-tap-tip${showTapPrompt ? ' is-visible' : ''}`}>✦ 点击任意处进入游戏 ✦</div>
      </div>
    </div>
  )
}

import { useCallback, useEffect, useRef, useState } from 'react'
import { readAuthToken, readAuthUser, readGuestIdentity } from '../../app/auth-context'
import { bindAudioUnlock } from '../../lib/sound'

const SPLASH_SESSION_KEY = 'maja.splashShown'
const FALLBACK_VIDEO_MS = 3100
const AUTO_LOGIN_HOLD_MS = 1000
const EXIT_FADE_MS = 480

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
  const [progress, setProgress] = useState(0)
  const [shownCount, setShownCount] = useState(0) // 0..4: 塞 -> 狗 -> 红 -> 中
  const [shaking, setShaking] = useState(false)
  const [autoLoginDone, setAutoLoginDone] = useState(false)
  const [autoLoginEnabled] = useState<boolean>(() => hasAutoLoginIdentity())

  const videoRef = useRef<HTMLVideoElement | null>(null)
  const stageRef = useRef<SplashStage>('video')
  const timersRef = useRef<number[]>([])

  const clearTimers = useCallback(() => {
    for (const id of timersRef.current) {
      window.clearTimeout(id)
    }
    timersRef.current = []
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
    setProgress(5)

    // 1. 左上「塞」：重锤砸墙 + 震屏
    schedule(() => {
      setShownCount(1)
      setProgress(25)
      triggerShake()
    }, 240)

    // 2. 右上「狗」：二哈 Q 弹跳歪头
    schedule(() => {
      setShownCount(2)
      setProgress(50)
    }, 840)

    // 3. 左下「红」：朱砂大印盖章 + 震屏
    schedule(() => {
      setShownCount(3)
      setProgress(75)
      triggerShake()
    }, 1440)

    // 4. 右下「中」：720° 飞牌暴击
    schedule(() => {
      setShownCount(4)
      setProgress(100)
    }, 2040)

    // 100% 停顿一下 → 切换为「点击任意处进入游戏」并持续等待用户点击
    schedule(() => {
      stageRef.current = 'ready'
      setStage('ready')
    }, 2800)
  }, [schedule, triggerShake])

  useEffect(() => {
    if (!visible) {
      return
    }
    try {
      window.sessionStorage.setItem(SPLASH_SESSION_KEY, '1')
    } catch {
      // ignore
    }

    const video = videoRef.current
    let videoStarted = false

    const handleTimeUpdate = () => {
      if (video && video.currentTime > 0.05) {
        videoStarted = true
      }
    }
    const handleEnded = () => {
      videoStarted = true
      startCharacterReveal()
    }
    const handleError = () => {
      if (!videoStarted) {
        startCharacterReveal()
      }
    }

    if (video) {
      video.addEventListener('timeupdate', handleTimeUpdate)
      video.addEventListener('ended', handleEnded)
      video.addEventListener('error', handleError)
      const p = video.play()
      if (p && typeof p.catch === 'function') {
        p.catch(() => {
          // 省电模式或策略拦截自动播放时直接进入定格图标+四字开场阶段，不卡死
          startCharacterReveal()
        })
      }
      // 兜底：若 1.2s 内仍未起播，平滑转入图标与四字阶段
      schedule(() => {
        if (!videoStarted && stageRef.current === 'video') {
          startCharacterReveal()
        }
      }, 1200)
      // 视频最长兜底 3.8s 后必进入四字阶段
      schedule(() => {
        if (stageRef.current === 'video') {
          startCharacterReveal()
        }
      }, FALLBACK_VIDEO_MS + 700)
    } else {
      startCharacterReveal()
    }

    return () => {
      clearTimers()
      if (video) {
        video.removeEventListener('timeupdate', handleTimeUpdate)
        video.removeEventListener('ended', handleEnded)
        video.removeEventListener('error', handleError)
      }
    }
  }, [clearTimers, schedule, startCharacterReveal, visible])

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
  const showProgress = stage === 'reveal'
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
          <video
            ref={videoRef}
            className={`df-splash-video${showIcon ? ' is-hidden' : ''}`}
            src="/splash-intro.mp4"
            autoPlay
            muted
            playsInline
            preload="auto"
          />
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
            <span className="df-splash-progress-fill" style={{ width: `${progress}%` }} />
          </div>
          <em className="df-splash-progress-pct">{progress}%</em>
        </div>
        <div className={`df-splash-tap-tip${showTapPrompt ? ' is-visible' : ''}`}>✦ 点击任意处进入游戏 ✦</div>
      </div>
    </div>
  )
}

import { useCallback, useEffect, useRef, useState } from 'react'
import { readAuthToken, readAuthUser, readGuestIdentity } from '../../app/auth-context'

const SPLASH_SESSION_KEY = 'maja.splashShown'
const TARGET_VIDEO_DURATION_MS = 4500
const AUTO_LOGIN_HOLD_MS = 1050
const EXIT_FADE_MS = 500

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
  // 牌局内刷新重连或访问管理后台时不打断，仅冷启动进入首页/大厅时播放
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
  const [exiting, setExiting] = useState(false)
  const [progress, setProgress] = useState(0)
  const [autoLoginStage, setAutoLoginStage] = useState<'idle' | 'loading' | 'done'>('idle')
  const [autoLoginEnabled] = useState<boolean>(() => hasAutoLoginIdentity())
  const videoRef = useRef<HTMLVideoElement | null>(null)
  const finishedRef = useRef(false)
  const timersRef = useRef<number[]>([])

  const clearTimers = useCallback(() => {
    for (const id of timersRef.current) {
      window.clearTimeout(id)
    }
    timersRef.current = []
  }, [])

  const dismiss = useCallback(() => {
    if (finishedRef.current) {
      return
    }
    finishedRef.current = true
    clearTimers()
    try {
      window.sessionStorage.setItem(SPLASH_SESSION_KEY, '1')
    } catch {
      // ignore
    }
    setProgress(100)
    setExiting(true)
    const hideTimer = window.setTimeout(() => {
      setVisible(false)
    }, EXIT_FADE_MS)
    timersRef.current.push(hideTimer)
  }, [clearTimers])

  const beginPostVideoFinish = useCallback(() => {
    if (finishedRef.current) {
      return
    }
    if (!autoLoginEnabled) {
      dismiss()
      return
    }
    setAutoLoginStage('loading')
    setProgress(90)
    const doneTimer = window.setTimeout(() => {
      if (finishedRef.current) {
        return
      }
      setAutoLoginStage('done')
      setProgress(100)
      const exitTimer = window.setTimeout(() => {
        dismiss()
      }, 360)
      timersRef.current.push(exitTimer)
    }, AUTO_LOGIN_HOLD_MS)
    timersRef.current.push(doneTimer)
  }, [autoLoginEnabled, dismiss])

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
    let fallbackRaf = 0
    let videoStarted = false
    const videoProgressMax = autoLoginEnabled ? 84 : 100

    const startFallbackTimeline = () => {
      const startAt = performance.now()
      const duration = TARGET_VIDEO_DURATION_MS
      const tick = (now: number) => {
        if (finishedRef.current || videoStarted) {
          return
        }
        const ratio = Math.min(1, (now - startAt) / duration)
        setProgress(Math.round(ratio * videoProgressMax))
        if (ratio >= 1) {
          beginPostVideoFinish()
          return
        }
        fallbackRaf = window.requestAnimationFrame(tick)
      }
      fallbackRaf = window.requestAnimationFrame(tick)
    }

    const syncPlaybackRate = () => {
      if (!video) {
        return
      }
      const dur = Number.isFinite(video.duration) && video.duration > 0 ? video.duration : 6
      const targetSec = TARGET_VIDEO_DURATION_MS / 1000
      if (dur > targetSec) {
        video.playbackRate = dur / targetSec
      }
    }

    const handleTimeUpdate = () => {
      if (!video || finishedRef.current) {
        return
      }
      if (video.currentTime > 0.05) {
        videoStarted = true
      }
      const dur = Number.isFinite(video.duration) && video.duration > 0 ? video.duration : 6
      const ratio = Math.min(1, video.currentTime / dur)
      setProgress(Math.round(ratio * videoProgressMax))
      // 临近尾声提前浮现「正在自动登录…」，衔接更自然
      if (autoLoginEnabled && ratio >= 0.84) {
        setAutoLoginStage((prev) => (prev === 'idle' ? 'loading' : prev))
      }
    }

    const handleEnded = () => {
      videoStarted = true
      beginPostVideoFinish()
    }

    const handleError = () => {
      if (!videoStarted) {
        startFallbackTimeline()
      }
    }

    if (video) {
      video.addEventListener('loadedmetadata', syncPlaybackRate)
      video.addEventListener('timeupdate', handleTimeUpdate)
      video.addEventListener('ended', handleEnded)
      video.addEventListener('error', handleError)
      syncPlaybackRate()
      const playPromise = video.play()
      if (playPromise && typeof playPromise.catch === 'function') {
        playPromise.catch(() => {
          startFallbackTimeline()
        })
      }
      // 若 1.4s 内仍未起播（如省电模式拦截自动播放），自动走平滑兜底进度不卡死
      const stallTimer = window.setTimeout(() => {
        if (!videoStarted && !finishedRef.current) {
          startFallbackTimeline()
        }
      }, 1400)
      timersRef.current.push(stallTimer)
    } else {
      startFallbackTimeline()
    }

    // 绝对兜底上限：最长不超过 6.8s 必然退出
    const hardStopTimer = window.setTimeout(() => {
      dismiss()
    }, 6800)
    timersRef.current.push(hardStopTimer)

    return () => {
      clearTimers()
      if (fallbackRaf) {
        window.cancelAnimationFrame(fallbackRaf)
      }
      if (video) {
        video.removeEventListener('loadedmetadata', syncPlaybackRate)
        video.removeEventListener('timeupdate', handleTimeUpdate)
        video.removeEventListener('ended', handleEnded)
        video.removeEventListener('error', handleError)
      }
    }
  }, [autoLoginEnabled, beginPostVideoFinish, clearTimers, dismiss, visible])

  if (!visible) {
    return null
  }

  return (
    <div
      className={`df-splash-overlay${exiting ? ' is-exiting' : ''}`}
      role="presentation"
      aria-label="塞狗红中开场动画"
    >
      <button type="button" className="df-splash-skip" onClick={dismiss}>
        跳过
      </button>

      <div className="df-splash-center">
        <div className="df-splash-video-frame">
          <video
            ref={videoRef}
            className="df-splash-video"
            src="/splash-intro.mp4"
            autoPlay
            muted
            playsInline
            preload="auto"
          />
        </div>

        <div className="df-splash-footer">
          {autoLoginEnabled ? (
            <div
              className={`df-splash-autologin${autoLoginStage !== 'idle' ? ' is-visible' : ''}${autoLoginStage === 'done' ? ' is-done' : ''}`}
              role="status"
              aria-live="polite"
            >
              {autoLoginStage === 'done' ? (
                <span className="df-splash-check" aria-hidden="true">
                  ✓
                </span>
              ) : (
                <span className="df-splash-spinner" aria-hidden="true" />
              )}
              <span>{autoLoginStage === 'done' ? '欢迎回来，正在进入大厅' : '正在自动登录…'}</span>
            </div>
          ) : null}

          <div className="df-splash-progress-wrap" aria-label="加载进度">
            <div className="df-splash-progress-rail">
              <span className="df-splash-progress-fill" style={{ width: `${progress}%` }} />
            </div>
            <em className="df-splash-progress-pct">{progress}%</em>
          </div>
        </div>
      </div>
    </div>
  )
}

import { useCallback, useEffect, useRef, useState } from 'react'
import { Mic, MicOff } from 'lucide-react'
import { uploadVoiceClip } from '../../lib/api'

const MAX_RECORD_MS = 10_000
const MIN_RECORD_MS = 600
const CANCEL_SWIPE_PX = 48

type Props = {
  scope?: 'table' | 'dm'
  disabled?: boolean
  variant?: 'fab' | 'bar'
  onSent: (clip: { audioUrl: string; durationMs: number }) => void
}

function pickSupportedMimeType(): string {
  if (typeof MediaRecorder === 'undefined' || typeof MediaRecorder.isTypeSupported !== 'function') {
    return ''
  }
  const candidates = [
    'audio/webm;codecs=opus',
    'audio/webm',
    'audio/mp4',
    'audio/ogg;codecs=opus',
  ]
  for (const mime of candidates) {
    if (MediaRecorder.isTypeSupported(mime)) {
      return mime
    }
  }
  return ''
}

export function HoldToTalkButton({ scope = 'table', disabled = false, variant = 'fab', onSent }: Props) {
  const [recording, setRecording] = useState(false)
  const [canceling, setCanceling] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [elapsedMs, setElapsedMs] = useState(0)
  const [toast, setToast] = useState('')

  const recorderRef = useRef<MediaRecorder | null>(null)
  const streamRef = useRef<MediaStream | null>(null)
  const chunksRef = useRef<Blob[]>([])
  const startYRef = useRef<number>(0)
  const startTimeRef = useRef<number>(0)
  const cancelingRef = useRef<boolean>(false)
  const activePointerIdRef = useRef<number | null>(null)
  const timerRef = useRef<number | null>(null)
  const toastTimerRef = useRef<number | null>(null)
  const mountedRef = useRef<boolean>(true)

  const showToast = useCallback((message: string) => {
    setToast(message)
    if (toastTimerRef.current !== null) {
      window.clearTimeout(toastTimerRef.current)
    }
    toastTimerRef.current = window.setTimeout(() => {
      if (mountedRef.current) {
        setToast('')
      }
    }, 2400)
  }, [])

  const stopMediaTracks = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearInterval(timerRef.current)
      timerRef.current = null
    }
    if (streamRef.current) {
      streamRef.current.getTracks().forEach((track) => track.stop())
      streamRef.current = null
    }
    recorderRef.current = null
    activePointerIdRef.current = null
  }, [])

  useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
      stopMediaTracks()
      if (toastTimerRef.current !== null) {
        window.clearTimeout(toastTimerRef.current)
      }
    }
  }, [stopMediaTracks])

  const finishRecording = useCallback(
    (forceCancel: boolean) => {
      const recorder = recorderRef.current
      if (!recorder || recorder.state === 'inactive') {
        stopMediaTracks()
        setRecording(false)
        setCanceling(false)
        return
      }
      if (forceCancel) {
        cancelingRef.current = true
      }
      try {
        recorder.stop()
      } catch {
        stopMediaTracks()
        setRecording(false)
        setCanceling(false)
      }
    },
    [stopMediaTracks],
  )

  const beginRecording = useCallback(
    async (pointerId: number, clientY: number) => {
      if (disabled || uploading || recording) {
        return
      }
      if (typeof navigator === 'undefined' || !navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
        showToast('当前环境不支持录音（网页端需 HTTPS 或使用客户端）')
        return
      }

      activePointerIdRef.current = pointerId
      startYRef.current = clientY
      cancelingRef.current = false
      setCanceling(false)
      setElapsedMs(0)

      let stream: MediaStream
      try {
        stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      } catch {
        activePointerIdRef.current = null
        showToast('未获得麦克风权限')
        return
      }

      // If pointer already released while awaiting permission, abort cleanly.
      if (!mountedRef.current || activePointerIdRef.current !== pointerId) {
        stream.getTracks().forEach((track) => track.stop())
        return
      }

      streamRef.current = stream
      chunksRef.current = []
      const mimeType = pickSupportedMimeType()
      let recorder: MediaRecorder
      try {
        recorder = mimeType
          ? new MediaRecorder(stream, { mimeType, audioBitsPerSecond: 24_000 })
          : new MediaRecorder(stream)
      } catch {
        stream.getTracks().forEach((track) => track.stop())
        streamRef.current = null
        activePointerIdRef.current = null
        showToast('当前设备暂不支持语音录制')
        return
      }

      recorderRef.current = recorder
      startTimeRef.current = Date.now()
      setRecording(true)

      recorder.ondataavailable = (event) => {
        if (event.data && event.data.size > 0) {
          chunksRef.current.push(event.data)
        }
      }

      recorder.onstop = () => {
        const durationMs = Date.now() - startTimeRef.current
        const wasCanceled = cancelingRef.current
        const chunks = chunksRef.current
        const actualMime = recorder.mimeType || mimeType || 'audio/webm'
        stopMediaTracks()
        if (!mountedRef.current) {
          return
        }
        setRecording(false)
        setCanceling(false)
        setElapsedMs(0)

        if (wasCanceled) {
          return
        }
        if (durationMs < MIN_RECORD_MS || chunks.length === 0) {
          showToast('说话时间太短')
          return
        }

        const blob = new Blob(chunks, { type: actualMime })
        setUploading(true)
        void uploadVoiceClip(blob, Math.min(durationMs, MAX_RECORD_MS), scope)
          .then((result) => {
            if (mountedRef.current) {
              onSent(result)
            }
          })
          .catch((err) => {
            if (mountedRef.current) {
              showToast(err instanceof Error ? err.message : '语音发送失败')
            }
          })
          .finally(() => {
            if (mountedRef.current) {
              setUploading(false)
            }
          })
      }

      recorder.start()
      timerRef.current = window.setInterval(() => {
        const elapsed = Date.now() - startTimeRef.current
        if (mountedRef.current) {
          setElapsedMs(elapsed)
        }
        if (elapsed >= MAX_RECORD_MS) {
          finishRecording(false)
        }
      }, 120)
    },
    [disabled, finishRecording, onSent, recording, scope, showToast, stopMediaTracks, uploading],
  )

  const handlePointerDown = (event: React.PointerEvent<HTMLButtonElement>) => {
    event.preventDefault()
    try {
      event.currentTarget.setPointerCapture(event.pointerId)
    } catch {
      // ignore pointer capture unsupported
    }
    void beginRecording(event.pointerId, event.clientY)
  }

  const handlePointerMove = (event: React.PointerEvent<HTMLButtonElement>) => {
    if (activePointerIdRef.current !== event.pointerId || !recording) {
      return
    }
    const deltaUp = startYRef.current - event.clientY
    const nextCancel = deltaUp >= CANCEL_SWIPE_PX
    if (nextCancel !== cancelingRef.current) {
      cancelingRef.current = nextCancel
      setCanceling(nextCancel)
    }
  }

  const handlePointerUp = (event: React.PointerEvent<HTMLButtonElement>) => {
    if (activePointerIdRef.current !== event.pointerId) {
      return
    }
    finishRecording(cancelingRef.current)
  }

  const handlePointerCancel = (event: React.PointerEvent<HTMLButtonElement>) => {
    if (activePointerIdRef.current !== event.pointerId) {
      return
    }
    finishRecording(true)
  }

  const elapsedSec = Math.min(10, Math.floor(elapsedMs / 1000))
  const timerLabel = `0:${String(elapsedSec).padStart(2, '0')} / 0:10`

  return (
    <>
      <button
        type="button"
        className={[
          variant === 'bar' ? 'df-ptt-bar-btn' : 'df-ptt-fab-btn',
          recording ? 'is-recording' : '',
          canceling ? 'is-canceling' : '',
          uploading ? 'is-uploading' : '',
        ]
          .filter(Boolean)
          .join(' ')}
        disabled={disabled || uploading}
        aria-label="按住说话"
        title="按住说话（松开发送，上滑取消）"
        onContextMenu={(event) => event.preventDefault()}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerCancel}
      >
        {canceling ? <MicOff size={17} aria-hidden="true" /> : <Mic size={17} aria-hidden="true" />}
        {variant === 'bar' ? <span>{recording ? (canceling ? '松开取消' : '松开发送') : uploading ? '发送中…' : '按住说话'}</span> : null}
      </button>

      {recording ? (
        <div className={`df-ptt-hud${canceling ? ' is-canceling' : ''}`} role="status" aria-live="polite">
          <div className="df-ptt-waves" aria-hidden="true">
            <i />
            <i />
            <i />
            <i />
            <i />
            <i />
          </div>
          <strong className="df-ptt-timer">{timerLabel}</strong>
          <small className="df-ptt-hint">{canceling ? '松开手指，取消发送' : '松开发送 · 上滑取消'}</small>
        </div>
      ) : null}

      {toast ? (
        <div className="df-ptt-toast" role="status" aria-live="polite">
          {toast}
        </div>
      ) : null}
    </>
  )
}

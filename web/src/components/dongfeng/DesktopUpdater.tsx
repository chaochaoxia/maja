import { useCallback, useEffect, useState } from 'react'
import { CheckCircle2, Download, RefreshCw, Sparkles, X } from 'lucide-react'
import type { DownloadEvent, Update } from '@tauri-apps/plugin-updater'

const CHECK_EVENT = 'maja:check-update'

export function isTauriDesktop(): boolean {
  if (typeof window === 'undefined' || !('__TAURI_INTERNALS__' in window)) {
    return false
  }
  const ua = typeof navigator !== 'undefined' ? navigator.userAgent || '' : ''
  return !/Android|iPhone|iPad|iPod/i.test(ua)
}

export function triggerDesktopUpdateCheck() {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent(CHECK_EVENT))
  }
}

type Status = 'idle' | 'checking' | 'available' | 'downloading' | 'installing' | 'up-to-date' | 'error'

export function DesktopUpdater() {
  const [status, setStatus] = useState<Status>('idle')
  const [update, setUpdate] = useState<Update | null>(null)
  const [progress, setProgress] = useState<number>(0)
  const [downloadedBytes, setDownloadedBytes] = useState<number>(0)
  const [totalBytes, setTotalBytes] = useState<number>(0)
  const [errorMessage, setErrorMessage] = useState<string>('')
  const [modalOpen, setModalOpen] = useState<boolean>(false)

  const runCheck = useCallback(async (manual: boolean) => {
    if (!isTauriDesktop()) {
      return
    }
    if (manual) {
      setModalOpen(true)
      setStatus('checking')
      setErrorMessage('')
    }
    try {
      const { check } = await import('@tauri-apps/plugin-updater')
      const nextUpdate = await check()
      if (nextUpdate) {
        setUpdate(nextUpdate)
        setStatus('available')
        setModalOpen(true)
        return
      }
      setUpdate(null)
      if (manual) {
        setStatus('up-to-date')
      } else {
        setStatus('idle')
      }
    } catch (err) {
      if (manual) {
        setStatus('error')
        setErrorMessage(err instanceof Error ? err.message : '检查更新失败，请检查网络后重试')
      } else {
        setStatus('idle')
      }
    }
  }, [])

  useEffect(() => {
    if (!isTauriDesktop()) {
      return
    }
    const timer = window.setTimeout(() => {
      void runCheck(false)
    }, 1800)

    const onManualCheck = () => {
      void runCheck(true)
    }
    window.addEventListener(CHECK_EVENT, onManualCheck)

    return () => {
      window.clearTimeout(timer)
      window.removeEventListener(CHECK_EVENT, onManualCheck)
    }
  }, [runCheck])

  const handleInstall = async () => {
    if (!update || status === 'downloading' || status === 'installing') {
      return
    }
    setStatus('downloading')
    setProgress(0)
    setDownloadedBytes(0)
    setTotalBytes(0)
    setErrorMessage('')

    try {
      let total = 0
      let downloaded = 0
      await update.downloadAndInstall((event: DownloadEvent) => {
        if (event.event === 'Started') {
          total = event.data.contentLength ?? 0
          setTotalBytes(total)
        } else if (event.event === 'Progress') {
          downloaded += event.data.chunkLength
          setDownloadedBytes(downloaded)
          if (total > 0) {
            setProgress(Math.min(100, Math.round((downloaded / total) * 100)))
          }
        } else if (event.event === 'Finished') {
          setProgress(100)
          setStatus('installing')
        }
      })

      const { relaunch } = await import('@tauri-apps/plugin-process')
      await relaunch()
    } catch (err) {
      setStatus('error')
      setErrorMessage(err instanceof Error ? err.message : '下载或安装更新失败，请稍后重试')
    }
  }

  if (!modalOpen) {
    return null
  }

  const busy = status === 'checking' || status === 'downloading' || status === 'installing'
  const formatMB = (bytes: number) => `${(bytes / (1024 * 1024)).toFixed(1)} MB`

  return (
    <div
      className="df-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label="客户端更新"
      onClick={() => {
        if (!busy) {
          setModalOpen(false)
        }
      }}
    >
      <div className="df-modal-panel df-updater-modal" onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-download-title">
            <Sparkles size={16} aria-hidden="true" />
            <h3>
              {status === 'available' || status === 'downloading' || status === 'installing'
                ? `发现新版本 v${update?.version ?? ''}`
                : status === 'up-to-date'
                  ? '已是最新版本'
                  : status === 'error'
                    ? '检查更新失败'
                    : '检查客户端更新'}
            </h3>
          </div>
          {!busy ? (
            <button
              type="button"
              className="df-icon-close"
              aria-label="关闭更新弹窗"
              onClick={() => setModalOpen(false)}
            >
              <X size={18} />
            </button>
          ) : null}
        </header>

        <div className="df-updater-body">
          {status === 'checking' ? (
            <div className="df-updater-state">
              <RefreshCw size={22} className="df-spin-icon" aria-hidden="true" />
              <p>正在连接更新服务器检测新版本…</p>
            </div>
          ) : null}

          {status === 'up-to-date' ? (
            <div className="df-updater-state">
              <CheckCircle2 size={24} className="df-updater-ok-icon" aria-hidden="true" />
              <p>当前客户端已是最新版本，无需更新。</p>
              <button type="button" className="df-btn df-btn-primary" onClick={() => setModalOpen(false)}>
                知道了
              </button>
            </div>
          ) : null}

          {status === 'error' ? (
            <div className="df-updater-state">
              <p className="df-alert df-inline-alert" role="alert">
                {errorMessage || '检查更新失败，请稍后重试'}
              </p>
              <div className="df-modal-actions">
                <button type="button" className="df-btn df-btn-primary" onClick={() => void runCheck(true)}>
                  重新检查
                </button>
                <button type="button" className="df-btn df-btn-ghost" onClick={() => setModalOpen(false)}>
                  关闭
                </button>
              </div>
            </div>
          ) : null}

          {status === 'available' || status === 'downloading' || status === 'installing' ? (
            <>
              <p className="df-updater-desc">
                {update?.body?.trim() || '包含最新牌桌清晰度、交互体验优化与问题修复，建议立即更新。'}
              </p>

              {status === 'downloading' || status === 'installing' ? (
                <div className="df-updater-progress-wrap" aria-label="更新下载进度">
                  <div className="df-exp-bar">
                    <span style={{ width: `${status === 'installing' ? 100 : Math.max(6, progress)}%` }} />
                  </div>
                  <small>
                    {status === 'installing'
                      ? '安装完成，正在重启客户端…'
                      : totalBytes > 0
                        ? `正在下载更新 ${progress}%（${formatMB(downloadedBytes)} / ${formatMB(totalBytes)}）`
                        : '正在下载更新包…'}
                  </small>
                </div>
              ) : null}

              <div className="df-modal-actions">
                <button
                  type="button"
                  className="df-btn df-btn-primary"
                  disabled={busy}
                  onClick={() => void handleInstall()}
                >
                  <Download size={15} aria-hidden="true" />
                  <span>{busy ? '更新中…' : '立即更新并重启'}</span>
                </button>
                <button
                  type="button"
                  className="df-btn df-btn-ghost"
                  disabled={busy}
                  onClick={() => setModalOpen(false)}
                >
                  稍后再说
                </button>
              </div>
            </>
          ) : null}
        </div>
      </div>
    </div>
  )
}

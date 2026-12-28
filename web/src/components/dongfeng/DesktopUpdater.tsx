import { useCallback, useEffect, useState } from 'react'
import { Check, CheckCircle2, Copy, Download, RefreshCw, Sparkles, X } from 'lucide-react'
import type { DownloadEvent, Update } from '@tauri-apps/plugin-updater'

const CHECK_EVENT = 'maja:check-update'
const DEFAULT_MANIFEST_URLS = [
  'http://175.178.88.75:8088/downloads/latest.json',
  'https://github.com/chaochaoxia/maja/releases/latest/download/latest.json',
]
const FALLBACK_ANDROID_APK_URL = 'http://175.178.88.75:8088/downloads/Maja-Android-arm64.apk'

type AndroidUpdateInfo = {
  version: string
  notes: string
  url: string
}

type RemoteManifest = {
  version?: string
  notes?: string
  android?: {
    version?: string
    url?: string
  }
}

export function isTauriDesktop(): boolean {
  if (typeof window === 'undefined' || !('__TAURI_INTERNALS__' in window)) {
    return false
  }
  const ua = typeof navigator !== 'undefined' ? navigator.userAgent || '' : ''
  return !/Android|iPhone|iPad|iPod/i.test(ua)
}

export function isTauriAndroid(): boolean {
  if (typeof window === 'undefined' || !('__TAURI_INTERNALS__' in window)) {
    return false
  }
  const ua = typeof navigator !== 'undefined' ? navigator.userAgent || '' : ''
  return /Android/i.test(ua)
}

export function isTauriApp(): boolean {
  return isTauriDesktop() || isTauriAndroid()
}

export function compareSemver(a: string, b: string): number {
  const parse = (v: string) =>
    v
      .trim()
      .replace(/^v/i, '')
      .split('-')[0]
      .split('.')
      .map((part) => Number.parseInt(part, 10) || 0)
  const pa = parse(a)
  const pb = parse(b)
  const len = Math.max(pa.length, pb.length, 3)
  for (let i = 0; i < len; i += 1) {
    const diff = (pa[i] ?? 0) - (pb[i] ?? 0)
    if (diff !== 0) return diff > 0 ? 1 : -1
  }
  return 0
}

function getCurrentAppVersion(): string {
  return typeof __APP_VERSION__ === 'string' && __APP_VERSION__ ? __APP_VERSION__ : '1.0.0'
}

function resolveAndroidManifestUrls(): string[] {
  const urls: string[] = []
  const envDownload =
    typeof import.meta !== 'undefined' && typeof import.meta.env?.VITE_DOWNLOAD_BASE_URL === 'string'
      ? import.meta.env.VITE_DOWNLOAD_BASE_URL.trim().replace(/\/+$/, '')
      : ''
  if (envDownload) {
    urls.push(envDownload.endsWith('/latest.json') ? envDownload : `${envDownload}/latest.json`)
  }
  for (const fallback of DEFAULT_MANIFEST_URLS) {
    if (!urls.includes(fallback)) {
      urls.push(fallback)
    }
  }
  return urls
}

async function checkAndroidManifestUpdate(): Promise<AndroidUpdateInfo | null> {
  const currentVersion = getCurrentAppVersion()
  let lastError: Error | null = null

  for (const manifestUrl of resolveAndroidManifestUrls()) {
    try {
      const response = await fetch(`${manifestUrl}?t=${Date.now()}`, { cache: 'no-store' })
      if (!response.ok) {
        lastError = new Error(`HTTP ${response.status}`)
        continue
      }
      const manifest = (await response.json()) as RemoteManifest
      const remoteVersion = (manifest.android?.version || manifest.version || '').trim().replace(/^v/i, '')
      if (!remoteVersion) {
        continue
      }
      if (compareSemver(remoteVersion, currentVersion) > 0) {
        const apkUrl =
          manifest.android?.url?.trim() ||
          manifestUrl.replace(/\/latest\.json$/i, '/Maja-Android-arm64.apk') ||
          FALLBACK_ANDROID_APK_URL
        return {
          version: remoteVersion,
          notes: (manifest.notes || '').trim(),
          url: apkUrl,
        }
      }
      return null
    } catch (err) {
      lastError = err instanceof Error ? err : new Error('网络异常')
    }
  }

  if (lastError) {
    throw lastError
  }
  return null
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
  const [androidUpdate, setAndroidUpdate] = useState<AndroidUpdateInfo | null>(null)
  const [copiedUrl, setCopiedUrl] = useState<boolean>(false)
  const [progress, setProgress] = useState<number>(0)
  const [downloadedBytes, setDownloadedBytes] = useState<number>(0)
  const [totalBytes, setTotalBytes] = useState<number>(0)
  const [errorMessage, setErrorMessage] = useState<string>('')
  const [modalOpen, setModalOpen] = useState<boolean>(false)

  const runCheck = useCallback(async (manual: boolean) => {
    const desktop = isTauriDesktop()
    const android = isTauriAndroid()
    if (!desktop && !android) {
      return
    }
    if (manual) {
      setModalOpen(true)
      setStatus('checking')
      setErrorMessage('')
    }
    try {
      if (android) {
        const nextAndroid = await checkAndroidManifestUpdate()
        if (nextAndroid) {
          setAndroidUpdate(nextAndroid)
          setUpdate(null)
          setStatus('available')
          setModalOpen(true)
          return
        }
        setAndroidUpdate(null)
        setStatus(manual ? 'up-to-date' : 'idle')
        return
      }

      const { check } = await import('@tauri-apps/plugin-updater')
      const nextUpdate = await check()
      if (nextUpdate) {
        setUpdate(nextUpdate)
        setAndroidUpdate(null)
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
    if (!isTauriApp()) {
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
    if (androidUpdate) {
      window.open(androidUpdate.url, '_blank', 'noopener,noreferrer')
      return
    }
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

  const handleCopyAndroidUrl = async () => {
    if (!androidUpdate) {
      return
    }
    try {
      await navigator.clipboard?.writeText(androidUpdate.url)
      setCopiedUrl(true)
      window.setTimeout(() => setCopiedUrl(false), 1800)
    } catch {
      // clipboard unavailable
    }
  }

  if (!modalOpen) {
    return null
  }

  const busy = status === 'checking' || status === 'downloading' || status === 'installing'
  const formatMB = (bytes: number) => `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  const nextVersionLabel = androidUpdate?.version ?? update?.version ?? ''
  const nextNotes = androidUpdate?.notes || update?.body?.trim() || ''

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
                ? `发现新版本 v${nextVersionLabel}`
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
              <p>正在检测新版本…</p>
            </div>
          ) : null}

          {status === 'up-to-date' ? (
            <div className="df-updater-state">
              <CheckCircle2 size={24} className="df-updater-ok-icon" aria-hidden="true" />
              <p>当前已是最新版本（v{getCurrentAppVersion()}）。</p>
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
                {nextNotes || '包含最新体验优化与问题修复，建议更新。'}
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
                {androidUpdate ? (
                  <>
                    <a
                      className="df-btn df-btn-primary"
                      href={androidUpdate.url}
                      target="_blank"
                      rel="noreferrer"
                    >
                      <Download size={15} aria-hidden="true" />
                      <span>下载新版 APK</span>
                    </a>
                    <button
                      type="button"
                      className="df-btn df-btn-secondary"
                      onClick={() => void handleCopyAndroidUrl()}
                    >
                      {copiedUrl ? <Check size={14} aria-hidden="true" /> : <Copy size={14} aria-hidden="true" />}
                      <span>{copiedUrl ? '已复制' : '复制链接'}</span>
                    </button>
                  </>
                ) : (
                  <button
                    type="button"
                    className="df-btn df-btn-primary"
                    disabled={busy}
                    onClick={() => void handleInstall()}
                  >
                    <Download size={15} aria-hidden="true" />
                    <span>{busy ? '更新中…' : '立即更新并重启'}</span>
                  </button>
                )}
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

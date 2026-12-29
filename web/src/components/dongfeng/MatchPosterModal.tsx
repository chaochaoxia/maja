import { useEffect, useState } from 'react'
import { Download, RefreshCw, Share2, Sparkles, X } from 'lucide-react'
import {
  canSharePosterFile,
  generateMatchPosterDataUrl,
  isIOSDevice,
  savePosterDataUrl,
  sharePosterDataUrl,
  type MatchPosterOptions,
} from '../../lib/posterGenerator'

type Props = {
  open: boolean
  options: MatchPosterOptions | null
  onClose: () => void
}

export function MatchPosterModal({ open, options, onClose }: Props) {
  const [dataUrl, setDataUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [saveTip, setSaveTip] = useState('')
  const [shareable, setShareable] = useState(false)
  const isIOS = isIOSDevice()

  useEffect(() => {
    if (!open || !options) {
      return
    }
    let cancelled = false
    setLoading(true)
    setError('')
    setSaveTip('')
    setDataUrl('')

    void canSharePosterFile().then((ok) => {
      if (!cancelled) setShareable(ok)
    })

    void generateMatchPosterDataUrl(options)
      .then((url) => {
        if (!cancelled) {
          setDataUrl(url)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : '生成战绩海报失败')
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [open, options])

  if (!open || !options) {
    return null
  }

  const filename = `塞狗红中-战绩-${options.roomCode || 'match'}.png`

  const handleSave = async () => {
    if (!dataUrl) return
    const result = await savePosterDataUrl(dataUrl, filename)
    if (result === 'longpress') {
      setSaveTip('iOS 网页端请长按上方海报 → 选择「存储到“照片”」')
    } else if (result === 'downloaded') {
      setSaveTip('已开始下载战绩海报')
    }
  }

  return (
    <div
      className="df-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label="国风战绩海报"
      onClick={onClose}
    >
      <div className="df-modal-panel df-poster-modal" onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-download-title">
            <Sparkles size={16} aria-hidden="true" />
            <h3>战绩海报</h3>
          </div>
          <button type="button" className="df-icon-close" aria-label="关闭战绩海报" onClick={onClose}>
            <X size={18} />
          </button>
        </header>

        <div className="df-poster-body">
          {loading ? (
            <div className="df-updater-state">
              <RefreshCw size={20} className="df-spin-icon" aria-hidden="true" />
              <p>正在绘制国风战绩单…</p>
            </div>
          ) : error ? (
            <p className="df-alert df-inline-alert" role="alert">
              {error}
            </p>
          ) : dataUrl ? (
            <div className="df-poster-preview-wrap">
              <img src={dataUrl} alt="塞狗红中战绩海报" className="df-poster-preview-img" />
              {saveTip || isIOS ? (
                <p className="df-poster-ios-tip" role="status">
                  {saveTip || '长按海报可直接「存储到“照片”」'}
                </p>
              ) : null}
            </div>
          ) : null}
        </div>

        <footer className="df-modal-actions df-poster-actions">
          <button
            type="button"
            className="df-btn df-btn-primary"
            disabled={!dataUrl}
            onClick={() => void handleSave()}
          >
            <Download size={15} aria-hidden="true" />
            <span>保存图片</span>
          </button>
          {shareable && !isIOS ? (
            <button
              type="button"
              className="df-btn df-btn-secondary"
              disabled={!dataUrl}
              onClick={() => {
                void sharePosterDataUrl(dataUrl, filename).catch(() => {
                  void handleSave()
                })
              }}
            >
              <Share2 size={15} aria-hidden="true" />
              <span>分享</span>
            </button>
          ) : null}
          <button type="button" className="df-btn df-btn-ghost" onClick={onClose}>
            关闭
          </button>
        </footer>
      </div>
    </div>
  )
}

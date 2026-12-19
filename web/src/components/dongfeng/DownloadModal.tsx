import { Download, ExternalLink, Laptop, Monitor, Share, Smartphone, X } from 'lucide-react'

type PlatformId = 'android' | 'windows' | 'macos' | 'ios'

const GITHUB_RELEASE_BASE = 'https://github.com/chaochaoxia/maja/releases/latest/download'

export type DownloadItem = {
  id: Exclude<PlatformId, 'ios'>
  name: string
  subtitle: string
  filename: string
  directUrl: string
  githubUrl: string
}

export const DOWNLOAD_ITEMS: DownloadItem[] = [
  {
    id: 'android',
    name: 'Android 客户端',
    subtitle: 'Android 7.0+ · ARM64 已签名安装包 (.apk)',
    filename: 'Maja-Android-arm64.apk',
    directUrl: '/downloads/Maja-Android-arm64.apk',
    githubUrl: `${GITHUB_RELEASE_BASE}/Maja-Android-arm64.apk`,
  },
  {
    id: 'windows',
    name: 'Windows 客户端',
    subtitle: 'Windows 10 / 11 · 64 位中文安装向导 (.exe)',
    filename: 'Maja-Windows-x64.exe',
    directUrl: '/downloads/Maja-Windows-x64.exe',
    githubUrl: `${GITHUB_RELEASE_BASE}/Maja-Windows-x64.exe`,
  },
  {
    id: 'macos',
    name: 'macOS 客户端',
    subtitle: 'macOS 11+ · Apple Silicon M 芯片 (.dmg)',
    filename: 'Maja-macOS-arm64.dmg',
    directUrl: '/downloads/Maja-macOS-arm64.dmg',
    githubUrl: `${GITHUB_RELEASE_BASE}/Maja-macOS-arm64.dmg`,
  },
]

export function shouldShowDownloadEntry(): boolean {
  if (typeof window === 'undefined') {
    return true
  }
  if ('__TAURI_INTERNALS__' in window) {
    return false
  }
  const nav = window.navigator as Navigator & { standalone?: boolean }
  if (nav.standalone === true) {
    return false
  }
  if (typeof window.matchMedia === 'function' && window.matchMedia('(display-mode: standalone)').matches) {
    return false
  }
  return true
}

function detectPlatform(): PlatformId | null {
  if (typeof navigator === 'undefined') {
    return null
  }
  const ua = navigator.userAgent || ''
  if (/Android/i.test(ua)) {
    return 'android'
  }
  if (/iPhone|iPad|iPod/i.test(ua)) {
    return 'ios'
  }
  if (/Windows/i.test(ua)) {
    return 'windows'
  }
  if (/Macintosh|Mac OS X/i.test(ua)) {
    return 'macos'
  }
  return null
}

function PlatformIcon({ id }: { id: PlatformId }) {
  if (id === 'android' || id === 'ios') {
    return <Smartphone size={18} aria-hidden="true" />
  }
  if (id === 'windows') {
    return <Monitor size={18} aria-hidden="true" />
  }
  return <Laptop size={18} aria-hidden="true" />
}

type Props = {
  open: boolean
  onClose: () => void
}

export function DownloadModal({ open, onClose }: Props) {
  if (!open) {
    return null
  }

  const currentPlatform = detectPlatform()

  return (
    <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="下载客户端" onClick={onClose}>
      <div className="df-modal-panel df-download-modal" onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-download-title">
            <Download size={17} aria-hidden="true" />
            <h3>下载「塞狗红中」客户端</h3>
          </div>
          <button type="button" className="df-icon-close" aria-label="关闭下载弹窗" onClick={onClose}>
            <X size={18} />
          </button>
        </header>

        <div className="df-download-body">
          <p className="df-download-lead">提供本站直连高速下载与 GitHub Releases 备用源，按设备选择安装即可。</p>

          <div className="df-download-list">
            {DOWNLOAD_ITEMS.map((item) => {
              const recommended = currentPlatform === item.id
              return (
                <div
                  key={item.id}
                  className={`df-download-card${recommended ? ' is-recommended' : ''}`}
                >
                  <div className="df-download-card-head">
                    <span className="df-download-icon">
                      <PlatformIcon id={item.id} />
                    </span>
                    <div className="df-download-meta">
                      <strong>
                        {item.name}
                        {recommended ? <em className="df-download-tag">当前设备</em> : null}
                      </strong>
                      <small>{item.subtitle}</small>
                    </div>
                  </div>
                  <div className="df-download-links">
                    <a
                      className="df-btn df-btn-primary df-download-btn"
                      href={item.directUrl}
                      download={item.filename}
                    >
                      <Download size={14} aria-hidden="true" />
                      <span>高速下载</span>
                    </a>
                    <a
                      className="df-btn df-btn-ghost df-download-btn"
                      href={item.githubUrl}
                      target="_blank"
                      rel="noreferrer"
                    >
                      <ExternalLink size={13} aria-hidden="true" />
                      <span>GitHub 备用</span>
                    </a>
                  </div>
                </div>
              )
            })}

            <div className={`df-download-card df-download-ios${currentPlatform === 'ios' ? ' is-recommended' : ''}`}>
              <div className="df-download-card-head">
                <span className="df-download-icon">
                  <PlatformIcon id="ios" />
                </span>
                <div className="df-download-meta">
                  <strong>
                    iOS 全屏主屏 App
                    {currentPlatform === 'ios' ? <em className="df-download-tag">当前设备</em> : null}
                  </strong>
                  <small>免签名免过期 · Safari 一键添加到桌面全屏游玩</small>
                </div>
              </div>
              <p className="df-download-ios-steps">
                <Share size={13} aria-hidden="true" />
                <span>使用 iPhone Safari 打开本页 → 点击底部「分享」→ 选择「添加到主屏幕」</span>
              </p>
            </div>
          </div>

          <div className="df-download-tips">
            <span>
              <strong>macOS 提示：</strong>首次打开若提示“已损坏/无法验证”，终端执行 <code>xattr -cr /Applications/Maja.app</code>
            </span>
            <span>
              <strong>Windows 提示：</strong>SmartScreen 弹窗点击「更多信息 → 仍要运行」即可安装
            </span>
          </div>
        </div>
      </div>
    </div>
  )
}

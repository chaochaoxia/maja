import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Download, LogIn, Palette, Sparkles, UserCheck, UserPlus, Users } from 'lucide-react'
import {
  clearAuthSession,
  readAuthToken,
  readAuthUser,
  readGuestIdentity,
  updateStoredAuthUser,
} from '../app/auth-context'
import { AuthEntryModal, type AuthModalMode } from '../components/dongfeng/AuthEntryModal'
import { DownloadModal, shouldShowDownloadEntry } from '../components/dongfeng/DownloadModal'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import { Face } from '../components/dongfeng/tiles'
import * as api from '../lib/api'
import '../styles/dongfeng.css'

const HERO_TILES = ['1万', '中', '东', '发', '1筒']

export function WelcomePage() {
  const navigate = useNavigate()
  const [authModal, setAuthModal] = useState<AuthModalMode | null>(null)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [downloadOpen, setDownloadOpen] = useState(false)
  const [restoringSession, setRestoringSession] = useState(() => Boolean(readAuthToken() || readGuestIdentity()))
  const showDownload = shouldShowDownloadEntry()

  useEffect(() => {
    const token = readAuthToken()
    const cachedUser = readAuthUser()
    const guest = readGuestIdentity()

    if (!token) {
      if (guest) {
        navigate('/lobby', { replace: true })
      } else {
        setRestoringSession(false)
      }
      return
    }

    let disposed = false
    const fetchMe = typeof api.fetchCurrentUser === 'function' ? api.fetchCurrentUser : undefined
    if (!fetchMe) {
      if (cachedUser) {
        navigate('/lobby', { replace: true })
      } else {
        setRestoringSession(false)
      }
      return
    }

    fetchMe()
      .then((fresh) => {
        if (disposed) {
          return
        }
        updateStoredAuthUser(fresh)
        navigate('/lobby', { replace: true })
      })
      .catch((err: unknown) => {
        if (disposed) {
          return
        }
        const status = (err as { status?: number } | null)?.status
        if (status === 401) {
          clearAuthSession()
          setRestoringSession(false)
          return
        }
        if (cachedUser) {
          navigate('/lobby', { replace: true })
        } else {
          setRestoringSession(false)
        }
      })

    return () => {
      disposed = true
    }
  }, [navigate])

  return (
    <main className="df-stage df-stage-shell df-welcome-stage">
      <div className="df-shell-bg" aria-hidden="true" />

      <header className="df-shell-nav">
        <div className="df-brand-pill">
          <span className="df-brand-seal">
            <img src="/brand-icon.png" alt="塞狗红中" draggable={false} />
          </span>
          <div className="df-brand-copy">
            <strong>MAJA · 塞狗红中</strong>
            <small>私人麻将在线对战</small>
          </div>
        </div>
        <div className="df-nav-right">
          {showDownload ? (
            <button type="button" className="df-nav-btn df-nav-download-btn" onClick={() => setDownloadOpen(true)}>
              <Download size={15} />
              <span>下载客户端</span>
            </button>
          ) : null}
          <button type="button" className="df-nav-btn" onClick={() => setSettingsOpen(true)}>
            <Palette size={15} />
            <span>风格与规则</span>
          </button>
        </div>
      </header>

      <section className="df-lobby-layout df-welcome-layout" aria-label="塞狗红中入口">
        <div className="df-lobby-hero">
          <div className="df-hero-plinth" aria-hidden="true">
            <div className="df-hero-table-disc" />
            <div className="df-hero-tiles">
              {HERO_TILES.map((tile, index) => (
                <div key={tile} className={`df-hero-tile df-hero-tile-${index}`}>
                  <Face tile={tile} variant="stand" />
                </div>
              ))}
            </div>
          </div>

          <div className="df-hero-copy">
            <span className="df-eyebrow-tag">SGMAJA · SAIGOU HONGZHONG</span>
            <h1>塞狗红中</h1>
            <p className="df-hero-desc">经典东风 · 红中百变 · 登录自定义头像昵称与 LV1–LV10 炫酷雀神称号</p>
            <div className="df-hero-badges">
              <span>
                <Users size={13} />
                支持登录与游客双模式
              </span>
              <span>
                <Sparkles size={13} />
                LV.1 纯血大冤种 → LV.10 万物皆可胡
              </span>
            </div>
          </div>
        </div>

        <div className="df-glass-card df-lobby-card df-entry-card">
          {restoringSession ? (
            <div className="df-restoring-session" role="status" aria-live="polite">
              <Sparkles size={18} aria-hidden="true" />
              <strong>正在恢复上次登录状态…</strong>
              <p>即将自动进入游戏大厅</p>
            </div>
          ) : (
            <>
              <div className="df-card-heading">
                <h2>欢迎入局</h2>
                <p>登录账号可自定义头像昵称并累积 LV1–LV10 等级称号，或以游客身份快速开打</p>
              </div>
              <div className="df-entry-buttons">
                <button type="button" className="df-btn df-btn-primary" onClick={() => setAuthModal('login')}>
                  <LogIn size={17} aria-hidden="true" />
                  玩家登录
                </button>
                <button type="button" className="df-btn df-btn-secondary" onClick={() => setAuthModal('guest')}>
                  <UserCheck size={17} aria-hidden="true" />
                  游客进入
                </button>
                <button type="button" className="df-btn df-btn-ghost" onClick={() => setAuthModal('register')}>
                  <UserPlus size={17} aria-hidden="true" />
                  注册
                </button>
              </div>
            </>
          )}
        </div>
      </section>

      <AuthEntryModal
        mode={authModal}
        onChangeMode={setAuthModal}
        onClose={() => setAuthModal(null)}
      />
      <DownloadModal open={downloadOpen} onClose={() => setDownloadOpen(false)} />
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </main>
  )
}

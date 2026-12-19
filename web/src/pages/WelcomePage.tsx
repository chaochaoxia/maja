import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowLeft, Download, KeyRound, LogIn, Palette, Sparkles, User, UserCheck, UserPlus, Users } from 'lucide-react'
import { writeAuthSession, writeGuestIdentity } from '../app/auth-context'
import { AvatarPicker } from '../components/dongfeng/AvatarPicker'
import { pickRandomPresetAvatar } from '../components/dongfeng/avatars'
import { DownloadModal, shouldShowDownloadEntry } from '../components/dongfeng/DownloadModal'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import { Face } from '../components/dongfeng/tiles'
import * as api from '../lib/api'
import '../styles/dongfeng.css'

const HERO_TILES = ['1万', '中', '东', '发', '1筒']

type EntryMode = 'menu' | 'login' | 'guest' | 'register'

export function WelcomePage() {
  const navigate = useNavigate()
  const [mode, setMode] = useState<EntryMode>('menu')
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [downloadOpen, setDownloadOpen] = useState(false)
  const showDownload = shouldShowDownloadEntry()
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  // Guest form state
  const [guestNickname, setGuestNickname] = useState('')
  const [guestAvatar, setGuestAvatar] = useState('')

  // Login form state
  const [loginUsername, setLoginUsername] = useState('')
  const [loginPassword, setLoginPassword] = useState('')

  // Register form state
  const [regUsername, setRegUsername] = useState('')
  const [regNickname, setRegNickname] = useState('')
  const [regPassword, setRegPassword] = useState('')
  const [regConfirmPassword, setRegConfirmPassword] = useState('')
  const [regAvatar, setRegAvatar] = useState('')

  const switchMode = (next: EntryMode) => {
    setError('')
    setMode(next)
  }

  const handleGuestEnter = () => {
    const trimmed = guestNickname.trim()
    if (!trimmed) {
      setError('请填写昵称')
      return
    }
    const chosenAvatar = guestAvatar || pickRandomPresetAvatar()
    writeGuestIdentity({ nickname: trimmed, avatar: chosenAvatar })
    navigate('/lobby')
  }

  const handleLogin = async () => {
    const username = loginUsername.trim()
    if (!username || !loginPassword) {
      setError('请输入账号和密码')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const result = await api.loginAccount({ username, password: loginPassword })
      writeAuthSession(result.authToken, result.user)
      navigate('/lobby')
    } catch (err) {
      setError(err instanceof Error ? err.message : '登录失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleRegister = async () => {
    const username = regUsername.trim()
    const nickname = regNickname.trim()
    if (!nickname) {
      setError('请填写昵称')
      return
    }
    if (!username) {
      setError('请填写账号（3-20 位字母/数字/下划线）')
      return
    }
    if (regPassword.length < 6) {
      setError('密码长度至少 6 位')
      return
    }
    if (regPassword !== regConfirmPassword) {
      setError('两次输入的密码不一致')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload: {
        username: string
        password: string
        confirmPassword: string
        nickname: string
        avatar?: string
      } = {
        username,
        password: regPassword,
        confirmPassword: regConfirmPassword,
        nickname,
      }
      if (regAvatar) {
        payload.avatar = regAvatar
      }
      const result = await api.registerAccount(payload)
      writeAuthSession(result.authToken, result.user)
      navigate('/lobby')
    } catch (err) {
      setError(err instanceof Error ? err.message : '注册失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="df-stage df-stage-shell">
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

      <section className="df-lobby-layout" aria-label="塞狗红中入口">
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
          {mode === 'menu' ? (
            <>
              <div className="df-card-heading">
                <h2>欢迎入局</h2>
                <p>登录账号可自定义头像昵称并累积 LV1–LV10 等级称号，或以游客身份快速开打</p>
              </div>
              <div className="df-entry-buttons">
                <button type="button" className="df-btn df-btn-primary" onClick={() => switchMode('login')}>
                  <LogIn size={17} aria-hidden="true" />
                  玩家登录
                </button>
                <button type="button" className="df-btn df-btn-secondary" onClick={() => switchMode('guest')}>
                  <UserCheck size={17} aria-hidden="true" />
                  游客进入
                </button>
                <button type="button" className="df-btn df-btn-ghost" onClick={() => switchMode('register')}>
                  <UserPlus size={17} aria-hidden="true" />
                  注册
                </button>
              </div>
            </>
          ) : null}

          {mode === 'login' ? (
            <form
              className="df-entry-form"
              onSubmit={(event) => {
                event.preventDefault()
                void handleLogin()
              }}
            >
              <div className="df-entry-subhead">
                <button type="button" className="df-back-link" onClick={() => switchMode('menu')}>
                  <ArrowLeft size={15} aria-hidden="true" />
                  返回
                </button>
                <h2>玩家登录</h2>
              </div>

              <label className="df-field-group">
                <span>账号</span>
                <div className="df-input-wrap">
                  <User size={16} className="df-input-icon" aria-hidden="true" />
                  <input
                    aria-label="账号"
                    placeholder="请输入登录账号"
                    autoComplete="username"
                    maxLength={20}
                    value={loginUsername}
                    onChange={(event) => setLoginUsername(event.target.value)}
                  />
                </div>
              </label>

              <label className="df-field-group">
                <span>密码</span>
                <div className="df-input-wrap">
                  <KeyRound size={16} className="df-input-icon" aria-hidden="true" />
                  <input
                    aria-label="密码"
                    type="password"
                    placeholder="请输入密码"
                    autoComplete="current-password"
                    maxLength={64}
                    value={loginPassword}
                    onChange={(event) => setLoginPassword(event.target.value)}
                  />
                </div>
              </label>

              {error ? (
                <p className="df-alert df-inline-alert" role="alert">
                  {error}
                </p>
              ) : null}

              <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
                <LogIn size={16} aria-hidden="true" />
                {submitting ? '登录中…' : '立即登录'}
              </button>
            </form>
          ) : null}

          {mode === 'guest' ? (
            <form
              className="df-entry-form"
              onSubmit={(event) => {
                event.preventDefault()
                handleGuestEnter()
              }}
            >
              <div className="df-entry-subhead">
                <button type="button" className="df-back-link" onClick={() => switchMode('menu')}>
                  <ArrowLeft size={15} aria-hidden="true" />
                  返回
                </button>
                <h2>游客进入</h2>
              </div>

              <label className="df-field-group">
                <span>昵称</span>
                <div className="df-input-wrap">
                  <User size={16} className="df-input-icon" aria-hidden="true" />
                  <input
                    aria-label="昵称"
                    placeholder="请输入游客昵称"
                    maxLength={16}
                    value={guestNickname}
                    onChange={(event) => setGuestNickname(event.target.value)}
                  />
                </div>
              </label>

              <AvatarPicker
                value={guestAvatar}
                allowRandom
                showPreview
                compact
                label="选择头像（8 选 1，不选随机分配）"
                onChange={setGuestAvatar}
              />

              {error ? (
                <p className="df-alert df-inline-alert" role="alert">
                  {error}
                </p>
              ) : null}

              <button type="submit" className="df-btn df-btn-primary">
                <UserCheck size={16} aria-hidden="true" />
                进入大厅
              </button>
            </form>
          ) : null}

          {mode === 'register' ? (
            <form
              className="df-entry-form df-register-form"
              onSubmit={(event) => {
                event.preventDefault()
                void handleRegister()
              }}
            >
              <div className="df-entry-subhead">
                <button type="button" className="df-back-link" onClick={() => switchMode('menu')}>
                  <ArrowLeft size={15} aria-hidden="true" />
                  返回
                </button>
                <h2>注册账号</h2>
              </div>

              <AvatarPicker
                value={regAvatar}
                allowUpload
                allowRandom
                showPreview
                compact
                disabled={submitting}
                label="头像（上传 ≤2MB 或 8 选 1）"
                onUploadError={setError}
                onChange={(next) => {
                  setError('')
                  setRegAvatar(next)
                }}
              />

              <div className="df-form-two-col">
                <label className="df-field-group">
                  <span>昵称</span>
                  <div className="df-input-wrap">
                    <User size={15} className="df-input-icon" aria-hidden="true" />
                    <input
                      aria-label="昵称"
                      placeholder="1-16 个字符"
                      maxLength={16}
                      value={regNickname}
                      onChange={(event) => setRegNickname(event.target.value)}
                    />
                  </div>
                </label>

                <label className="df-field-group">
                  <span>账号</span>
                  <div className="df-input-wrap">
                    <User size={15} className="df-input-icon" aria-hidden="true" />
                    <input
                      aria-label="账号"
                      placeholder="3-20 位字母/数字"
                      autoComplete="username"
                      maxLength={20}
                      value={regUsername}
                      onChange={(event) => setRegUsername(event.target.value)}
                    />
                  </div>
                </label>
              </div>

              <div className="df-form-two-col">
                <label className="df-field-group">
                  <span>密码</span>
                  <div className="df-input-wrap">
                    <KeyRound size={15} className="df-input-icon" aria-hidden="true" />
                    <input
                      aria-label="密码"
                      type="password"
                      placeholder="至少 6 位"
                      autoComplete="new-password"
                      maxLength={64}
                      value={regPassword}
                      onChange={(event) => setRegPassword(event.target.value)}
                    />
                  </div>
                </label>

                <label className="df-field-group">
                  <span>确认密码</span>
                  <div className="df-input-wrap">
                    <KeyRound size={15} className="df-input-icon" aria-hidden="true" />
                    <input
                      aria-label="确认密码"
                      type="password"
                      placeholder="再次输入密码"
                      autoComplete="new-password"
                      maxLength={64}
                      value={regConfirmPassword}
                      onChange={(event) => setRegConfirmPassword(event.target.value)}
                    />
                  </div>
                </label>
              </div>

              {error ? (
                <p className="df-alert df-inline-alert" role="alert">
                  {error}
                </p>
              ) : null}

              <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
                <UserPlus size={16} aria-hidden="true" />
                {submitting ? '注册中…' : '注册并进入大厅'}
              </button>
            </form>
          ) : null}
        </div>
      </section>

      <DownloadModal open={downloadOpen} onClose={() => setDownloadOpen(false)} />
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </main>
  )
}

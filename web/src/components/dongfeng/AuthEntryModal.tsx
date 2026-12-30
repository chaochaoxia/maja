import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { KeyRound, LogIn, User, UserCheck, UserPlus, X } from 'lucide-react'
import { writeAuthSession, writeGuestIdentity } from '../../app/auth-context'
import * as api from '../../lib/api'
import { AvatarPicker } from './AvatarPicker'
import { pickRandomPresetAvatar } from './avatars'

export type AuthModalMode = 'login' | 'guest' | 'register'

type Props = {
  mode: AuthModalMode | null
  onChangeMode: (next: AuthModalMode) => void
  onClose: () => void
}

const MODAL_META: Record<AuthModalMode, { title: string }> = {
  login: { title: '玩家登录' },
  guest: { title: '游客进入' },
  register: { title: '注册账号' },
}

export function AuthEntryModal({ mode, onChangeMode, onClose }: Props) {
  const navigate = useNavigate()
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
  const [regUsernameCheck, setRegUsernameCheck] = useState<{
    status: 'idle' | 'checking' | 'ok' | 'taken'
    message: string
  }>({ status: 'idle', message: '' })
  const [regNickname, setRegNickname] = useState('')
  const [regPassword, setRegPassword] = useState('')
  const [regConfirmPassword, setRegConfirmPassword] = useState('')
  const [regAvatar, setRegAvatar] = useState('')

  useEffect(() => {
    if (mode !== 'register') {
      setRegUsernameCheck({ status: 'idle', message: '' })
      return
    }
    const trimmed = regUsername.trim()
    if (!trimmed) {
      setRegUsernameCheck({ status: 'idle', message: '' })
      return
    }
    if (!/^[a-zA-Z0-9_]{3,20}$/.test(trimmed)) {
      setRegUsernameCheck({ status: 'taken', message: '需 3–20 位字母、数字或下划线' })
      return
    }
    if (typeof api.checkUsernameAvailability !== 'function') {
      return
    }
    let cancelled = false
    setRegUsernameCheck({ status: 'checking', message: '检测中…' })
    const timer = window.setTimeout(() => {
      void api
        .checkUsernameAvailability(trimmed)
        .then((res) => {
          if (!cancelled) {
            setRegUsernameCheck({
              status: res.available ? 'ok' : 'taken',
              message: res.message,
            })
          }
        })
        .catch(() => {
          if (!cancelled) {
            setRegUsernameCheck({ status: 'idle', message: '' })
          }
        })
    }, 360)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [mode, regUsername])

  useEffect(() => {
    setError('')
    if (mode === null) {
      setLoginPassword('')
      setRegPassword('')
      setRegConfirmPassword('')
    }
  }, [mode])

  useEffect(() => {
    if (!mode) {
      return
    }
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !submitting) {
        onClose()
      }
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [mode, onClose, submitting])

  if (!mode) {
    return null
  }

  const meta = MODAL_META[mode]
  const isWide = mode === 'guest' || mode === 'register'

  const handleClose = () => {
    if (submitting) {
      return
    }
    onClose()
  }

  const handleGuestEnter = () => {
    const trimmed = guestNickname.trim()
    if (!trimmed) {
      setError('请填写昵称')
      return
    }
    const chosenAvatar = guestAvatar || pickRandomPresetAvatar()
    writeGuestIdentity({ nickname: trimmed, avatar: chosenAvatar })
    onClose()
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
      onClose()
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
      onClose()
      navigate('/lobby')
    } catch (err) {
      setError(err instanceof Error ? err.message : '注册失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div
      className="df-modal-backdrop df-auth-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label={meta.title}
      onClick={handleClose}
    >
      <div
        className={`df-modal-panel df-auth-modal${isWide ? ' is-wide' : ''}`}
        onClick={(event) => event.stopPropagation()}
      >
        <header className="df-modal-header df-auth-modal-header">
          <div className="df-auth-modal-title">
            <span className="df-auth-modal-icon" aria-hidden="true">
              {mode === 'login' ? <LogIn size={16} /> : mode === 'guest' ? <UserCheck size={16} /> : <UserPlus size={16} />}
            </span>
            <div>
              <h2>{meta.title}</h2>
            </div>
          </div>
          <button type="button" className="df-icon-close" aria-label="关闭弹窗" onClick={handleClose}>
            <X size={18} />
          </button>
        </header>

        {mode === 'login' ? (
          <form
            className="df-entry-form df-auth-modal-form"
            onSubmit={(event) => {
              event.preventDefault()
              void handleLogin()
            }}
          >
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

            <div className="df-auth-modal-switch">
              <span>还没有账号？</span>
              <button type="button" className="df-auth-switch-btn" onClick={() => onChangeMode('register')}>
                去注册
              </button>
              <span className="df-auth-switch-sep" aria-hidden="true">·</span>
              <button type="button" className="df-auth-switch-btn" onClick={() => onChangeMode('guest')}>
                先游客试玩
              </button>
            </div>
          </form>
        ) : null}

        {mode === 'guest' ? (
          <form
            className="df-entry-form df-auth-modal-form"
            onSubmit={(event) => {
              event.preventDefault()
              handleGuestEnter()
            }}
          >
            <div className="df-auth-modal-grid">
              <div className="df-auth-modal-avatar-col">
                <AvatarPicker
                  value={guestAvatar}
                  allowRandom
                  showPreview
                  compact
                  label="头像"
                  onChange={setGuestAvatar}
                />
              </div>

              <div className="df-auth-modal-fields">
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

                {error ? (
                  <p className="df-alert df-inline-alert" role="alert">
                    {error}
                  </p>
                ) : null}

                <button type="submit" className="df-btn df-btn-primary">
                  <UserCheck size={16} aria-hidden="true" />
                  进入大厅
                </button>

                <div className="df-auth-modal-switch">
                  <span>想保存等级与自定义头像？</span>
                  <button type="button" className="df-auth-switch-btn" onClick={() => onChangeMode('register')}>
                    去注册
                  </button>
                </div>
              </div>
            </div>
          </form>
        ) : null}

        {mode === 'register' ? (
          <form
            className="df-entry-form df-register-form df-auth-modal-form"
            onSubmit={(event) => {
              event.preventDefault()
              void handleRegister()
            }}
          >
            <div className="df-auth-modal-grid">
              <div className="df-auth-modal-avatar-col">
                <AvatarPicker
                  value={regAvatar}
                  allowUpload
                  allowRandom
                  showPreview
                  compact
                  disabled={submitting}
                  label="头像"
                  onUploadError={setError}
                  onChange={(next) => {
                    setError('')
                    setRegAvatar(next)
                  }}
                />
              </div>

              <div className="df-auth-modal-fields">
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
                    {regUsernameCheck.status !== 'idle' ? (
                      <small
                        className={`df-username-check-hint is-${regUsernameCheck.status}`}
                        role="status"
                      >
                        {regUsernameCheck.status === 'ok'
                          ? `✓ ${regUsernameCheck.message}`
                          : regUsernameCheck.status === 'taken'
                            ? `✕ ${regUsernameCheck.message}`
                            : regUsernameCheck.message}
                      </small>
                    ) : null}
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

                <div className="df-auth-modal-switch">
                  <span>已有账号？</span>
                  <button type="button" className="df-auth-switch-btn" onClick={() => onChangeMode('login')}>
                    去登录
                  </button>
                </div>
              </div>
            </div>
          </form>
        ) : null}
      </div>
    </div>
  )
}

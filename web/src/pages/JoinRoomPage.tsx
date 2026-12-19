import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Award, DoorOpen, Download, LogOut, Palette, Plus, Sparkles, UserCog, Users } from 'lucide-react'
import {
  clearAuthSession,
  clearGuestIdentity,
  readAuthToken,
  readAuthUser,
  readGuestIdentity,
  updateStoredAuthUser,
} from '../app/auth-context'
import { writeSession } from '../app/session-context'
import { avatarImageSrc } from '../components/dongfeng/avatars'
import { LevelBadge } from '../components/dongfeng/LevelBadge'
import { levelClassName } from '../components/dongfeng/levels'
import { DownloadModal, shouldShowDownloadEntry } from '../components/dongfeng/DownloadModal'
import { ProfileModal } from '../components/dongfeng/ProfileModal'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import { Face } from '../components/dongfeng/tiles'
import * as api from '../lib/api'
import type { GuestIdentity, RuleSet, UserProfile } from '../types/protocol'
import '../styles/dongfeng.css'

const rounds = [4, 8, 16]
const ruleSets: Array<{ id: RuleSet; title: string; desc: string }> = [
  { id: 'classic', title: '经典东风', desc: '136 张 · 碰杠点炮 · 翻码大番' },
  { id: 'hongzhong', title: '红中百变', desc: '112 张 · 红中万能 · 仅自摸扎8码' },
]
const HERO_TILES = ['1万', '中', '东', '发', '1筒']

export function JoinRoomPage() {
  const navigate = useNavigate()
  const [authUser, setAuthUser] = useState<UserProfile | null>(() => readAuthUser())
  const [guest, setGuest] = useState<GuestIdentity | null>(() => readGuestIdentity())
  const [roomCode, setRoomCode] = useState('')
  const [totalRounds, setTotalRounds] = useState(8)
  const [ruleSet, setRuleSet] = useState<RuleSet>('classic')
  const [joinOpen, setJoinOpen] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [downloadOpen, setDownloadOpen] = useState(false)
  const showDownload = shouldShowDownloadEntry()
  const [profileOpen, setProfileOpen] = useState(false)
  const [profileTab, setProfileTab] = useState<'profile' | 'password' | 'levels'>('profile')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const normalizedRoomCode = useMemo(() => roomCode.trim(), [roomCode])
  const activeNickname = authUser?.nickname ?? guest?.nickname ?? ''
  const activeAvatar = authUser?.avatar ?? guest?.avatar ?? ''
  const activeAvatarSrc = avatarImageSrc(activeAvatar)

  useEffect(() => {
    const token = readAuthToken()
    if (!token) {
      if (!authUser && !guest) {
        navigate('/', { replace: true })
      }
      return
    }
    let fetchMe: typeof api.fetchCurrentUser | undefined
    try {
      fetchMe = api.fetchCurrentUser
    } catch {
      fetchMe = undefined
    }
    if (typeof fetchMe !== 'function') {
      return
    }
    let disposed = false
    fetchMe()
      .then((fresh) => {
        if (!disposed) {
          updateStoredAuthUser(fresh)
          setAuthUser(fresh)
        }
      })
      .catch(() => {
        if (!disposed && !readAuthUser()) {
          clearAuthSession()
          setAuthUser(null)
          navigate('/', { replace: true })
        }
      })
    return () => {
      disposed = true
    }
  }, [authUser, guest, navigate])

  const handleLogoutOrSwitch = async () => {
    if (authUser) {
      try {
        if (typeof api.logoutAccount === 'function') {
          await api.logoutAccount()
        }
      } catch {
        // ignore logout network errors
      }
      clearAuthSession()
      setAuthUser(null)
    } else {
      clearGuestIdentity()
      setGuest(null)
    }
    navigate('/')
  }

  const handleJoin = async () => {
    if (!activeNickname) {
      navigate('/')
      return
    }
    if (!/^\d{6}$/.test(normalizedRoomCode)) {
      setError('请输入 6 位房号')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload = activeAvatar
        ? { roomCode: normalizedRoomCode, nickname: activeNickname, avatar: activeAvatar }
        : { roomCode: normalizedRoomCode, nickname: activeNickname }
      const result = await api.joinRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加入房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleSolo = async () => {
    if (!activeNickname) {
      navigate('/')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet } = {
        nickname: activeNickname,
        totalRounds,
      }
      if (activeAvatar) {
        payload.avatar = activeAvatar
      }
      if (ruleSet !== 'classic') {
        payload.ruleSet = ruleSet
      }
      const result = await api.createSoloMatch(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/table`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '单人游玩失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleCreate = async () => {
    if (!activeNickname) {
      navigate('/')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet } = {
        nickname: activeNickname,
        totalRounds,
      }
      if (activeAvatar) {
        payload.avatar = activeAvatar
      }
      if (ruleSet !== 'classic') {
        payload.ruleSet = ruleSet
      }
      const result = await api.createRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`, {
        state: {
          createdRoom: true,
          totalRounds,
          nickname: activeNickname,
        },
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const codeDigits = Array.from({ length: 6 }, (_, index) => roomCode[index] ?? '')
  const expSpan = authUser ? Math.max(1, authUser.nextLevelExp - authUser.currentLevelExp) : 1
  const expPct = authUser
    ? authUser.maxLevel
      ? 100
      : Math.min(100, Math.max(0, Math.round(((authUser.exp - authUser.currentLevelExp) / expSpan) * 100)))
    : 0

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
          {authUser ? (
            <>
              <button
                type="button"
                className="df-nav-btn df-nav-profile-btn"
                onClick={() => {
                  setProfileTab('profile')
                  setProfileOpen(true)
                }}
              >
                <UserCog size={15} />
                <span>个人信息</span>
              </button>
              <button
                type="button"
                className="df-nav-btn"
                onClick={() => {
                  setProfileTab('levels')
                  setProfileOpen(true)
                }}
              >
                <Award size={15} />
                <span>等级图鉴</span>
              </button>
            </>
          ) : null}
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

      <section className="df-lobby-layout" aria-label="塞狗红中">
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
            <p className="df-hero-desc">经典东风与红中百变双玩法 · 2–4 人自由选座 · 牌桌实时互动聊天</p>
            <div className="df-hero-badges">
              <span>
                <Users size={13} />
                2–4 人自由选座
              </span>
              <span>
                <Sparkles size={13} />
                只碰杠不吃 · 听牌实时提醒
              </span>
            </div>
          </div>
        </div>

        <form
          className="df-glass-card df-lobby-card"
          onSubmit={(event) => {
            event.preventDefault()
            void handleCreate()
          }}
        >
          <div
            className={`df-identity-card ${authUser ? `${levelClassName(authUser.level)} is-clickable` : 'is-guest'}`}
            onClick={() => {
              if (authUser) {
                setProfileTab('profile')
                setProfileOpen(true)
              }
            }}
          >
            <span className={`df-identity-avatar ${authUser ? levelClassName(authUser.level) : ''}`}>
              {activeAvatarSrc ? (
                <img src={activeAvatarSrc} alt={activeNickname} draggable={false} />
              ) : (
                <b>{activeNickname.slice(0, 1) || '雀'}</b>
              )}
            </span>

            <div className="df-identity-meta">
              <div className="df-identity-title-row">
                <strong>{activeNickname || '未登录'}</strong>
                {authUser ? (
                  <LevelBadge level={authUser.level} title={authUser.title} showTitle size="sm" />
                ) : (
                  <span className="df-guest-chip">游客</span>
                )}
              </div>
              {authUser ? (
                <div className="df-exp-bar-wrap">
                  <div className="df-exp-bar">
                    <span style={{ width: `${expPct}%` }} />
                  </div>
                  <em>{authUser.maxLevel ? `满级 · ${authUser.exp} EXP` : `${authUser.exp}/${authUser.nextLevelExp} EXP`}</em>
                </div>
              ) : (
                <small className="df-guest-note">游客模式不累计经验，登录账号可自定义头像并升级</small>
              )}
            </div>

            <div className="df-identity-actions" onClick={(event) => event.stopPropagation()}>
              {authUser ? (
                <button
                  type="button"
                  className="df-mini-icon-btn"
                  aria-label="编辑资料"
                  onClick={() => {
                    setProfileTab('profile')
                    setProfileOpen(true)
                  }}
                >
                  <UserCog size={14} aria-hidden="true" />
                  <span>资料</span>
                </button>
              ) : null}
              <button
                type="button"
                className="df-mini-icon-btn"
                aria-label={authUser ? '退出登录' : '切换身份'}
                onClick={() => void handleLogoutOrSwitch()}
              >
                <LogOut size={14} aria-hidden="true" />
                <span>{authUser ? '退出' : '切换'}</span>
              </button>
            </div>
          </div>

          <fieldset className="df-rule-selector">
            <legend>玩法模式</legend>
            <div className="df-rule-pills">
              {ruleSets.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  className={ruleSet === item.id ? 'is-selected' : undefined}
                  aria-pressed={ruleSet === item.id}
                  onClick={() => setRuleSet(item.id)}
                >
                  <strong>{item.title}</strong>
                  <small>{item.desc}</small>
                </button>
              ))}
            </div>
          </fieldset>

          <fieldset className="df-round-selector">
            <legend>总局数</legend>
            <div className="df-round-pills">
              {rounds.map((count) => (
                <button
                  key={count}
                  type="button"
                  className={totalRounds === count ? 'is-selected' : undefined}
                  aria-pressed={totalRounds === count}
                  onClick={() => setTotalRounds(count)}
                >
                  <strong>{count} 局</strong>
                  <small>{count === 4 ? '快局' : count === 8 ? '经典' : '畅玩'}</small>
                </button>
              ))}
            </div>
          </fieldset>

          {!joinOpen && error ? (
            <p className="df-alert df-inline-alert" role="alert">
              {error}
            </p>
          ) : null}

          <div className="df-lobby-actions">
            <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
              <Plus size={17} aria-hidden="true" />
              创建房间
            </button>
            <div className="df-lobby-actions-row">
              <button
                type="button"
                className="df-btn df-btn-secondary"
                disabled={submitting}
                onClick={() => {
                  setError('')
                  setJoinOpen(true)
                }}
              >
                <DoorOpen size={16} aria-hidden="true" />
                加入房间
              </button>
              <button type="button" className="df-btn df-btn-ghost" disabled={submitting} onClick={() => void handleSolo()}>
                <Sparkles size={15} aria-hidden="true" />
                单人游玩
              </button>
            </div>
          </div>
        </form>
      </section>

      {joinOpen ? (
        <div
          className="df-modal-backdrop"
          onClick={() => {
            setJoinOpen(false)
            setError('')
          }}
        >
          <form
            className="df-modal-panel df-join-modal"
            onClick={(event) => event.stopPropagation()}
            onSubmit={(event) => {
              event.preventDefault()
              void handleJoin()
            }}
          >
            <div className="df-card-heading">
              <h2>加入房间</h2>
              <p>输入 6 位数字房号，使用当前身份直接入座</p>
            </div>

            <label className="df-field-group df-code-field">
              <span>房号</span>
              <div className="df-code-box-wrap">
                <input
                  aria-label="房号"
                  className="df-code-hidden-input"
                  inputMode="numeric"
                  maxLength={6}
                  autoFocus
                  placeholder="6 位房号"
                  value={roomCode}
                  onChange={(event) => setRoomCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
                />
                <div className="df-code-slots" aria-hidden="true">
                  {codeDigits.map((digit, index) => (
                    <span
                      key={index}
                      className={[
                        'df-code-slot',
                        digit ? 'is-filled' : '',
                        index === roomCode.length ? 'is-caret' : '',
                      ]
                        .filter(Boolean)
                        .join(' ')}
                    >
                      {digit}
                    </span>
                  ))}
                </div>
              </div>
            </label>

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}

            <div className="df-modal-actions">
              <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
                加入
              </button>
              <button
                type="button"
                className="df-btn df-btn-ghost"
                onClick={() => {
                  setJoinOpen(false)
                  setError('')
                }}
              >
                取消
              </button>
            </div>
          </form>
        </div>
      ) : null}

      {authUser ? (
        <ProfileModal
          open={profileOpen}
          user={authUser}
          initialTab={profileTab}
          onClose={() => setProfileOpen(false)}
          onUpdated={(updated) => {
            updateStoredAuthUser(updated)
            setAuthUser(updated)
          }}
        />
      ) : null}

      <DownloadModal open={downloadOpen} onClose={() => setDownloadOpen(false)} />
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </main>
  )
}

import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Award, DoorOpen, Download, Globe, Lock, LogOut, Palette, Plus, RefreshCw, RotateCcw, Search, Shield, Sparkles, UserCog, X } from 'lucide-react'
import {
  clearAuthSession,
  clearGuestIdentity,
  readAuthToken,
  readAuthUser,
  readGuestIdentity,
  updateStoredAuthUser,
} from '../app/auth-context'
import { clearSession, readSession, writeSession } from '../app/session-context'
import { avatarImageSrc } from '../components/dongfeng/avatars'
import { LevelBadge } from '../components/dongfeng/LevelBadge'
import { levelClassName } from '../components/dongfeng/levels'
import { DownloadModal, shouldShowDownloadEntry } from '../components/dongfeng/DownloadModal'
import { ProfileModal } from '../components/dongfeng/ProfileModal'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import * as api from '../lib/api'
import type { ActiveRoomInfo, GuestIdentity, OnlineRoomItem, RoomRuleConfig, RuleSet, UserProfile } from '../types/protocol'
import '../styles/dongfeng.css'

const rounds = [4, 8, 16]
const actingTimeouts: Array<{ value: 15 | 30 | 60; label: string }> = [
  { value: 15, label: '15秒' },
  { value: 30, label: '30秒' },
  { value: 60, label: '60秒' },
]
const maxMultipliers: Array<{ value: 0 | 8 | 16; label: string }> = [
  { value: 0, label: '不封顶' },
  { value: 8, label: '8倍' },
  { value: 16, label: '16倍' },
]
const classicBirds: Array<{ value: 0 | 4 | 6 | 8; label: string }> = [
  { value: 0, label: '翻1码' },
  { value: 4, label: '扎4码' },
  { value: 6, label: '扎6码' },
  { value: 8, label: '扎8码' },
]
const hongzhongBirds: Array<{ value: 4 | 6 | 8; label: string }> = [
  { value: 4, label: '4码' },
  { value: 6, label: '6码' },
  { value: 8, label: '8码' },
]
const ruleSets: Array<{ id: RuleSet; title: string; desc: string }> = [
  { id: 'classic', title: '经典东风', desc: '136 张 · 碰杠点炮 · 翻码大番' },
  { id: 'hongzhong', title: '红中百变', desc: '112 张 · 红中万能 · 仅自摸扎码' },
]

export function JoinRoomPage() {
  const navigate = useNavigate()
  const [authUser, setAuthUser] = useState<UserProfile | null>(() => readAuthUser())
  const [guest, setGuest] = useState<GuestIdentity | null>(() => readGuestIdentity())
  const [roomCode, setRoomCode] = useState('')
  const [joinPassword, setJoinPassword] = useState('')
  const [createPassword, setCreatePassword] = useState('')
  const [totalRounds, setTotalRounds] = useState(8)
  const [ruleSet, setRuleSet] = useState<RuleSet>('classic')
  const [actingTimeoutSeconds, setActingTimeoutSeconds] = useState<15 | 30 | 60>(30)
  const [maxMultiplier, setMaxMultiplier] = useState<0 | 8 | 16>(0)
  const [disableFollowDealer, setDisableFollowDealer] = useState(false)
  const [classicBirdCount, setClassicBirdCount] = useState<0 | 4 | 6 | 8>(0)
  const [hongzhongBirdCount, setHongzhongBirdCount] = useState<4 | 6 | 8>(8)
  const [disableNoWildcardDouble, setDisableNoWildcardDouble] = useState(false)
  const [createOpen, setCreateOpen] = useState(false)
  const [joinOpen, setJoinOpen] = useState(false)
  const [browseOpen, setBrowseOpen] = useState(false)
  const [browseQuery, setBrowseQuery] = useState('')
  const [browseRuleFilter, setBrowseRuleFilter] = useState<RuleSet | ''>('')
  const [onlineRooms, setOnlineRooms] = useState<OnlineRoomItem[]>([])
  const [browseLoading, setBrowseLoading] = useState(false)
  const [browseError, setBrowseError] = useState('')
  const [passwordTargetRoom, setPasswordTargetRoom] = useState<string | null>(null)
  const [browseJoinPassword, setBrowseJoinPassword] = useState('')
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [downloadOpen, setDownloadOpen] = useState(false)
  const showDownload = shouldShowDownloadEntry()
  const [profileOpen, setProfileOpen] = useState(false)
  const [profileTab, setProfileTab] = useState<'profile' | 'password' | 'levels'>('profile')
  const [activeRoom, setActiveRoom] = useState<ActiveRoomInfo | null>(null)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const normalizedRoomCode = useMemo(() => roomCode.trim(), [roomCode])
  const activeNickname = authUser?.nickname ?? guest?.nickname ?? ''
  const activeAvatar = authUser?.avatar ?? guest?.avatar ?? ''
  const activeAvatarSrc = avatarImageSrc(activeAvatar)

  useEffect(() => {
    const token = readAuthToken()
    if (!token) {
      if (!readAuthUser() && !readGuestIdentity()) {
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
        if (!disposed && fresh) {
          updateStoredAuthUser(fresh)
          setAuthUser(fresh)
        }
      })
      .catch((err: unknown) => {
        const status = (err as { status?: number } | null)?.status
        if (!disposed && (status === 401 || !readAuthUser())) {
          clearAuthSession()
          setAuthUser(null)
          navigate('/', { replace: true })
        }
      })
    return () => {
      disposed = true
    }
  }, [navigate])

  useEffect(() => {
    const token = readAuthToken()
    const savedSession = readSession()
    if (!token && !savedSession) {
      setActiveRoom(null)
      return
    }
    const fetchActive = typeof api.fetchActiveRoom === 'function' ? api.fetchActiveRoom : undefined
    if (!fetchActive) {
      return
    }
    let disposed = false
    fetchActive(
      savedSession ? { roomCode: savedSession.roomCode, playerToken: savedSession.playerToken } : undefined,
    )
      .then((info) => {
        if (disposed) {
          return
        }
        if (info && (info.status === 'playing' || info.status === 'waiting')) {
          setActiveRoom(info)
        } else {
          setActiveRoom(null)
          if (savedSession) {
            clearSession()
          }
        }
      })
      .catch(() => {
        // ignore transient network errors on lobby probe
      })
    return () => {
      disposed = true
    }
  }, [authUser?.userId, guest?.nickname])

  const handleReconnectActiveRoom = () => {
    if (!activeRoom) {
      return
    }
    writeSession({
      roomCode: activeRoom.roomCode,
      playerId: activeRoom.playerId,
      playerToken: activeRoom.playerToken,
    })
    navigate(activeRoom.status === 'playing' ? `/room/${activeRoom.roomCode}/table` : `/room/${activeRoom.roomCode}/waiting`)
  }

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
    clearSession()
    setProfileOpen(false)
    navigate('/')
  }

  const loadOnlineRooms = useCallback(async (q: string, filter: RuleSet | '') => {
    if (typeof api.listOnlineRooms !== 'function') {
      return
    }
    setBrowseLoading(true)
    setBrowseError('')
    try {
      const list = await api.listOnlineRooms({ q, ruleSet: filter })
      setOnlineRooms(list)
    } catch (err) {
      setBrowseError(err instanceof Error ? err.message : '加载在线房间失败')
    } finally {
      setBrowseLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!browseOpen) {
      return
    }
    void loadOnlineRooms(browseQuery, browseRuleFilter)
  }, [browseOpen, browseQuery, browseRuleFilter, loadOnlineRooms])

  const handleJoinOnlineRoom = async (room: OnlineRoomItem, password = '') => {
    if (!activeNickname) {
      navigate('/')
      return
    }
    if (room.hasPassword && !password.trim()) {
      setPasswordTargetRoom(room.roomCode)
      setBrowseJoinPassword('')
      setBrowseError('')
      return
    }
    setBrowseError('')
    setSubmitting(true)
    try {
      const payload: { roomCode: string; nickname: string; avatar?: string; password?: string } = {
        roomCode: room.joinCode || room.roomCode,
        nickname: activeNickname,
      }
      if (activeAvatar) {
        payload.avatar = activeAvatar
      }
      if (password.trim()) {
        payload.password = password.trim()
      }
      const result = await api.joinRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`)
    } catch (err) {
      setBrowseError(err instanceof Error ? err.message : '加入房间失败')
    } finally {
      setSubmitting(false)
    }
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
      const payload: { roomCode: string; nickname: string; avatar?: string; password?: string } = activeAvatar
        ? { roomCode: normalizedRoomCode, nickname: activeNickname, avatar: activeAvatar }
        : { roomCode: normalizedRoomCode, nickname: activeNickname }
      if (joinPassword.trim()) {
        payload.password = joinPassword.trim()
      }
      const result = await api.joinRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加入房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const buildCustomRuleConfig = (): RoomRuleConfig | undefined => {
    const cfg: RoomRuleConfig = {}
    if (actingTimeoutSeconds !== 30) {
      cfg.actingTimeoutSeconds = actingTimeoutSeconds
    }
    if (ruleSet === 'classic') {
      if (maxMultiplier !== 0) {
        cfg.maxMultiplier = maxMultiplier
      }
      if (disableFollowDealer) {
        cfg.disableFollowDealer = true
      }
      if (classicBirdCount !== 0) {
        cfg.classicBirdCount = classicBirdCount
      }
    } else {
      if (hongzhongBirdCount !== 8) {
        cfg.hongzhongBirdCount = hongzhongBirdCount
      }
      if (disableNoWildcardDouble) {
        cfg.disableNoWildcardDouble = true
      }
    }
    return Object.keys(cfg).length > 0 ? cfg : undefined
  }

  const handleSolo = async () => {
    if (!activeNickname) {
      navigate('/')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const ruleConfig = buildCustomRuleConfig()
      const payload: {
        nickname: string
        totalRounds: number
        avatar?: string
        ruleSet?: RuleSet
        ruleConfig?: RoomRuleConfig
      } = {
        nickname: activeNickname,
        totalRounds,
      }
      if (activeAvatar) {
        payload.avatar = activeAvatar
      }
      if (ruleSet !== 'classic') {
        payload.ruleSet = ruleSet
      }
      if (ruleConfig) {
        payload.ruleConfig = ruleConfig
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
      const ruleConfig = buildCustomRuleConfig()
      const payload: {
        nickname: string
        totalRounds: number
        avatar?: string
        ruleSet?: RuleSet
        ruleConfig?: RoomRuleConfig
        password?: string
      } = {
        nickname: activeNickname,
        totalRounds,
      }
      if (activeAvatar) {
        payload.avatar = activeAvatar
      }
      if (ruleSet !== 'classic') {
        payload.ruleSet = ruleSet
      }
      if (ruleConfig) {
        payload.ruleConfig = ruleConfig
      }
      if (createPassword.trim()) {
        payload.password = createPassword.trim()
      }
      const result = await api.createRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      setCreateOpen(false)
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
    <main className="df-stage df-stage-shell df-lobby-page-stage">
      <div className="df-shell-bg" aria-hidden="true" />

      <header className="df-shell-nav">
        <div className="df-nav-left">
          <div className="df-brand-pill">
            <span className="df-brand-seal">
              <img src="/brand-icon.png" alt="塞狗红中" draggable={false} />
            </span>
            <div className="df-brand-copy">
              <strong>MAJA · 塞狗红中</strong>
              <small>私人麻将在线对战</small>
            </div>
          </div>
          {authUser?.role === 'admin' ? (
            <button
              type="button"
              className="df-nav-btn df-nav-admin-btn"
              onClick={() => navigate('/admin')}
            >
              <Shield size={15} />
              <span>管理后台</span>
            </button>
          ) : null}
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

      <section className="df-lobby-layout df-lobby-page-layout" aria-label="塞狗红中">
        <div className="df-lobby-hero">
          <div className="df-hero-copy">
            <span className="df-eyebrow-tag">SGMAJA · SAIGOU HONGZHONG</span>
            <h1>塞狗红中</h1>
            <p className="df-hero-desc">经典东风 · 红中百变</p>
          </div>
        </div>

        <div className="df-glass-card df-lobby-card">
          {activeRoom ? (
            <div className="df-reconnect-banner" role="region" aria-label="未结束牌局重连提醒">
              <div className="df-reconnect-banner-copy">
                <div className="df-reconnect-banner-title">
                  <span className="df-reconnect-dot" aria-hidden="true" />
                  <strong>检测到未结束牌局</strong>
                  <span className="df-reconnect-tag">
                    {activeRoom.status === 'playing' ? '对局进行中' : '候场等待中'}
                  </span>
                </div>
                <p className="df-reconnect-banner-meta">
                  房号 <b>{activeRoom.joinCode || activeRoom.roomCode}</b>
                  {' · '}
                  {activeRoom.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
                  {' · '}
                  {activeRoom.status === 'playing'
                    ? `第 ${Math.max(1, activeRoom.currentRound)}/${activeRoom.totalRounds} 局`
                    : `${activeRoom.seatCount}/4 人已入座`}
                </p>
              </div>
              <div className="df-reconnect-banner-actions">
                <button
                  type="button"
                  className="df-btn df-btn-primary df-reconnect-btn"
                  onClick={handleReconnectActiveRoom}
                >
                  <RotateCcw size={14} aria-hidden="true" />
                  一键重连
                </button>
                <button
                  type="button"
                  className="df-reconnect-dismiss"
                  aria-label="暂时收起"
                  title="暂时收起"
                  onClick={() => setActiveRoom(null)}
                >
                  <X size={14} aria-hidden="true" />
                </button>
              </div>
            </div>
          ) : null}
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
                <small className="df-guest-note">游客模式 · 不计经验</small>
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
                className="df-mini-icon-btn df-mini-logout-btn"
                aria-label={authUser ? '退出登录' : '切换身份'}
                onClick={() => void handleLogoutOrSwitch()}
              >
                <LogOut size={14} aria-hidden="true" />
                <span>{authUser ? '退出登录' : '切换身份'}</span>
              </button>
            </div>
          </div>

          {!joinOpen && !createOpen && error ? (
            <p className="df-alert df-inline-alert" role="alert">
              {error}
            </p>
          ) : null}

          <div className="df-lobby-actions">
            <button
              type="button"
              className="df-btn df-btn-primary"
              disabled={submitting}
              onClick={() => {
                setError('')
                setCreateOpen(true)
              }}
            >
              <Plus size={17} aria-hidden="true" />
              创建房间
            </button>
            <div className="df-lobby-actions-row df-lobby-actions-triple">
              <button
                type="button"
                className="df-btn df-btn-secondary"
                disabled={submitting}
                onClick={() => {
                  setBrowseError('')
                  setPasswordTargetRoom(null)
                  setBrowseJoinPassword('')
                  setBrowseOpen(true)
                }}
              >
                <Search size={15} aria-hidden="true" />
                在线房间
              </button>
              <button
                type="button"
                className="df-btn df-btn-secondary"
                disabled={submitting}
                onClick={() => {
                  setError('')
                  setJoinPassword('')
                  setJoinOpen(true)
                }}
              >
                <DoorOpen size={15} aria-hidden="true" />
                加入房间
              </button>
              <button type="button" className="df-btn df-btn-ghost" disabled={submitting} onClick={() => void handleSolo()}>
                <Sparkles size={15} aria-hidden="true" />
                单人游玩
              </button>
            </div>
          </div>
        </div>
      </section>

      {createOpen ? (
        <div
          className="df-modal-backdrop"
          onClick={() => {
            if (!submitting) {
              setCreateOpen(false)
              setError('')
            }
          }}
        >
          <form
            className="df-modal-panel df-create-modal"
            role="dialog"
            aria-modal="true"
            aria-label="创建房间"
            onClick={(event) => event.stopPropagation()}
            onSubmit={(event) => {
              event.preventDefault()
              void handleCreate()
            }}
          >
            <header className="df-modal-header">
              <h2>创建房间</h2>
              <button
                type="button"
                className="df-icon-close"
                aria-label="关闭"
                onClick={() => {
                  setCreateOpen(false)
                  setError('')
                }}
              >
                <X size={18} aria-hidden="true" />
              </button>
            </header>

            <div className="df-create-modal-body">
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

            <div className="df-tweak-section" aria-label="规则微调">
              <span className="df-tweak-title">规则微调</span>
              <div className="df-tweak-grid">
                <div className="df-tweak-row">
                  <span className="df-tweak-label">出牌限时</span>
                  <div className="df-tweak-pills" role="group" aria-label="出牌限时">
                    {actingTimeouts.map((opt) => (
                      <button
                        key={opt.value}
                        type="button"
                        className={actingTimeoutSeconds === opt.value ? 'is-selected' : undefined}
                        aria-pressed={actingTimeoutSeconds === opt.value}
                        onClick={() => setActingTimeoutSeconds(opt.value)}
                      >
                        {opt.label}
                      </button>
                    ))}
                  </div>
                </div>

                {ruleSet === 'classic' ? (
                  <>
                    <div className="df-tweak-row">
                      <span className="df-tweak-label">码牌规则</span>
                      <div className="df-tweak-pills" role="group" aria-label="码牌规则">
                        {classicBirds.map((opt) => (
                          <button
                            key={opt.value}
                            type="button"
                            className={classicBirdCount === opt.value ? 'is-selected' : undefined}
                            aria-pressed={classicBirdCount === opt.value}
                            onClick={() => setClassicBirdCount(opt.value)}
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </div>
                    <div className="df-tweak-row">
                      <span className="df-tweak-label">番数封顶</span>
                      <div className="df-tweak-pills" role="group" aria-label="番数封顶">
                        {maxMultipliers.map((opt) => (
                          <button
                            key={opt.value}
                            type="button"
                            className={maxMultiplier === opt.value ? 'is-selected' : undefined}
                            aria-pressed={maxMultiplier === opt.value}
                            onClick={() => setMaxMultiplier(opt.value)}
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </div>
                    <div className="df-tweak-row">
                      <span className="df-tweak-label">首轮跟张</span>
                      <div className="df-tweak-pills" role="group" aria-label="首轮跟张">
                        <button
                          type="button"
                          className={!disableFollowDealer ? 'is-selected' : undefined}
                          aria-pressed={!disableFollowDealer}
                          onClick={() => setDisableFollowDealer(false)}
                        >
                          开启
                        </button>
                        <button
                          type="button"
                          className={disableFollowDealer ? 'is-selected' : undefined}
                          aria-pressed={disableFollowDealer}
                          onClick={() => setDisableFollowDealer(true)}
                        >
                          关闭
                        </button>
                      </div>
                    </div>
                  </>
                ) : (
                  <>
                    <div className="df-tweak-row">
                      <span className="df-tweak-label">扎鸟码数</span>
                      <div className="df-tweak-pills" role="group" aria-label="扎鸟码数">
                        {hongzhongBirds.map((opt) => (
                          <button
                            key={opt.value}
                            type="button"
                            className={hongzhongBirdCount === opt.value ? 'is-selected' : undefined}
                            aria-pressed={hongzhongBirdCount === opt.value}
                            onClick={() => setHongzhongBirdCount(opt.value)}
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </div>
                    <div className="df-tweak-row">
                      <span className="df-tweak-label">无红中翻倍</span>
                      <div className="df-tweak-pills" role="group" aria-label="无红中翻倍">
                        <button
                          type="button"
                          className={!disableNoWildcardDouble ? 'is-selected' : undefined}
                          aria-pressed={!disableNoWildcardDouble}
                          onClick={() => setDisableNoWildcardDouble(false)}
                        >
                          开启
                        </button>
                        <button
                          type="button"
                          className={disableNoWildcardDouble ? 'is-selected' : undefined}
                          aria-pressed={disableNoWildcardDouble}
                          onClick={() => setDisableNoWildcardDouble(true)}
                        >
                          关闭
                        </button>
                      </div>
                    </div>
                  </>
                )}
              </div>
            </div>

            <label className="df-room-password-field">
              <span className="df-room-password-label">
                <Lock size={13} aria-hidden="true" />
                房间密码
              </span>
              <input
                aria-label="创建房间密码"
                type="password"
                maxLength={20}
                autoComplete="off"
                placeholder="选填，留空公开"
                value={createPassword}
                onChange={(event) => setCreatePassword(event.target.value)}
              />
            </label>

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}
            </div>

            <div className="df-modal-actions">
              <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
                <Plus size={16} aria-hidden="true" />
                {submitting ? '创建中…' : '确认创建'}
              </button>
              <button
                type="button"
                className="df-btn df-btn-ghost"
                disabled={submitting}
                onClick={() => {
                  setCreateOpen(false)
                  setError('')
                }}
              >
                取消
              </button>
            </div>
          </form>
        </div>
      ) : null}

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

            <label className="df-field-group">
              <span>房间密码</span>
              <div className="df-input-wrap">
                <Lock size={15} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="加入房间密码"
                  type="password"
                  maxLength={20}
                  autoComplete="off"
                  placeholder="选填"
                  value={joinPassword}
                  onChange={(event) => setJoinPassword(event.target.value)}
                />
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
                  setJoinPassword('')
                  setError('')
                }}
              >
                取消
              </button>
            </div>
          </form>
        </div>
      ) : null}

      {browseOpen ? (
        <div
          className="df-modal-backdrop"
          onClick={() => {
            setBrowseOpen(false)
            setBrowseError('')
            setPasswordTargetRoom(null)
            setBrowseJoinPassword('')
          }}
        >
          <div
            className="df-modal-panel df-browse-modal"
            role="dialog"
            aria-modal="true"
            aria-label="查找在线房间"
            onClick={(event) => event.stopPropagation()}
          >
            <div className="df-browse-header">
              <div className="df-card-heading">
                <h2>在线房间</h2>
              </div>
              <button
                type="button"
                className="df-reconnect-dismiss"
                aria-label="关闭在线房间列表"
                onClick={() => {
                  setBrowseOpen(false)
                  setBrowseError('')
                  setPasswordTargetRoom(null)
                }}
              >
                <X size={15} aria-hidden="true" />
              </button>
            </div>

            <div className="df-browse-toolbar">
              <div className="df-input-wrap df-browse-search">
                <Search size={15} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="搜索在线房间"
                  type="text"
                  placeholder="搜房号或房主"
                  value={browseQuery}
                  onChange={(event) => setBrowseQuery(event.target.value)}
                />
              </div>
              <button
                type="button"
                className="df-btn df-btn-ghost df-browse-refresh"
                disabled={browseLoading}
                onClick={() => void loadOnlineRooms(browseQuery, browseRuleFilter)}
              >
                <RefreshCw size={14} className={browseLoading ? 'df-spin' : undefined} aria-hidden="true" />
                刷新
              </button>
            </div>

            <div className="df-browse-filters" role="group" aria-label="按玩法筛选">
              {[
                { id: '' as const, label: '全部玩法' },
                { id: 'classic' as const, label: '经典东风' },
                { id: 'hongzhong' as const, label: '红中百变' },
              ].map((tab) => (
                <button
                  key={tab.id || 'all'}
                  type="button"
                  className={browseRuleFilter === tab.id ? 'is-active' : undefined}
                  onClick={() => setBrowseRuleFilter(tab.id)}
                >
                  {tab.label}
                </button>
              ))}
            </div>

            {browseError ? (
              <p className="df-alert df-inline-alert" role="alert">
                {browseError}
              </p>
            ) : null}

            <div className="df-browse-list">
              {browseLoading && onlineRooms.length === 0 ? (
                <p className="df-browse-empty">加载中…</p>
              ) : onlineRooms.length === 0 ? (
                <p className="df-browse-empty">暂无候场房间</p>
              ) : (
                onlineRooms.map((item) => {
                  const full = item.seatCount >= item.maxSeats
                  const ownerSrc = avatarImageSrc(item.ownerAvatar)
                  const prompting = passwordTargetRoom === item.roomCode
                  return (
                    <div key={item.roomCode} className={`df-online-room-card${item.hasPassword ? ' is-locked' : ''}`}>
                      <div className="df-online-room-main">
                        <span className="df-online-room-avatar">
                          {ownerSrc ? (
                            <img src={ownerSrc} alt={item.ownerNickname} draggable={false} />
                          ) : (
                            <b>{(item.ownerNickname || '房').slice(0, 1)}</b>
                          )}
                        </span>
                        <div className="df-online-room-info">
                          <div className="df-online-room-top">
                            <strong>房号 {item.joinCode || item.roomCode}</strong>
                            <span className={`df-online-room-badge ${item.ruleSet === 'hongzhong' ? 'is-hz' : ''}`}>
                              {item.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
                            </span>
                            {item.hasPassword ? (
                              <span className="df-online-room-badge is-lock">
                                <Lock size={11} aria-hidden="true" />
                                密码房
                              </span>
                            ) : (
                              <span className="df-online-room-badge is-open">
                                <Globe size={11} aria-hidden="true" />
                                公开
                              </span>
                            )}
                          </div>
                          <p className="df-online-room-sub">
                            房主：{item.ownerNickname || '未知'}
                            {' · '}
                            {item.totalRounds} 局
                            {' · '}
                            {item.seatCount}/{item.maxSeats} 人
                          </p>
                        </div>
                        <button
                          type="button"
                          className="df-btn df-btn-primary df-online-join-btn"
                          disabled={full || submitting}
                          onClick={() => void handleJoinOnlineRoom(item)}
                        >
                          {full ? '已满' : item.hasPassword ? '输入密码' : '加入'}
                        </button>
                      </div>

                      {prompting ? (
                        <form
                          className="df-online-room-pw-bar"
                          onSubmit={(event) => {
                            event.preventDefault()
                            void handleJoinOnlineRoom(item, browseJoinPassword)
                          }}
                        >
                          <input
                            aria-label={`房间 ${item.joinCode || item.roomCode} 密码`}
                            type="password"
                            maxLength={20}
                            autoFocus
                            placeholder="请输入该房间密码"
                            value={browseJoinPassword}
                            onChange={(event) => setBrowseJoinPassword(event.target.value)}
                          />
                          <button
                            type="submit"
                            className="df-btn df-btn-primary df-online-join-btn"
                            disabled={submitting || !browseJoinPassword.trim()}
                          >
                            验证并加入
                          </button>
                          <button
                            type="button"
                            className="df-btn df-btn-ghost df-online-join-btn"
                            onClick={() => {
                              setPasswordTargetRoom(null)
                              setBrowseJoinPassword('')
                              setBrowseError('')
                            }}
                          >
                            取消
                          </button>
                        </form>
                      ) : null}
                    </div>
                  )
                })
              )}
            </div>
          </div>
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
          onLogout={handleLogoutOrSwitch}
        />
      ) : null}

      <DownloadModal open={downloadOpen} onClose={() => setDownloadOpen(false)} />
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </main>
  )
}

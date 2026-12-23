import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Activity,
  ArrowLeft,
  Ban,
  Crown,
  Film,
  KeyRound,
  LayoutDashboard,
  Lock,
  LogOut,
  Play,
  RefreshCw,
  Search,
  Shield,
  Trash2,
  Unlock,
  UserCog,
  Users,
  X,
} from 'lucide-react'
import { readAuthToken, readAuthUser, updateStoredAuthUser } from '../app/auth-context'
import { avatarImageSrc } from '../components/dongfeng/avatars'
import { LevelBadge } from '../components/dongfeng/LevelBadge'
import { ReplayPlayer } from '../components/dongfeng/ReplayPlayer'
import * as api from '../lib/api'
import type {
  AdminOverview,
  AdminReplayRoundInfo,
  AdminRoomItem,
  AdminRoundReplay,
  UserProfile,
} from '../types/protocol'
import '../styles/dongfeng.css'
import '../styles/admin.css'

type AdminTab = 'overview' | 'rooms' | 'users' | 'replays'

function formatUptime(seconds: number): string {
  if (seconds < 60) {
    return `${seconds} 秒`
  }
  const mins = Math.floor(seconds / 60)
  if (mins < 60) {
    return `${mins} 分钟`
  }
  const hours = Math.floor(mins / 60)
  const remMins = mins % 60
  if (hours < 24) {
    return `${hours} 小时 ${remMins} 分`
  }
  const days = Math.floor(hours / 24)
  return `${days} 天 ${hours % 24} 小时`
}

function formatDateTime(iso?: string): string {
  if (!iso) {
    return '-'
  }
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) {
    return '-'
  }
  return d.toLocaleString('zh-CN', { hour12: false, month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

const PAGE_SIZE = 10

export function AdminPage() {
  const navigate = useNavigate()
  const [authUser, setAuthUser] = useState<UserProfile | null>(() => readAuthUser())
  const [checkingAuth, setCheckingAuth] = useState(true)
  const [tab, setTab] = useState<AdminTab>('overview')
  const [toast, setToast] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  // Overview
  const [overview, setOverview] = useState<AdminOverview | null>(null)

  // Rooms
  const [rooms, setRooms] = useState<AdminRoomItem[]>([])
  const [roomTotal, setRoomTotal] = useState(0)
  const [roomPage, setRoomPage] = useState(1)
  const [roomStatusFilter, setRoomStatusFilter] = useState('')
  const [roomQuery, setRoomQuery] = useState('')
  const [transferRoom, setTransferRoom] = useState<AdminRoomItem | null>(null)

  // Users
  const [users, setUsers] = useState<UserProfile[]>([])
  const [userQuery, setUserQuery] = useState('')
  const [editingUser, setEditingUser] = useState<UserProfile | null>(null)
  const [editNickname, setEditNickname] = useState('')
  const [editExp, setEditExp] = useState('')
  const [editRole, setEditRole] = useState<'player' | 'admin'>('player')
  const [editBanned, setEditBanned] = useState(false)
  const [editResetAvatar, setEditResetAvatar] = useState(false)
  const [resetPwUser, setResetPwUser] = useState<UserProfile | null>(null)
  const [resetPwValue, setResetPwValue] = useState('')

  // Replays
  const [replays, setReplays] = useState<AdminReplayRoundInfo[]>([])
  const [replayTotal, setReplayTotal] = useState(0)
  const [replayPage, setReplayPage] = useState(1)
  const [replayQuery, setReplayQuery] = useState('')
  const [activeReplay, setActiveReplay] = useState<AdminRoundReplay | null>(null)
  const [replayLoading, setReplayLoading] = useState(false)

  const showToast = useCallback((message: string) => {
    setToast(message)
    window.setTimeout(() => {
      setToast((current) => (current === message ? '' : current))
    }, 2600)
  }, [])

  useEffect(() => {
    const token = readAuthToken()
    if (!token) {
      setCheckingAuth(false)
      return
    }
    let disposed = false
    api
      .fetchCurrentUser()
      .then((fresh) => {
        if (!disposed) {
          updateStoredAuthUser(fresh)
          setAuthUser(fresh)
          setCheckingAuth(false)
        }
      })
      .catch(() => {
        if (!disposed) {
          setCheckingAuth(false)
        }
      })
    return () => {
      disposed = true
    }
  }, [])

  const isAdmin = authUser?.role === 'admin'

  const loadTabData = useCallback(async () => {
    if (!isAdmin) {
      return
    }
    setLoading(true)
    setError('')
    try {
      if (tab === 'overview') {
        const next = await api.fetchAdminOverview()
        setOverview(next)
      } else if (tab === 'rooms') {
        const res = await api.fetchAdminRooms({ status: roomStatusFilter, q: roomQuery, page: roomPage, pageSize: PAGE_SIZE })
        setRooms(res.rooms)
        setRoomTotal(res.total)
      } else if (tab === 'users') {
        const res = await api.fetchAdminUsers(userQuery)
        setUsers(res.users)
      } else if (tab === 'replays') {
        const res = await api.fetchAdminReplays({ q: replayQuery, page: replayPage, pageSize: PAGE_SIZE })
        setReplays(res.replays)
        setReplayTotal(res.total)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载后台数据失败')
    } finally {
      setLoading(false)
    }
  }, [isAdmin, replayPage, replayQuery, roomPage, roomQuery, roomStatusFilter, tab, userQuery])

  useEffect(() => {
    if (!checkingAuth && isAdmin) {
      void loadTabData()
    }
  }, [checkingAuth, isAdmin, loadTabData])

  const openReplay = async (item: AdminReplayRoundInfo) => {
    setReplayLoading(true)
    setError('')
    try {
      const data = await api.fetchAdminRoundReplay(item.roomCode, item.roundIndex)
      setActiveReplay(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载录像失败')
    } finally {
      setReplayLoading(false)
    }
  }

  const handleSweepRooms = async () => {
    try {
      const cleaned = await api.adminSweepExpiredRooms()
      showToast(`已清理 ${cleaned} 个超时房间`)
      await loadTabData()
    } catch (err) {
      setError(err instanceof Error ? err.message : '清理失败')
    }
  }

  const handleDismissRoom = async (roomCode: string) => {
    try {
      await api.adminDismissRoom(roomCode)
      showToast(`房间 ${roomCode} 已解散`)
      await loadTabData()
    } catch (err) {
      setError(err instanceof Error ? err.message : '解散失败')
    }
  }

  const handleFinishRoom = async (roomCode: string) => {
    try {
      await api.adminFinishMatchEarly(roomCode)
      showToast(`房间 ${roomCode} 已提前结算`)
      await loadTabData()
    } catch (err) {
      setError(err instanceof Error ? err.message : '结算失败')
    }
  }

  const handleClearPassword = async (roomCode: string) => {
    try {
      await api.adminClearRoomPassword(roomCode)
      showToast(`房间 ${roomCode} 已改为公开房`)
      await loadTabData()
    } catch (err) {
      setError(err instanceof Error ? err.message : '清除密码失败')
    }
  }

  const handleTransferOwner = async (roomCode: string, seatIndex: number) => {
    try {
      await api.adminTransferOwner(roomCode, seatIndex)
      setTransferRoom(null)
      showToast('房主已移交')
      await loadTabData()
    } catch (err) {
      setError(err instanceof Error ? err.message : '移交房主失败')
    }
  }

  const openEditUser = (u: UserProfile) => {
    setEditingUser(u)
    setEditNickname(u.nickname)
    setEditExp(String(u.exp))
    setEditRole(u.role === 'admin' ? 'admin' : 'player')
    setEditBanned(Boolean(u.banned))
    setEditResetAvatar(false)
  }

  const handleSaveUser = async () => {
    if (!editingUser) {
      return
    }
    const parsedExp = Number(editExp)
    if (!Number.isFinite(parsedExp) || parsedExp < 0) {
      setError('经验值需为非负整数')
      return
    }
    try {
      await api.adminUpdateUser(editingUser.userId, {
        nickname: editNickname.trim(),
        exp: Math.floor(parsedExp),
        role: editRole,
        banned: editBanned,
        resetAvatar: editResetAvatar,
      })
      setEditingUser(null)
      showToast('用户信息已更新')
      await loadTabData()
    } catch (err) {
      setError(err instanceof Error ? err.message : '更新用户失败')
    }
  }

  const handleResetPassword = async () => {
    if (!resetPwUser) {
      return
    }
    if (resetPwValue.length < 6) {
      setError('新密码至少 6 位')
      return
    }
    try {
      await api.adminResetUserPassword(resetPwUser.userId, resetPwValue)
      setResetPwUser(null)
      setResetPwValue('')
      showToast(`已重置 ${resetPwUser.nickname} 的密码`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '重置密码失败')
    }
  }

  const handleKickUser = async (u: UserProfile) => {
    try {
      const revoked = await api.adminKickUser(u.userId)
      showToast(`已强制下线 ${u.nickname}（吊销 ${revoked} 个会话）`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '踢下线失败')
    }
  }

  if (checkingAuth) {
    return (
      <main className="df-stage df-stage-shell adm-stage">
        <div className="df-shell-bg" aria-hidden="true" />
        <div className="df-glass-card adm-gate-card">
          <Shield size={28} aria-hidden="true" />
          <strong>正在校验管理员权限…</strong>
        </div>
      </main>
    )
  }

  if (!isAdmin) {
    return (
      <main className="df-stage df-stage-shell adm-stage">
        <div className="df-shell-bg" aria-hidden="true" />
        <div className="df-glass-card adm-gate-card">
          <Shield size={32} aria-hidden="true" />
          <h1>无管理员权限</h1>
          <button type="button" className="df-btn df-btn-primary" onClick={() => navigate(authUser ? '/lobby' : '/')}>
            <ArrowLeft size={15} aria-hidden="true" />
            返回大厅
          </button>
        </div>
      </main>
    )
  }

  return (
    <main className="df-stage df-stage-shell adm-stage">
      <div className="df-shell-bg" aria-hidden="true" />

      <header className="df-shell-nav adm-topbar">
        <div className="df-brand-pill">
          <span className="df-brand-seal">
            <img src="/brand-icon.png" alt="塞狗红中" draggable={false} />
          </span>
          <div className="df-brand-copy">
            <strong>MAJA · 管理后台</strong>
            <small>{authUser?.nickname}</small>
          </div>
        </div>

        <div className="df-nav-right">
          <button type="button" className="df-nav-btn" disabled={loading} onClick={() => void loadTabData()}>
            <RefreshCw size={14} className={loading ? 'df-spin' : undefined} />
            <span>刷新</span>
          </button>
          <button type="button" className="df-nav-btn" onClick={() => navigate('/lobby')}>
            <ArrowLeft size={14} />
            <span>返回大厅</span>
          </button>
        </div>
      </header>

      <div className="adm-container">
        <nav className="adm-tabs" aria-label="后台导航">
          <button
            type="button"
            className={tab === 'overview' ? 'adm-tab is-active' : 'adm-tab'}
            onClick={() => setTab('overview')}
          >
            <LayoutDashboard size={15} />
            <span>实时总览</span>
          </button>
          <button
            type="button"
            className={tab === 'rooms' ? 'adm-tab is-active' : 'adm-tab'}
            onClick={() => setTab('rooms')}
          >
            <Activity size={15} />
            <span>房间管理</span>
          </button>
          <button
            type="button"
            className={tab === 'users' ? 'adm-tab is-active' : 'adm-tab'}
            onClick={() => setTab('users')}
          >
            <Users size={15} />
            <span>玩家管理</span>
          </button>
          <button
            type="button"
            className={tab === 'replays' ? 'adm-tab is-active' : 'adm-tab'}
            onClick={() => setTab('replays')}
          >
            <Film size={15} />
            <span>录像与排查</span>
          </button>
        </nav>

        {toast ? (
          <p className="adm-toast" role="status">
            {toast}
          </p>
        ) : null}
        {error ? (
          <p className="df-alert df-inline-alert" role="alert">
            {error}
          </p>
        ) : null}

        {tab === 'overview' && overview ? (
          <section className="adm-overview-wrap" aria-label="实时总览">
            <div className="adm-stat-grid">
              <div className="df-glass-card adm-stat-card">
                <small>在线连接</small>
                <strong>{overview.wsConnections}</strong>
                <span>活跃房 {overview.wsActiveRooms}</span>
              </div>
              <div className="df-glass-card adm-stat-card">
                <small>活跃房间</small>
                <strong>{overview.activeRooms}</strong>
                <span>
                  对局 {overview.playingRooms} · 候场 {overview.waitingRooms}
                </span>
              </div>
              <div className="df-glass-card adm-stat-card">
                <small>注册用户</small>
                <strong>{overview.totalUsers}</strong>
                <span>今日 +{overview.todayNewUsers} · 会话 {overview.activeSessions}</span>
              </div>
              <div className="df-glass-card adm-stat-card">
                <small>可回放小局</small>
                <strong>{overview.recordedRounds}</strong>
                <span>
                  经典 {overview.classicRooms} · 红中 {overview.hongzhongRooms}
                </span>
              </div>
            </div>

            <div className="df-glass-card adm-health-bar">
              <div className="adm-health-items">
                <span>运行：{formatUptime(overview.uptimeSeconds)}</span>
                <span>内存：{overview.memoryAllocMb} MB</span>
                <span>协程：{overview.goroutines}</span>
                <span>数据库：{overview.mysqlConnected ? 'MySQL 已连接' : '内存模式'}</span>
              </div>
              <button type="button" className="df-btn df-btn-secondary adm-inline-btn" onClick={() => void handleSweepRooms()}>
                <Trash2 size={14} />
                清理超时房
              </button>
            </div>
          </section>
        ) : null}

        {tab === 'rooms' ? (
          <section className="df-glass-card adm-panel" aria-label="房间管理">
            <div className="adm-toolbar">
              <div className="df-input-wrap adm-search-box">
                <Search size={15} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="搜索房间"
                  placeholder="搜房号(joinCode/roomCode)或玩家"
                  value={roomQuery}
                  onChange={(event) => {
                    setRoomPage(1)
                    setRoomQuery(event.target.value)
                  }}
                />
              </div>
              <div className="adm-filter-pills">
                {[
                  { id: '', label: '全部' },
                  { id: 'playing', label: '对局中' },
                  { id: 'waiting', label: '候场中' },
                  { id: 'finished', label: '已结束' },
                  { id: 'closed', label: '已解散' },
                ].map((opt) => (
                  <button
                    key={opt.id || 'all'}
                    type="button"
                    className={roomStatusFilter === opt.id ? 'is-active' : undefined}
                    onClick={() => {
                      setRoomPage(1)
                      setRoomStatusFilter(opt.id)
                    }}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
              <span className="adm-count-tip">共 {roomTotal} 间</span>
              <button type="button" className="df-btn df-btn-ghost adm-inline-btn" onClick={() => void handleSweepRooms()}>
                清理超时房
              </button>
            </div>

            {rooms.length === 0 ? (
              <p className="adm-empty-note">暂无房间</p>
            ) : (
              <div className="adm-room-list">
                {rooms.map((room) => (
                  <article key={room.roomCode} className="adm-room-card">
                    <div className="adm-room-main">
                      <div className="adm-room-head">
                        <strong>房号 {room.joinCode || room.roomCode}</strong>
                        {room.joinCode && room.roomCode && room.joinCode !== room.roomCode ? (
                          <span className="adm-code-sub">#{room.roomCode}</span>
                        ) : null}
                        <span className={`adm-pill is-status-${room.status}`}>
                          {room.status === 'playing'
                            ? '对局中'
                            : room.status === 'waiting'
                              ? '候场中'
                              : room.status === 'finished'
                                ? '已结束'
                                : '已解散'}
                        </span>
                        <span className={`adm-pill ${room.ruleSet === 'hongzhong' ? 'is-gold' : ''}`}>
                          {room.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
                        </span>
                        {room.solo ? <span className="adm-pill">单人</span> : null}
                        {room.hasPassword ? (
                          <span className="adm-pill is-warn">
                            <Lock size={11} aria-hidden="true" />
                            密码房
                          </span>
                        ) : null}
                      </div>
                      <p className="adm-room-meta">
                        房主：{room.ownerName || '-'} · 第 {room.currentRound}/{room.totalRounds} 局 · 在线 {room.onlineCount}/{room.seatCount} · {formatDateTime(room.createdAt)}
                      </p>
                      <div className="adm-room-seats">
                        {room.seats
                          .filter((s) => s.playerId)
                          .map((s, idx) => (
                            <span key={s.playerId ?? idx} className={`adm-seat-chip ${s.online ? 'is-online' : ''}`}>
                              <i aria-hidden="true" />
                              {s.owner ? <Crown size={11} aria-hidden="true" /> : null}
                              {s.nickname}
                            </span>
                          ))}
                      </div>
                    </div>

                    {room.status !== 'closed' ? (
                      <div className="adm-room-actions">
                        {room.status === 'playing' ? (
                          <button
                            type="button"
                            className="adm-act-btn"
                            onClick={() => void handleFinishRoom(room.roomCode)}
                          >
                            提前结算
                          </button>
                        ) : null}
                        {!room.solo && room.seatCount >= 2 ? (
                          <button
                            type="button"
                            className="adm-act-btn"
                            onClick={() => setTransferRoom(room)}
                          >
                            <Crown size={12} />
                            移交房主
                          </button>
                        ) : null}
                        {room.hasPassword ? (
                          <button
                            type="button"
                            className="adm-act-btn"
                            onClick={() => void handleClearPassword(room.roomCode)}
                          >
                            <Unlock size={12} />
                            清密码
                          </button>
                        ) : null}
                        <button
                          type="button"
                          className="adm-act-btn is-danger"
                          onClick={() => void handleDismissRoom(room.roomCode)}
                        >
                          <Trash2 size={12} />
                          解散
                        </button>
                      </div>
                    ) : null}
                  </article>
                ))}
              </div>
            )}
            {roomTotal > PAGE_SIZE ? (
              <div className="adm-pagination" aria-label="房间分页">
                <button
                  type="button"
                  className="adm-act-btn"
                  disabled={roomPage <= 1 || loading}
                  onClick={() => setRoomPage((p) => Math.max(1, p - 1))}
                >
                  上一页
                </button>
                <span>
                  第 {roomPage} / {Math.max(1, Math.ceil(roomTotal / PAGE_SIZE))} 页
                </span>
                <button
                  type="button"
                  className="adm-act-btn"
                  disabled={roomPage >= Math.ceil(roomTotal / PAGE_SIZE) || loading}
                  onClick={() => setRoomPage((p) => p + 1)}
                >
                  下一页
                </button>
              </div>
            ) : null}
          </section>
        ) : null}

        {tab === 'users' ? (
          <section className="df-glass-card adm-panel" aria-label="玩家管理">
            <div className="adm-toolbar">
              <div className="df-input-wrap adm-search-box">
                <Search size={15} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="搜索玩家"
                  placeholder="搜账号或昵称"
                  value={userQuery}
                  onChange={(event) => setUserQuery(event.target.value)}
                />
              </div>
              <span className="adm-count-tip">共 {users.length} 位注册用户</span>
            </div>

            {users.length === 0 ? (
              <p className="adm-empty-note">暂无用户</p>
            ) : (
              <div className="adm-user-list">
                {users.map((u) => {
                  const src = avatarImageSrc(u.avatar)
                  const winRate = u.roundsPlayed > 0 ? Math.round((u.huWins / u.roundsPlayed) * 100) : 0
                  return (
                    <article key={u.userId} className={`adm-user-row${u.banned ? ' is-banned' : ''}`}>
                      <div className="adm-user-info">
                        <span className="adm-user-avatar">
                          {src ? <img src={src} alt={u.nickname} /> : <b>{u.nickname.slice(0, 1)}</b>}
                        </span>
                        <div>
                          <div className="adm-user-head">
                            <strong>{u.nickname}</strong>
                            <LevelBadge level={u.level} title={u.title} showTitle size="xs" />
                            {u.role === 'admin' ? (
                              <span className="adm-pill is-gold">
                                <Shield size={11} />
                                管理员
                              </span>
                            ) : null}
                            {u.banned ? (
                              <span className="adm-pill is-danger">
                                <Ban size={11} />
                                已封禁
                              </span>
                            ) : null}
                          </div>
                          <p className="adm-room-meta">
                            @{u.username} · {u.exp} EXP · {u.roundsPlayed} 局 / 胡 {u.huWins} ({winRate}%)
                          </p>
                        </div>
                      </div>

                      <div className="adm-room-actions">
                        <button type="button" className="adm-act-btn" onClick={() => openEditUser(u)}>
                          <UserCog size={12} />
                          编辑
                        </button>
                        <button
                          type="button"
                          className="adm-act-btn"
                          onClick={() => {
                            setResetPwUser(u)
                            setResetPwValue('')
                          }}
                        >
                          <KeyRound size={12} />
                          改密
                        </button>
                        <button type="button" className="adm-act-btn is-danger" onClick={() => void handleKickUser(u)}>
                          <LogOut size={12} />
                          踢下线
                        </button>
                      </div>
                    </article>
                  )
                })}
              </div>
            )}
          </section>
        ) : null}

        {tab === 'replays' ? (
          <section className="adm-replays-section" aria-label="对局录像与排查">
            {activeReplay ? (
              <ReplayPlayer replay={activeReplay} onClose={() => setActiveReplay(null)} />
            ) : (
              <div className="df-glass-card adm-panel">
                <div className="adm-toolbar">
                  <div className="df-input-wrap adm-search-box">
                    <Search size={15} className="df-input-icon" aria-hidden="true" />
                    <input
                      aria-label="搜索录像"
                      placeholder="搜房号(joinCode/roomCode)或玩家"
                      value={replayQuery}
                      onChange={(event) => {
                        setReplayPage(1)
                        setReplayQuery(event.target.value)
                      }}
                    />
                  </div>
                  <span className="adm-count-tip">共 {replayTotal} 局记录</span>
                </div>

                {replays.length === 0 ? (
                  <p className="adm-empty-note">暂无对局录像记录</p>
                ) : (
                  <div className="adm-room-list">
                    {replays.map((item) => (
                      <article key={`${item.roomCode}-${item.roundIndex}`} className="adm-room-card">
                        <div className="adm-room-main">
                          <div className="adm-room-head">
                            <strong>
                              房号 {item.joinCode || item.roomCode} · 第 {item.roundIndex} 局
                            </strong>
                            {item.joinCode && item.roomCode && item.joinCode !== item.roomCode ? (
                              <span className="adm-code-sub">#{item.roomCode}</span>
                            ) : null}
                            <span className={`adm-pill ${item.ruleSet === 'hongzhong' ? 'is-gold' : ''}`}>
                              {item.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
                            </span>
                            {item.winnerLine ? <span className="adm-pill">{item.winnerLine}</span> : null}
                          </div>
                          <p className="adm-room-meta">
                            玩家：{item.players.join('、') || '-'} · {formatDateTime(item.createdAt)}
                          </p>
                        </div>

                        <div className="adm-room-actions">
                          <button
                            type="button"
                            className="df-btn df-btn-primary adm-inline-btn"
                            disabled={replayLoading}
                            onClick={() => void openReplay(item)}
                          >
                            <Play size={13} />
                            上帝视角回放
                          </button>
                        </div>
                      </article>
                    ))}
                  </div>
                )}
                {replayTotal > PAGE_SIZE ? (
                  <div className="adm-pagination" aria-label="录像分页">
                    <button
                      type="button"
                      className="adm-act-btn"
                      disabled={replayPage <= 1 || loading}
                      onClick={() => setReplayPage((p) => Math.max(1, p - 1))}
                    >
                      上一页
                    </button>
                    <span>
                      第 {replayPage} / {Math.max(1, Math.ceil(replayTotal / PAGE_SIZE))} 页
                    </span>
                    <button
                      type="button"
                      className="adm-act-btn"
                      disabled={replayPage >= Math.ceil(replayTotal / PAGE_SIZE) || loading}
                      onClick={() => setReplayPage((p) => p + 1)}
                    >
                      下一页
                    </button>
                  </div>
                ) : null}
              </div>
            )}
          </section>
        ) : null}
      </div>

      {transferRoom ? (
        <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="移交房主" onClick={() => setTransferRoom(null)}>
          <div className="df-modal-panel df-confirm-modal" onClick={(event) => event.stopPropagation()}>
            <div className="df-card-heading">
              <h2>移交房主 · {transferRoom.joinCode || transferRoom.roomCode}</h2>
            </div>
            <div className="df-transfer-list">
              {transferRoom.seats
                .filter((s) => s.playerId)
                .map((s, idx) => {
                  const seatIdx = s.seatIndex ?? s.index ?? idx
                  return (
                    <button
                      key={s.playerId ?? idx}
                      type="button"
                      className="df-transfer-target-btn"
                      disabled={Boolean(s.owner)}
                      onClick={() => void handleTransferOwner(transferRoom.roomCode, seatIdx)}
                    >
                      <span>{s.nickname}</span>
                      <em>{s.owner ? '当前房主' : '设为房主'}</em>
                    </button>
                  )
                })}
            </div>
            <button type="button" className="df-btn df-btn-ghost" onClick={() => setTransferRoom(null)}>
              取消
            </button>
          </div>
        </div>
      ) : null}

      {editingUser ? (
        <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="编辑用户" onClick={() => setEditingUser(null)}>
          <form
            className="df-modal-panel df-confirm-modal adm-edit-modal"
            onClick={(event) => event.stopPropagation()}
            onSubmit={(event) => {
              event.preventDefault()
              void handleSaveUser()
            }}
          >
            <header className="df-modal-header">
              <h3>编辑用户 · @{editingUser.username}</h3>
              <button type="button" className="df-icon-close" aria-label="关闭" onClick={() => setEditingUser(null)}>
                <X size={16} />
              </button>
            </header>

            <label className="df-field-group">
              <span>昵称</span>
              <input
                aria-label="编辑昵称"
                maxLength={16}
                value={editNickname}
                onChange={(event) => setEditNickname(event.target.value)}
              />
            </label>

            <label className="df-field-group">
              <span>经验值 (EXP)</span>
              <input
                aria-label="编辑经验"
                type="number"
                min={0}
                value={editExp}
                onChange={(event) => setEditExp(event.target.value)}
              />
            </label>

            <label className="df-field-group">
              <span>角色</span>
              <select
                aria-label="编辑角色"
                className="adm-select"
                value={editRole}
                onChange={(event) => setEditRole(event.target.value === 'admin' ? 'admin' : 'player')}
              >
                <option value="player">普通玩家 (player)</option>
                <option value="admin">管理员 (admin)</option>
              </select>
            </label>

            <label className="adm-check-row">
              <input type="checkbox" checked={editResetAvatar} onChange={(event) => setEditResetAvatar(event.target.checked)} />
              <span>重置头像为默认</span>
            </label>

            <label className="adm-check-row is-danger">
              <input type="checkbox" checked={editBanned} onChange={(event) => setEditBanned(event.target.checked)} />
              <span>封禁账号（立即踢下线且禁止登录）</span>
            </label>

            <div className="df-modal-actions">
              <button type="submit" className="df-btn df-btn-primary">
                保存
              </button>
              <button type="button" className="df-btn df-btn-ghost" onClick={() => setEditingUser(null)}>
                取消
              </button>
            </div>
          </form>
        </div>
      ) : null}

      {resetPwUser ? (
        <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="重置密码" onClick={() => setResetPwUser(null)}>
          <form
            className="df-modal-panel df-confirm-modal adm-edit-modal"
            onClick={(event) => event.stopPropagation()}
            onSubmit={(event) => {
              event.preventDefault()
              void handleResetPassword()
            }}
          >
            <header className="df-modal-header">
              <h3>重置密码 · {resetPwUser.nickname}</h3>
              <button type="button" className="df-icon-close" aria-label="关闭" onClick={() => setResetPwUser(null)}>
                <X size={16} />
              </button>
            </header>

            <label className="df-field-group">
              <span>新密码</span>
              <input
                aria-label="新密码"
                type="password"
                placeholder="至少 6 位"
                maxLength={64}
                autoFocus
                value={resetPwValue}
                onChange={(event) => setResetPwValue(event.target.value)}
              />
            </label>

            <div className="df-modal-actions">
              <button type="submit" className="df-btn df-btn-primary">
                确认重置
              </button>
              <button type="button" className="df-btn df-btn-ghost" onClick={() => setResetPwUser(null)}>
                取消
              </button>
            </div>
          </form>
        </div>
      ) : null}
    </main>
  )
}

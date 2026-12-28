import { useEffect, useMemo, useRef, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { Check, Copy, Lock, LogOut, Palette, Play, Trash2, UserPlus, Users, X } from 'lucide-react'
import { readAuthUser, readGuestIdentity } from '../app/auth-context'
import { clearSession, readSession } from '../app/session-context'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { SeatCard } from '../components/SeatCard'
import { AvatarPicker } from '../components/dongfeng/AvatarPicker'
import { avatarImageSrc } from '../components/dongfeng/avatars'
import { FriendsModal } from '../components/dongfeng/FriendsModal'
import { PlayerCardModal, type PublicPlayerProfile } from '../components/dongfeng/PlayerCardModal'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import * as api from '../lib/api'
import { createResilientRoomSocket, type ResilientSocketController } from '../lib/resilientSocket'
import { connectRoomSocket } from '../lib/ws'
import type { FriendProfile, Room } from '../types/protocol'
import '../styles/dongfeng.css'

type WaitingRoomEvent = {
  type: string
  data: Room
}

const mockRoom: Room = {
  id: 'room-1',
  roomCode: '824613',
  ownerPlayerId: 'p1',
  totalRounds: 8,
  currentRound: 0,
  status: 'waiting',
  seats: [
    { index: 0, seatIndex: 0, playerId: 'p1', nickname: '玩家一', avatar: 'avatar-1', online: true, owner: true },
    { index: 1, seatIndex: 1, playerId: 'p2', nickname: '林叔', avatar: 'avatar-3', online: true },
    { index: 2, seatIndex: 2, online: false },
    { index: 3, seatIndex: 3, online: false },
  ],
}

export function WaitingRoomPage() {
  const { roomCode = mockRoom.roomCode } = useParams()
  const location = useLocation()
  const navigate = useNavigate()
  const session = readSession()
  const sessionRoomCode = session?.roomCode
  const sessionPlayerId = session?.playerId
  const sessionPlayerToken = session?.playerToken
  const state = location.state as { createdRoom?: boolean; totalRounds?: number; nickname?: string } | null
  const [room, setRoom] = useState<Room>(() => ({
    ...mockRoom,
    roomCode,
    totalRounds: state?.totalRounds ?? mockRoom.totalRounds,
    seats: state?.nickname
      ? [{ ...mockRoom.seats[0], nickname: state.nickname }, ...mockRoom.seats.slice(1)]
      : mockRoom.seats,
  }))
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [copied, setCopied] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [inspectedPlayer, setInspectedPlayer] = useState<PublicPlayerProfile | null>(null)
  const [dmTargetUserId, setDmTargetUserId] = useState<string | null>(null)
  const [inviteOpen, setInviteOpen] = useState(false)
  const [inviteFriends, setInviteFriends] = useState<FriendProfile[]>([])
  const [inviteFeedback, setInviteFeedback] = useState<Record<string, { ok: boolean; text: string }>>({})
  const [inviteLoading, setInviteLoading] = useState(false)
  const [pendingTransferSeat, setPendingTransferSeat] = useState<number | null>(null)
  const [roomExpired, setRoomExpired] = useState(false)
  const [sessionSuperseded, setSessionSuperseded] = useState(false)
  const socketControllerRef = useRef<ResilientSocketController | null>(null)

  useEffect(() => {
    let disposed = false

    api
      .getRoom(roomCode)
      .then((nextRoom) => {
        if (!disposed) {
          setRoom(nextRoom)
          if (nextRoom.status === 'finished') {
            socketControllerRef.current?.stop()
            clearSession()
            setRoomExpired(true)
          }
        }
      })
      .catch((err) => {
        if (!disposed) {
          const message = err instanceof Error ? err.message : '加载房间失败'
          if (message.toLowerCase().includes('not found') || message.includes('不存在') || message.includes('超时')) {
            socketControllerRef.current?.stop()
            clearSession()
            setRoomExpired(true)
            return
          }
          setError(message)
        }
      })

    return () => {
      disposed = true
    }
  }, [roomCode])

  useEffect(() => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode) {
      return
    }

    let disposed = false
    const disconnectNotice = '房间连接已断开，正在自动重连…'
    const controller = createResilientRoomSocket({
      connect: () => connectRoomSocket(roomCode, sessionPlayerToken),
      onOpen: () => {
        setError((current) => (current === disconnectNotice ? '' : current))
      },
      onMessage: (event) => {
        const payload = JSON.parse(event.data) as WaitingRoomEvent
        if (payload.type === 'room.snapshot') {
          setError((current) => (current === disconnectNotice ? '' : current))
          setRoom(payload.data)
          return
        }
        if (payload.type === 'room.match_started') {
          controller.stop()
          setRoom(payload.data)
          navigate(`/room/${roomCode}/table`)
          return
        }
        if (payload.type === 'room.dismissed') {
          controller.stop()
          clearSession()
          navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
        }
      },
      onDisconnect: () => {
        setError((current) => current || disconnectNotice)
        if (typeof api.probeRoomStatus === 'function') {
          void api.probeRoomStatus(roomCode, sessionPlayerId).then((status) => {
            if (disposed || status !== 'expired') {
              return
            }
            controller.stop()
            clearSession()
            setRoomExpired(true)
          })
        }
      },
      onSuperseded: () => {
        setSessionSuperseded(true)
      },
    })
    socketControllerRef.current = controller

    return () => {
      disposed = true
      if (socketControllerRef.current === controller) {
        socketControllerRef.current = null
      }
      controller.dispose()
    }
  }, [navigate, roomCode, sessionPlayerId, sessionPlayerToken, sessionRoomCode])

  const occupiedSeats = room.seats.filter((seat) => seat.playerId).length
  const ownerSeat = room.seats.find((seat) => seat.owner)
  const currentSeat = useMemo(
    () => room.seats.find((seat) => seat.playerId === sessionPlayerId),
    [room.seats, sessionPlayerId],
  )
  const isLoggedInSeat = Boolean(currentSeat?.userId)

  const canStart = Boolean(currentSeat?.owner) && occupiedSeats >= 2 && !submitting
  const canDismiss = Boolean(currentSeat?.owner) && !submitting
  const canLeave = Boolean(currentSeat?.playerId) && !submitting
  const canCustomize = Boolean(currentSeat?.playerId) && room.status === 'waiting' && !submitting
  const canInviteFriends = Boolean(readAuthUser()) && Boolean(currentSeat?.playerId) && !room.solo && room.status === 'waiting'
  const displayCode = room.joinCode || room.roomCode

  const handleOpenInviteFriends = async () => {
    setInviteOpen(true)
    setInviteFeedback({})
    setInviteLoading(true)
    try {
      const resp = await api.fetchFriends()
      setInviteFriends(resp.friends)
    } catch {
      setInviteFriends([])
    } finally {
      setInviteLoading(false)
    }
  }

  const handleSendRoomInvite = async (friendUserId: string) => {
    try {
      await api.inviteFriendToRoom(room.roomCode, friendUserId)
      setInviteFeedback((prev) => ({ ...prev, [friendUserId]: { ok: true, text: '已邀请' } }))
    } catch (err) {
      const msg = err instanceof Error ? err.message : '邀请失败'
      setInviteFeedback((prev) => ({ ...prev, [friendUserId]: { ok: false, text: msg } }))
    }
  }

  const handleCopyCode = async () => {
    try {
      await navigator.clipboard?.writeText(displayCode)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1800)
    } catch {
      // clipboard unavailable
    }
  }

  const handleSelectSeat = async (targetSeatIndex: number) => {
    if (!session || session.roomCode !== roomCode || !canCustomize || typeof api.selectSeat !== 'function') {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await api.selectSeat(roomCode, session.playerToken, targetSeatIndex)
      setRoom(nextRoom)
    } catch (err) {
      const message = err instanceof Error ? err.message : '切换座位失败'
      setError(message === 'seat already occupied' ? '该座位已被其他玩家占用' : message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleSelectAvatar = async (avatarId: string) => {
    if (!avatarId || !session || session.roomCode !== roomCode || !canCustomize || typeof api.selectAvatar !== 'function') {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await api.selectAvatar(roomCode, session.playerToken, avatarId)
      setRoom(nextRoom)
    } catch (err) {
      const message = err instanceof Error ? err.message : '更换头像失败'
      setError(message === 'avatar already taken' ? '该头像已被其他玩家占用，请换一个' : message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleStart = async () => {
    if (!session || session.roomCode !== roomCode || !canStart) {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await api.startMatch(roomCode, session.playerToken)
      setRoom(nextRoom)
    } catch (err) {
      setError(err instanceof Error ? err.message : '开始对局失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleLeave = async () => {
    if (!session || session.roomCode !== roomCode || !canLeave) {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      await api.leaveRoom(roomCode, session.playerToken)
      clearSession()
      navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
    } catch (err) {
      setError(err instanceof Error ? err.message : '离开房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleDismiss = async () => {
    if (!session || session.roomCode !== roomCode || !canDismiss) {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      await api.dismissRoom(roomCode, session.playerToken)
      clearSession()
      navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
    } catch (err) {
      setError(err instanceof Error ? err.message : '解散房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleTransferOwner = async (targetSeatIndex: number) => {
    if (!session || session.roomCode !== roomCode || !currentSeat?.owner || typeof api.transferOwner !== 'function') {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await api.transferOwner(roomCode, session.playerToken, targetSeatIndex)
      setRoom(nextRoom)
      setPendingTransferSeat(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : '转让房主失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleAddBot = async (targetSeatIndex: number) => {
    if (!session || session.roomCode !== roomCode || !currentSeat?.owner || typeof api.addRoomBot !== 'function') {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await api.addRoomBot(roomCode, session.playerToken, targetSeatIndex, 'normal')
      setRoom(nextRoom)
    } catch (err) {
      const message = err instanceof Error ? err.message : '补充人机失败'
      setError(message === 'seat already occupied' ? '该座位已被占用' : message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleRemoveBot = async (targetSeatIndex: number) => {
    if (!session || session.roomCode !== roomCode || !currentSeat?.owner || typeof api.removeRoomBot !== 'function') {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await api.removeRoomBot(roomCode, session.playerToken, targetSeatIndex)
      setRoom(nextRoom)
    } catch (err) {
      setError(err instanceof Error ? err.message : '移除人机失败')
    } finally {
      setSubmitting(false)
    }
  }

  const pendingTransferTarget =
    pendingTransferSeat !== null
      ? room.seats.find((seat, idx) => (seat.seatIndex ?? seat.index ?? idx) === pendingTransferSeat)
      : undefined

  return (
    <main className="df-stage df-stage-shell df-stage-wait">
      <div className="df-shell-bg" aria-hidden="true" />

      <header className="df-shell-nav">
        <div className="df-brand-pill">
          <span className="df-brand-seal">
            <img src="/brand-icon.png" alt="塞狗红中" draggable={false} />
          </span>
          <div className="df-brand-copy">
            <strong>塞狗红中 · 候场室</strong>
            <small>{currentSeat?.nickname ? `已入座：${currentSeat.nickname}` : '等待入座'}</small>
          </div>
        </div>
        <button type="button" className="df-nav-btn" onClick={() => setSettingsOpen(true)}>
          <Palette size={15} />
          <span>风格与规则</span>
        </button>
      </header>

      <section className="df-wait-layout" aria-label="房间等待">
        <div className="df-glass-card df-wait-panel">
          <div className="df-wait-header">
            <div className="df-wait-code-block">
              <div className="df-wait-code-row">
                <h1>房号 {displayCode}</h1>
                <button type="button" className="df-copy-btn" onClick={() => void handleCopyCode()}>
                  {copied ? <Check size={14} /> : <Copy size={14} />}
                  <span>{copied ? '已复制' : '复制房号'}</span>
                </button>
                {canInviteFriends ? (
                  <button type="button" className="df-copy-btn" onClick={() => void handleOpenInviteFriends()}>
                    <UserPlus size={14} />
                    <span>邀请好友</span>
                  </button>
                ) : null}
              </div>
            </div>

            <div className="df-wait-meta-pills">
              <span className={room.ruleSet === 'hongzhong' ? 'is-rule-hongzhong' : undefined}>
                {room.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
              </span>
              <span>{room.totalRounds} 局</span>
              {room.hasPassword ? (
                <span className="is-room-locked">
                  <Lock size={12} aria-hidden="true" />
                  密码
                </span>
              ) : null}
              <span>
                <Users size={13} aria-hidden="true" />
                {occupiedSeats}/4
              </span>
            </div>
          </div>

          <div className="df-wait-table-stage">
            <div className="df-wait-table-core" aria-hidden="true">
              <img src="/brand-icon.png" alt="" draggable={false} />
              <small>{occupiedSeats >= 2 ? '随时可开' : '等待牌友'}</small>
            </div>
            <div className="df-seat-grid">
              {room.seats.map((seat, idx) => {
                const resolvedIndex = seat.seatIndex ?? seat.index ?? idx
                return (
                  <SeatCard
                    key={resolvedIndex}
                    seat={seat}
                    seatIndex={resolvedIndex}
                    isSelf={Boolean(sessionPlayerId && seat.playerId === sessionPlayerId)}
                    selectable={canCustomize}
                    canTransferOwner={Boolean(currentSeat?.owner) && room.status === 'waiting' && !submitting}
                    canManageBots={Boolean(currentSeat?.owner) && !room.solo && room.status === 'waiting' && !submitting}
                    onSelect={(targetIdx) => void handleSelectSeat(targetIdx)}
                    onTransferOwner={(targetIdx) => setPendingTransferSeat(targetIdx)}
                    onAddBot={(targetIdx) => void handleAddBot(targetIdx)}
                    onRemoveBot={(targetIdx) => void handleRemoveBot(targetIdx)}
                    onInspect={(targetSeat) =>
                      setInspectedPlayer({
                        userId: targetSeat.userId,
                        isBot: targetSeat.isBot,
                        nickname: targetSeat.nickname ?? '牌友',
                        avatar: targetSeat.avatar,
                        level: targetSeat.level,
                        title: targetSeat.title,
                      })
                    }
                  />
                )
              })}
            </div>
          </div>

          {!isLoggedInSeat ? (
            <div className="df-wait-avatar-section">
              <AvatarPicker
                value={currentSeat?.avatar ?? ''}
                disabled={!canCustomize}
                compact
                onChange={(avatarId) => void handleSelectAvatar(avatarId)}
              />
            </div>
          ) : null}

          <div className="df-wait-footer">
            <p className="df-wait-owner">房主：{ownerSeat?.nickname ?? '未定'}</p>

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}

            <div className="df-wait-actions">
              <button type="button" className="df-btn df-btn-primary" disabled={!canStart} onClick={handleStart}>
                <Play size={16} aria-hidden="true" />
                开始对局
              </button>
              <button type="button" className="df-btn df-btn-secondary" disabled={!canLeave} onClick={handleLeave}>
                <LogOut size={15} aria-hidden="true" />
                离开房间
              </button>
              {currentSeat?.owner ? (
                <button type="button" className="df-btn df-btn-danger" disabled={!canDismiss} onClick={handleDismiss}>
                  <Trash2 size={15} aria-hidden="true" />
                  解散房间
                </button>
              ) : null}
            </div>
          </div>
        </div>
      </section>

      <PlayerCardModal
        player={inspectedPlayer}
        onClose={() => setInspectedPlayer(null)}
        onOpenDirectMessage={(uid) => setDmTargetUserId(uid)}
      />
      <FriendsModal
        open={Boolean(dmTargetUserId)}
        initialFriendUserId={dmTargetUserId}
        onClose={() => setDmTargetUserId(null)}
      />
      {inviteOpen ? (
        <div
          className="df-modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-label="邀请好友入座"
          onClick={() => setInviteOpen(false)}
        >
          <div className="df-modal-panel df-invite-picker-modal" onClick={(event) => event.stopPropagation()}>
            <header className="df-modal-header">
              <div className="df-download-title">
                <UserPlus size={16} aria-hidden="true" />
                <h3>邀请好友</h3>
              </div>
              <button type="button" className="df-icon-close" aria-label="关闭邀请列表" onClick={() => setInviteOpen(false)}>
                <X size={18} />
              </button>
            </header>
            <div className="df-invite-picker-list">
              {inviteLoading ? (
                <p className="df-friends-empty">加载好友列表…</p>
              ) : inviteFriends.length === 0 ? (
                <p className="df-friends-empty">暂无可邀请的好友，请先在大厅添加好友</p>
              ) : (
                inviteFriends.map((friend) => {
                  const ava = avatarImageSrc(friend.avatar)
                  const fb = inviteFeedback[friend.userId]
                  const alreadyHere = room.seats.some((s) => s.userId && s.userId === friend.userId)
                  return (
                    <div key={friend.userId} className="df-friend-req-row">
                      <span className="df-friend-ava">
                        {ava ? <img src={ava} alt={friend.nickname} draggable={false} /> : friend.nickname.slice(0, 1)}
                        <i className={friend.online ? 'df-online-dot is-on' : 'df-online-dot'} />
                      </span>
                      <div className="df-friend-info">
                        <strong>
                          {friend.nickname}
                          <em>#{friend.friendCode}</em>
                        </strong>
                        <small>
                          {fb
                            ? fb.text
                            : alreadyHere
                              ? '已在当前房间'
                              : friend.inGame
                                ? '正在游戏中'
                                : friend.online
                                  ? '在线'
                                  : '离线（仍可留言邀房）'}
                        </small>
                      </div>
                      <button
                        type="button"
                        className={fb?.ok ? 'df-bot-seat-badge' : 'df-bot-add-btn'}
                        disabled={alreadyHere || Boolean(fb?.ok)}
                        onClick={() => void handleSendRoomInvite(friend.userId)}
                      >
                        {alreadyHere ? '在房内' : fb?.ok ? '已发送' : '邀请'}
                      </button>
                    </div>
                  )
                })
              )}
            </div>
          </div>
        </div>
      ) : null}
      {pendingTransferTarget && pendingTransferSeat !== null ? (
        <div
          className="df-modal-backdrop"
          role="alertdialog"
          aria-modal="true"
          aria-label="确认转让房主"
          onClick={() => !submitting && setPendingTransferSeat(null)}
        >
          <div className="df-modal-panel df-confirm-modal" onClick={(event) => event.stopPropagation()}>
            <div className="df-card-heading">
              <h2>转让房主</h2>
              <p>确认将房主转让给「{pendingTransferTarget.nickname ?? '该玩家'}」？</p>
            </div>
            <div className="df-modal-actions">
              <button
                type="button"
                className="df-btn df-btn-primary"
                disabled={submitting}
                onClick={() => void handleTransferOwner(pendingTransferSeat)}
              >
                {submitting ? '转让中…' : '确认转让'}
              </button>
              <button
                type="button"
                className="df-btn df-btn-ghost"
                disabled={submitting}
                onClick={() => setPendingTransferSeat(null)}
              >
                取消
              </button>
            </div>
          </div>
        </div>
      ) : null}
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
      <ReconnectOverlay
        open={roomExpired || sessionSuperseded}
        expired={roomExpired}
        superseded={sessionSuperseded}
        onBackHome={() => {
          socketControllerRef.current?.stop()
          clearSession()
          navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
        }}
      />
    </main>
  )
}

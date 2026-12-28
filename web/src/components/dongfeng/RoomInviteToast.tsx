import { useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { Check, Sparkles, X } from 'lucide-react'
import { readAuthUser } from '../../app/auth-context'
import { readSession, writeSession } from '../../app/session-context'
import * as api from '../../lib/api'
import { SOCIAL_EVENTS, startUserSocialSocket } from '../../lib/userSocket'
import type { RoomInvitePayload } from '../../types/protocol'
import { avatarImageSrc } from './avatars'

const INVITE_TIMEOUT_SECONDS = 10

export function mapJoinInviteError(raw: string): string {
  const lower = raw.toLowerCase()
  if (lower.includes('already in') || raw.includes('已在当前')) {
    return '你已在当前牌局中'
  }
  if (lower.includes('room is full') || lower.includes('full')) {
    return '该房间已满员，无法加入'
  }
  if (lower.includes('not waiting') || lower.includes('already started') || lower.includes('playing')) {
    return '该房间已开局，无法加入'
  }
  if (lower.includes('not found') || lower.includes('closed') || lower.includes('expired')) {
    return '该房间已解散或已失效'
  }
  if (lower.includes('password')) {
    return '该房间设有密码，请从「加入房间」输入密码进入'
  }
  return raw || '加入房间失败'
}

export function RoomInviteToast() {
  const navigate = useNavigate()
  const location = useLocation()
  const [invite, setInvite] = useState<RoomInvitePayload | null>(null)
  const [remaining, setRemaining] = useState<number>(INVITE_TIMEOUT_SECONDS)
  const [joining, setJoining] = useState<boolean>(false)
  const [notice, setNotice] = useState<string>('')

  useEffect(() => {
    const stopSocket = startUserSocialSocket()
    const onInvite = (event: Event) => {
      const detail = (event as CustomEvent<RoomInvitePayload>).detail
      if (!detail || !readAuthUser()) {
        return
      }
      setInvite(detail)
      setRemaining(INVITE_TIMEOUT_SECONDS)
      setNotice('')
      setJoining(false)
    }
    window.addEventListener(SOCIAL_EVENTS.ROOM_INVITE, onInvite)
    return () => {
      window.removeEventListener(SOCIAL_EVENTS.ROOM_INVITE, onInvite)
      stopSocket()
    }
  }, [])

  useEffect(() => {
    if (!invite || joining) {
      return
    }
    const timer = window.setInterval(() => {
      setRemaining((prev) => {
        if (prev <= 1) {
          setInvite(null)
          return 0
        }
        return prev - 1
      })
    }, 1000)
    return () => window.clearInterval(timer)
  }, [invite, joining])

  if (!invite) {
    return null
  }

  const avatarSrc = avatarImageSrc(invite.fromAvatar)
  const ruleLabel = invite.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'

  const handleJoin = async () => {
    const authUser = readAuthUser()
    if (!authUser) {
      setInvite(null)
      return
    }
    const currentSession = readSession()
    if (
      currentSession &&
      (currentSession.roomCode === invite.roomCode || currentSession.roomCode === invite.joinCode)
    ) {
      setNotice('你已在当前牌局中')
      if (!location.pathname.includes(`/room/${currentSession.roomCode}`)) {
        navigate(`/room/${currentSession.roomCode}/waiting`)
      }
      window.setTimeout(() => setInvite(null), 1200)
      return
    }

    setJoining(true)
    setNotice('')
    try {
      // Check if user is already in another active room
      const active = await api
        .fetchActiveRoom(
          currentSession?.roomCode && currentSession?.playerToken
            ? { roomCode: currentSession.roomCode, playerToken: currentSession.playerToken }
            : undefined,
        )
        .catch(() => null)
      // 先校验目标房间是否仍可加入（未满员、未开局、未解散），避免先退旧房却进不去新房
      try {
        const targetRoom = await api.getRoom(invite.joinCode || invite.roomCode)
        if (targetRoom.status !== 'waiting') {
          setNotice('该房间已开局或已结束，无法加入')
          setJoining(false)
          return
        }
        const occupied = targetRoom.seats.filter((s) => Boolean(s.playerId)).length
        if (occupied >= targetRoom.seats.length) {
          setNotice('该房间已满员，无法加入')
          setJoining(false)
          return
        }
      } catch {
        setNotice('该房间已解散或已失效')
        setJoining(false)
        return
      }

      if (active && active.roomCode !== invite.roomCode) {
        if (active.status === 'playing') {
          setNotice('你当前正在另一场牌局中，请先完成或退出原牌局')
          setJoining(false)
          return
        }
        if (active.status === 'waiting' && active.playerToken) {
          try {
            await api.leaveRoom(active.roomCode, active.playerToken)
          } catch (leaveErr) {
            const leaveMsg = leaveErr instanceof Error ? leaveErr.message : ''
            if (leaveMsg.includes('owner must dismiss')) {
              setNotice('你是原候场室房主且房内有其他玩家，请先转让房主或解散原房间')
              setJoining(false)
              return
            }
          }
        }
      }
      if (active && active.roomCode === invite.roomCode) {
        setNotice('你已在当前牌局中')
        navigate(active.status === 'playing' ? `/room/${active.roomCode}/table` : `/room/${active.roomCode}/waiting`)
        window.setTimeout(() => setInvite(null), 1000)
        return
      }

      const joined = await api.joinRoom({
        roomCode: invite.joinCode || invite.roomCode,
        nickname: authUser.nickname,
        avatar: authUser.avatar,
      })
      writeSession({
        roomCode: joined.room.roomCode,
        playerId: joined.playerId,
        playerToken: joined.playerToken,
      })
      setInvite(null)
      navigate(`/room/${joined.room.roomCode}/waiting`, {
        state: { totalRounds: joined.room.totalRounds, nickname: authUser.nickname },
      })
    } catch (err) {
      const msg = err instanceof Error ? err.message : '加入房间失败'
      setNotice(mapJoinInviteError(msg))
      setJoining(false)
    }
  }

  return (
    <div className="df-invite-toast-wrap" role="dialog" aria-modal="false" aria-label="好友房间邀请">
      <div className="df-invite-toast-card">
        <div className="df-invite-toast-head">
          <div className="df-invite-toast-title">
            <Sparkles size={14} aria-hidden="true" />
            <strong>好友邀你入局</strong>
            <span className="df-invite-countdown">{remaining}s</span>
          </div>
          <button
            type="button"
            className="df-icon-close"
            aria-label="关闭邀请弹窗"
            onClick={() => setInvite(null)}
          >
            <X size={15} />
          </button>
        </div>

        <div className="df-invite-toast-body">
          <div className="df-invite-sender">
            <span className="df-invite-avatar">
              {avatarSrc ? <img src={avatarSrc} alt={invite.fromNickname} draggable={false} /> : invite.fromNickname.slice(0, 1)}
            </span>
            <div className="df-invite-meta">
              <strong>{invite.fromNickname}</strong>
              <small>
                {ruleLabel} · {invite.totalRounds} 局 · 房号 {invite.joinCode || invite.roomCode}
              </small>
            </div>
          </div>

          {notice ? (
            <p className="df-alert df-inline-alert" role="alert">
              {notice}
            </p>
          ) : null}

          <div className="df-invite-progress" aria-hidden="true">
            <span style={{ width: `${Math.max(0, (remaining / INVITE_TIMEOUT_SECONDS) * 100)}%` }} />
          </div>

          <div className="df-invite-toast-actions">
            <button
              type="button"
              className="df-btn df-btn-primary"
              disabled={joining}
              onClick={() => void handleJoin()}
            >
              <Check size={14} aria-hidden="true" />
              <span>{joining ? '加入中…' : '加入'}</span>
            </button>
            <button
              type="button"
              className="df-btn df-btn-ghost"
              disabled={joining}
              onClick={() => setInvite(null)}
            >
              拒绝
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

import { useEffect, useState } from 'react'
import { MessageSquare, UserCheck, UserPlus, X } from 'lucide-react'
import { readAuthUser } from '../../app/auth-context'
import * as api from '../../lib/api'
import type { FriendRelation, SeatBadge, TablePropKind } from '../../types/protocol'
import { AchievementIcon, achievementTierClass } from './AchievementIcon'
import { avatarImageSrc } from './avatars'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'

export type PublicPlayerProfile = {
  seatIndex?: number
  userId?: string
  isBot?: boolean
  nickname: string
  avatar?: string
  level?: number
  title?: string
  badges?: SeatBadge[]
  badgeCount?: number
}

export const TABLE_PROP_OPTIONS: Array<{
  id: TablePropKind
  emoji: string
  label: string
  burst: string
}> = [
  { id: 'flower', emoji: '💐', label: '鲜花', burst: '撒花!' },
  { id: 'cheers', emoji: '🍻', label: '干杯', burst: '干杯!' },
  { id: 'clock', emoji: '⏰', label: '闹钟', burst: '快点啦!' },
  { id: 'slipper', emoji: '🩴', label: '拖鞋', burst: '啪!' },
]

type Props = {
  player: PublicPlayerProfile | null
  onClose: () => void
  onSendProp?: (targetSeat: number, prop: TablePropKind) => void
  onOpenDirectMessage?: (userId: string) => void
  propCooldown?: boolean
}

export function PlayerCardModal({
  player,
  onClose,
  onSendProp,
  onOpenDirectMessage,
  propCooldown = false,
}: Props) {
  const authUser = readAuthUser()
  const [relation, setRelation] = useState<FriendRelation | null>(null)
  const [socialBusy, setSocialBusy] = useState(false)
  const [socialNotice, setSocialNotice] = useState('')

  const canSocialWithTarget = Boolean(
    authUser &&
      player?.userId &&
      !player.isBot &&
      player.userId !== authUser.userId &&
      typeof api.getFriendRelation === 'function',
  )

  useEffect(() => {
    setSocialNotice('')
    if (!canSocialWithTarget || !player?.userId) {
      setRelation(null)
      return
    }
    let cancelled = false
    void api
      .getFriendRelation(player.userId)
      .then((rel) => {
        if (!cancelled) setRelation(rel)
      })
      .catch(() => {
        if (!cancelled) setRelation(null)
      })
    return () => {
      cancelled = true
    }
  }, [canSocialWithTarget, player?.userId])

  if (!player) {
    return null
  }

  const avatarSrc = avatarImageSrc(player.avatar)
  const initial = player.nickname ? player.nickname.trim().charAt(0).toUpperCase() : '雀'
  const lvClass = levelClassName(player.level)
  const canSendProp = Boolean(onSendProp && typeof player.seatIndex === 'number')

  const handleAddFriend = async () => {
    if (!player.userId || socialBusy) return
    setSocialBusy(true)
    setSocialNotice('')
    try {
      const res = await api.sendFriendRequest(player.userId)
      if (res.autoAccepted) {
        setRelation('friend')
        setSocialNotice('已互为好友')
      } else {
        setRelation('outgoing_pending')
        setSocialNotice('好友申请已发送')
      }
    } catch (err) {
      setSocialNotice(err instanceof Error ? err.message : '发送失败')
    } finally {
      setSocialBusy(false)
    }
  }

  return (
    <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="玩家信息" onClick={onClose}>
      <div className={`df-modal-panel df-player-card-modal ${lvClass}`} onClick={(event) => event.stopPropagation()}>
        <button type="button" className="df-icon-close df-player-card-close" aria-label="关闭玩家信息" onClick={onClose}>
          <X size={18} />
        </button>

        <div className="df-player-card-body">
          <span className={`df-profile-avatar-ring df-player-card-avatar ${lvClass}`}>
            {avatarSrc ? <img src={avatarSrc} alt={player.nickname} draggable={false} /> : <b>{initial}</b>}
          </span>
          <h3 className="df-player-card-name">{player.nickname}</h3>
          {player.level ? <LevelBadge level={player.level} title={player.title} showTitle size="md" /> : null}
          {player.badges && player.badges.length > 0 ? (
            <div className="df-card-badges-row" aria-label="已点亮成就徽章">
              {player.badges.map((badge) => (
                <span key={badge.id} className={`df-card-badge-chip ${achievementTierClass(badge.tier)}`} title={badge.name}>
                  <AchievementIcon id={badge.id} tier={badge.tier} size={28} />
                </span>
              ))}
              {player.badgeCount ? <em className="df-card-badge-count">{player.badgeCount}/12</em> : null}
            </div>
          ) : null}
        </div>

        {/* 严格互斥：已是好友只显示「发私聊」；未成为好友只显示「添加好友」；游客/人机不显示 */}
        {canSocialWithTarget && relation ? (
          <div className="df-player-social-actions">
            {relation === 'friend' ? (
              onOpenDirectMessage ? (
                <button
                  type="button"
                  className="df-btn df-btn-primary"
                  onClick={() => {
                    onClose()
                    onOpenDirectMessage(player.userId!)
                  }}
                >
                  <MessageSquare size={14} aria-hidden="true" />
                  <span>发私聊</span>
                </button>
              ) : null
            ) : relation === 'outgoing_pending' ? (
              <button type="button" className="df-btn df-btn-secondary" disabled>
                <UserCheck size={14} aria-hidden="true" />
                <span>已发送申请</span>
              </button>
            ) : relation !== 'self' ? (
              <button
                type="button"
                className="df-btn df-btn-primary"
                disabled={socialBusy}
                onClick={() => void handleAddFriend()}
              >
                <UserPlus size={14} aria-hidden="true" />
                <span>{socialBusy ? '发送中…' : '添加好友'}</span>
              </button>
            ) : null}
            {socialNotice ? <small className="df-player-social-notice">{socialNotice}</small> : null}
          </div>
        ) : null}

        {canSendProp ? (
          <div className="df-prop-picker" role="group" aria-label="互动道具">
            {TABLE_PROP_OPTIONS.map((item) => (
              <button
                key={item.id}
                type="button"
                className="df-prop-btn"
                disabled={propCooldown}
                aria-label={`送出${item.label}`}
                onClick={() => {
                  onSendProp?.(player.seatIndex!, item.id)
                  onClose()
                }}
              >
                <span className="df-prop-emoji" aria-hidden="true">
                  {item.emoji}
                </span>
                <span>{item.label}</span>
              </button>
            ))}
          </div>
        ) : null}
      </div>
    </div>
  )
}

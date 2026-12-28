import { Bot, Crown, UserPlus, X } from 'lucide-react'
import { avatarImageSrc, avatarName } from './dongfeng/avatars'
import { LevelBadge } from './dongfeng/LevelBadge'
import { levelClassName } from './dongfeng/levels'
import type { Seat } from '../types/protocol'

type Props = {
  seat: Seat
  seatIndex?: number
  isSelf?: boolean
  selectable?: boolean
  canTransferOwner?: boolean
  canManageBots?: boolean
  onSelect?: (seatIndex: number) => void
  onTransferOwner?: (seatIndex: number) => void
  onAddBot?: (seatIndex: number) => void
  onRemoveBot?: (seatIndex: number) => void
  onInspect?: (seat: Seat) => void
}

const WIND_LABELS = ['东', '南', '西', '北']

export function SeatCard({
  seat,
  seatIndex,
  isSelf = false,
  selectable = false,
  canTransferOwner = false,
  canManageBots = false,
  onSelect,
  onTransferOwner,
  onAddBot,
  onRemoveBot,
  onInspect,
}: Props) {
  const index = seatIndex ?? seat.seatIndex ?? seat.index ?? 0
  const wind = WIND_LABELS[index] ?? String(index + 1)
  const initial = seat.nickname ? seat.nickname.trim().charAt(0).toUpperCase() : ''
  const avatarSrc = avatarImageSrc(seat.avatar)
  const canPickSeat = selectable && !seat.playerId && Boolean(onSelect)
  const showAddBot = canManageBots && !seat.playerId && Boolean(onAddBot)
  const showRemoveBot = canManageBots && Boolean(seat.isBot) && Boolean(onRemoveBot)
  const showTransfer = canTransferOwner && Boolean(seat.playerId) && !seat.isBot && !isSelf && !seat.owner && Boolean(onTransferOwner)
  const canInspect = Boolean(seat.playerId && !isSelf && onInspect)
  const lvClass = levelClassName(seat.level)

  return (
    <article
      className={[
        'seat-card',
        'df-wait-seat',
        `df-wait-seat-${index}`,
        seat.playerId ? 'occupied' : '',
        seat.owner ? 'owner' : '',
        isSelf ? 'is-self' : '',
        canPickSeat ? 'is-selectable' : '',
        canInspect ? 'is-inspectable' : '',
        lvClass,
      ]
        .filter(Boolean)
        .join(' ')}
      tabIndex={canInspect ? 0 : undefined}
      aria-label={canInspect ? `查看 ${seat.nickname ?? '玩家'} 信息` : undefined}
      title={canInspect ? '点击查看玩家信息' : undefined}
      onClick={canInspect ? () => onInspect?.(seat) : undefined}
      onKeyDown={
        canInspect
          ? (event) => {
              if (event.key === 'Enter' || event.key === ' ') {
                event.preventDefault()
                onInspect?.(seat)
              }
            }
          : undefined
      }
    >
      <div className="df-wait-seat-top">
        <span className="seat-index">座位 {index + 1}</span>
        <span className="df-wait-wind">{wind}</span>
      </div>

      <div className="df-wait-seat-body">
        <div
          className={
            seat.playerId
              ? `df-monogram df-monogram-${index}${avatarSrc ? ' has-photo' : ''}${lvClass ? ` ${lvClass}` : ''}`
              : 'df-monogram is-empty'
          }
          aria-hidden="true"
        >
          {seat.playerId ? (
            avatarSrc ? (
              <img src={avatarSrc} alt={avatarName(seat.avatar) ?? seat.nickname ?? ''} draggable={false} />
            ) : (
              initial
            )
          ) : (
            <UserPlus size={18} />
          )}
        </div>
        <div className="df-wait-seat-info">
          <strong>{seat.nickname ?? '空座位'}</strong>
          {seat.level ? <LevelBadge level={seat.level} title={seat.title} showTitle size="xs" /> : null}
          <span className={`df-seat-status ${seat.online ? 'is-online' : seat.playerId ? 'is-offline' : 'is-empty'}`}>
            <i aria-hidden="true" />
            {seat.online ? '在线' : seat.playerId ? '离线' : '待加入'}
          </span>
        </div>
      </div>

      <div className="df-wait-seat-badges">
        {isSelf ? <span className="df-self-seat-badge">我</span> : null}
        {seat.isBot ? (
          <span className="df-bot-seat-badge">
            <Bot size={11} aria-hidden="true" />
            人机
          </span>
        ) : null}
        {seat.owner ? (
          <em className="df-owner-badge">
            <Crown size={11} aria-hidden="true" />
            房主
          </em>
        ) : null}
        {showAddBot ? (
          <button
            type="button"
            className="df-bot-add-btn"
            aria-label={`在座位 ${index + 1} 补充人机`}
            onClick={(event) => {
              event.stopPropagation()
              onAddBot?.(index)
            }}
          >
            <Bot size={11} aria-hidden="true" />
            补人机
          </button>
        ) : null}
        {showRemoveBot ? (
          <button
            type="button"
            className="df-bot-remove-btn"
            aria-label={`移除人机 ${seat.nickname ?? `座位 ${index + 1}`}`}
            onClick={(event) => {
              event.stopPropagation()
              onRemoveBot?.(index)
            }}
          >
            <X size={11} aria-hidden="true" />
            移除
          </button>
        ) : null}
        {canPickSeat ? (
          <button
            type="button"
            className="df-sit-btn"
            aria-label={`坐到座位 ${index + 1}`}
            onClick={(event) => {
              event.stopPropagation()
              onSelect?.(index)
            }}
          >
            换到这里
          </button>
        ) : null}
        {showTransfer ? (
          <button
            type="button"
            className="df-transfer-btn"
            aria-label={`转让房主给 ${seat.nickname ?? `座位 ${index + 1}`}`}
            onClick={(event) => {
              event.stopPropagation()
              onTransferOwner?.(index)
            }}
          >
            <Crown size={11} aria-hidden="true" />
            转让房主
          </button>
        ) : null}
      </div>
    </article>
  )
}

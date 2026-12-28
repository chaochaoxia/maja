import { useEffect, useState, type ReactNode, type RefObject } from 'react'
import { Volume2 } from 'lucide-react'
import { playRecordedVoice } from '../../lib/sound'
import { Compass } from './Compass'
import { DiscardArea } from './DiscardArea'
import { MeldGroups } from './MeldGroups'
import { PlayerAvatar } from './PlayerAvatar'
import type { PublicPlayerProfile } from './PlayerCardModal'
import type { DongfengTableModel, SeatDirection } from './types'

export type SeatChatBubble = {
  id: string
  text: string
  nickname: string
  hasVoice?: boolean
  audioUrl?: string
  audioDurationMs?: number
}

function formatVoiceSec(durationMs?: number): string {
  const sec = Math.max(1, Math.round((durationMs ?? 1000) / 1000))
  return `${sec}"`
}

export type ChatBubbleMap = Partial<Record<SeatDirection, SeatChatBubble>>

const COMPACT_LANDSCAPE_QUERY = '(orientation: landscape) and (max-height: 560px)'

function useCompactLandscape(): boolean {
  const [matches, setMatches] = useState(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return false
    }
    return window.matchMedia(COMPACT_LANDSCAPE_QUERY).matches
  })

  useEffect(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return
    }
    const media = window.matchMedia(COMPACT_LANDSCAPE_QUERY)
    const update = () => setMatches(media.matches)
    update()
    media.addEventListener?.('change', update)
    window.addEventListener('resize', update)
    return () => {
      media.removeEventListener?.('change', update)
      window.removeEventListener('resize', update)
    }
  }, [])

  return matches
}

type Props = {
  model: DongfengTableModel
  discardSlotRef?: RefObject<HTMLDivElement>
  showNames?: boolean
  holdLastDiscard?: boolean
  highlightTile?: string | null
  chatBubbles?: ChatBubbleMap
  onInspectPlayer?: (player: PublicPlayerProfile) => void
  children?: ReactNode
}

function ConcealedHand({ count, label, className }: { count: number; label: string; className: string }) {
  if (count <= 0) {
    return null
  }
  return (
    <div className={className} aria-label={label}>
      {Array.from({ length: count }, (_, index) => (
        <i key={index} />
      ))}
    </div>
  )
}

export function TableCloth({
  model,
  discardSlotRef,
  showNames = false,
  holdLastDiscard = false,
  highlightTile = null,
  chatBubbles,
  onInspectPlayer,
  children,
}: Props) {
  const compactLandscape = useCompactLandscape()
  const horizCols = 12
  const horizRows = 2
  const sideCols = compactLandscape ? 6 : 3
  const sideRows = compactLandscape ? 4 : 8

  return (
    <section className="df-felt" aria-label={model.caption}>
      <p className="df-wind">{model.windLabel}</p>

      {model.top.name ? (
        <div className="df-seat df-seat-top" data-seat-anchor="top">
          <PlayerAvatar
            name={model.top.name}
            score={model.top.score}
            avatar={model.top.avatar}
            level={model.top.level}
            title={model.top.title}
            badge={showNames ? undefined : model.top.badge}
            wind={model.top.wind}
            online={model.top.online}
            trustee={model.top.trustee}
            isDealer={model.top.isDealer}
            badgeFirst={!showNames}
            showName={showNames}
            currentTurn={model.top.currentTurn}
            toneIndex={2}
            onInspect={
              onInspectPlayer
                ? () =>
                    onInspectPlayer({
                      seatIndex: model.top.seatIndex,
                      nickname: model.top.name,
                      avatar: model.top.avatar,
                      level: model.top.level,
                      title: model.top.title,
                      badges: model.top.badges,
                      badgeCount: model.top.badgeCount,
                    })
                : undefined
            }
          />
          {chatBubbles?.top ? (
            chatBubbles.top.audioUrl ? (
              <button
                key={chatBubbles.top.id}
                type="button"
                className="df-chat-bubble df-chat-bubble-top is-voice-clip"
                aria-label={`播放 ${chatBubbles.top.nickname} 的语音`}
                onClick={() => playRecordedVoice(chatBubbles.top!.audioUrl!)}
              >
                <Volume2 size={12} aria-hidden="true" />
                <span className="df-voice-bubble-bars" aria-hidden="true"><i /><i /><i /><i /></span>
                <span>{formatVoiceSec(chatBubbles.top.audioDurationMs)}</span>
              </button>
            ) : (
              <div key={chatBubbles.top.id} className={chatBubbles.top.hasVoice ? 'df-chat-bubble df-chat-bubble-top is-voice' : 'df-chat-bubble df-chat-bubble-top'} role="status">
                {chatBubbles.top.hasVoice ? <Volume2 size={12} className="df-chat-bubble-voice-icon" aria-hidden="true" /> : null}
                <span>{chatBubbles.top.text}</span>
              </div>
            )
          ) : null}
        </div>
      ) : null}

      {model.left.name ? (
        <div className="df-corner df-corner-nw" data-seat-anchor="left">
          <PlayerAvatar
            name={model.left.name}
            score={model.left.score}
            avatar={model.left.avatar}
            level={model.left.level}
            title={model.left.title}
            badge={showNames ? undefined : model.left.badge}
            wind={model.left.wind}
            online={model.left.online}
            trustee={model.left.trustee}
            isDealer={model.left.isDealer}
            showName={showNames}
            currentTurn={model.left.currentTurn}
            toneIndex={3}
            onInspect={
              onInspectPlayer
                ? () =>
                    onInspectPlayer({
                      seatIndex: model.left.seatIndex,
                      nickname: model.left.name,
                      avatar: model.left.avatar,
                      level: model.left.level,
                      title: model.left.title,
                      badges: model.left.badges,
                      badgeCount: model.left.badgeCount,
                    })
                : undefined
            }
          />
          {chatBubbles?.left ? (
            chatBubbles.left.audioUrl ? (
              <button
                key={chatBubbles.left.id}
                type="button"
                className="df-chat-bubble df-chat-bubble-left is-voice-clip"
                aria-label={`播放 ${chatBubbles.left.nickname} 的语音`}
                onClick={() => playRecordedVoice(chatBubbles.left!.audioUrl!)}
              >
                <Volume2 size={12} aria-hidden="true" />
                <span className="df-voice-bubble-bars" aria-hidden="true"><i /><i /><i /><i /></span>
                <span>{formatVoiceSec(chatBubbles.left.audioDurationMs)}</span>
              </button>
            ) : (
              <div key={chatBubbles.left.id} className={chatBubbles.left.hasVoice ? 'df-chat-bubble df-chat-bubble-left is-voice' : 'df-chat-bubble df-chat-bubble-left'} role="status">
                {chatBubbles.left.hasVoice ? <Volume2 size={12} className="df-chat-bubble-voice-icon" aria-hidden="true" /> : null}
                <span>{chatBubbles.left.text}</span>
              </div>
            )
          ) : null}
        </div>
      ) : null}

      {model.right.name ? (
        <div className="df-corner df-corner-se" data-seat-anchor="right">
          <PlayerAvatar
            name={model.right.name}
            score={model.right.score}
            avatar={model.right.avatar}
            level={model.right.level}
            title={model.right.title}
            wind={model.right.wind}
            online={model.right.online}
            trustee={model.right.trustee}
            isDealer={model.right.isDealer}
            showName={showNames}
            currentTurn={model.right.currentTurn}
            toneIndex={1}
            onInspect={
              onInspectPlayer
                ? () =>
                    onInspectPlayer({
                      seatIndex: model.right.seatIndex,
                      nickname: model.right.name,
                      avatar: model.right.avatar,
                      level: model.right.level,
                      title: model.right.title,
                      badges: model.right.badges,
                      badgeCount: model.right.badgeCount,
                    })
                : undefined
            }
          />
          {chatBubbles?.right ? (
            chatBubbles.right.audioUrl ? (
              <button
                key={chatBubbles.right.id}
                type="button"
                className="df-chat-bubble df-chat-bubble-right is-voice-clip"
                aria-label={`播放 ${chatBubbles.right.nickname} 的语音`}
                onClick={() => playRecordedVoice(chatBubbles.right!.audioUrl!)}
              >
                <Volume2 size={12} aria-hidden="true" />
                <span className="df-voice-bubble-bars" aria-hidden="true"><i /><i /><i /><i /></span>
                <span>{formatVoiceSec(chatBubbles.right.audioDurationMs)}</span>
              </button>
            ) : (
              <div key={chatBubbles.right.id} className={chatBubbles.right.hasVoice ? 'df-chat-bubble df-chat-bubble-right is-voice' : 'df-chat-bubble df-chat-bubble-right'} role="status">
                {chatBubbles.right.hasVoice ? <Volume2 size={12} className="df-chat-bubble-voice-icon" aria-hidden="true" /> : null}
                <span>{chatBubbles.right.text}</span>
              </div>
            )
          ) : null}
        </div>
      ) : null}

      <div className="df-table-perspective">
        <div className="df-board">
          <div className="df-table-rim" aria-hidden="true" />
          <div className="df-cloth">
            <div className={model.top.melds.length > 0 ? 'df-above has-melds' : 'df-above'}>
              <ConcealedHand count={model.top.concealed} label="对家手牌" className="df-opp-hand df-opp-hand-across" />
              {model.top.melds.length > 0 ? (
                <div className="df-opp df-opp-top">
                  <MeldGroups groups={model.top.melds} highlightTile={highlightTile} />
                </div>
              ) : null}
            </div>

            <ConcealedHand count={model.left.concealed} label="上家手牌" className="df-opp-hand df-opp-hand-side df-opp-hand-left" />
            <ConcealedHand count={model.right.concealed} label="下家手牌" className="df-opp-hand df-opp-hand-side df-opp-hand-right" />

            <div className="df-opp df-opp-left">
              <MeldGroups groups={model.left.melds} flat highlightTile={highlightTile} />
            </div>
            <div className="df-opp df-opp-right">
              <MeldGroups groups={model.right.melds} flat highlightTile={highlightTile} />
            </div>

            <div className="df-river-frame" data-testid="center-desk">
              <DiscardArea
                className="df-discards df-discards-top"
                tiles={model.top.discards}
                columns={horizCols}
                rows={horizRows}
                flow="up-left"
                highlightLast={model.latestDiscardSeat === 'top'}
                highlightTile={highlightTile}
              />
              <DiscardArea
                className="df-discards df-discards-left"
                tiles={model.left.discards}
                columns={sideCols}
                rows={sideRows}
                flow="turn-left"
                highlightLast={model.latestDiscardSeat === 'left'}
                highlightTile={highlightTile}
              />
              <Compass
                countdown={model.countdown}
                centerValue={model.centerValue}
                caption={model.caption}
                captionDetail={model.captionDetail}
                activeDirection={model.activeDirection}
                winds={{
                  top: model.top.wind,
                  left: model.left.wind,
                  right: model.right.wind,
                  self: model.selfWind,
                }}
              />
              <DiscardArea
                className="df-discards df-discards-right"
                tiles={model.right.discards}
                columns={sideCols}
                rows={sideRows}
                flow="turn-right"
                highlightLast={model.latestDiscardSeat === 'right'}
                highlightTile={highlightTile}
              />
              <DiscardArea
                className="df-discards df-discards-bottom"
                tiles={model.self.discards}
                columns={horizCols}
                rows={horizRows}
                slotRef={discardSlotRef}
                holdLast={holdLastDiscard}
                highlightLast={model.latestDiscardSeat === 'self'}
                highlightTile={highlightTile}
              />
            </div>
          </div>
        </div>
      </div>

      {children}
    </section>
  )
}

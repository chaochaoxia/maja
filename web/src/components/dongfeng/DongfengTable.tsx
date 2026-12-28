import { useEffect, useMemo, useRef, useState, type ReactNode, type RefObject } from 'react'
import { Bot, LogOut, MessageSquareText, Palette, RotateCcw, Sparkles, Volume2, Wifi, WifiOff } from 'lucide-react'
import { useTheme } from '../../app/theme-context'
import '../../styles/dongfeng.css'
import { AchievementIcon, achievementTierClass, achievementTierLabel } from './AchievementIcon'
import { avatarImageSrc } from './avatars'
import { CallEffectOverlay } from './CallEffectOverlay'
import { ChatPanel } from './ChatPanel'
import { HoldToTalkButton } from './HoldToTalkButton'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'
import { PlayerCardModal, type PublicPlayerProfile } from './PlayerCardModal'
import { SelfHand } from './SelfHand'
import { SettingsModal } from './SettingsModal'
import { TableCloth, type ChatBubbleMap } from './TableCloth'
import { TablePropOverlay } from './TablePropOverlay'
import { Face, tileImage } from './tiles'
import type { AchievementUnlock, TableChatMessage, TableEffect, TablePropKind, TablePropMessage, TileWait } from '../../types/protocol'
import type { DongfengTableModel } from './types'

export type LiveAction = {
  label: string
  tone: 'gang' | 'peng' | 'hu' | 'pass'
}

export type LiveBanner = {
  roomLabel: string
  roundLabel: string
  ruleLabel?: string
  phaseText: string
  remainingLabel: string
  networkStatus: string
  countdownLabel?: string
  eventText?: string
}

export type TileFlyer = {
  tile: string
  x: number
  y: number
  w: number
  h: number
  tx: number
  ty: number
  tw: number
  th: number
  phase: 'start' | 'go'
}

type Props = {
  model: DongfengTableModel
  phoneRef?: RefObject<HTMLDivElement>
  discardSlotRef?: RefObject<HTMLDivElement>
  dealing?: boolean
  flyer?: TileFlyer | null
  onReset?: () => void
  onSelfTile?: (source: 'hand' | 'draw', index: number, element: HTMLElement) => void
  onFlyerEnd?: () => void
  banner?: LiveBanner
  actions?: LiveAction[]
  onAction?: (index: number) => void
  selfName?: string
  wildcardTile?: string
  extras?: ReactNode
  overlay?: ReactNode
  holdLastDiscard?: boolean
  waits?: TileWait[]
  discardWaits?: Record<string, TileWait[]>
  hintInitiallyOpen?: boolean
  chatBubbles?: ChatBubbleMap
  chatMessages?: TableChatMessage[]
  onSendChat?: (text: string, quick?: boolean) => void
  onSendVoice?: (clip: { audioUrl: string; durationMs: number }) => void
  activeEffect?: TableEffect | null
  selfSeat?: number
  effectSkippable?: boolean
  onSkipEffect?: () => void
  trusteeEnabled?: boolean
  onToggleTrustee?: (enabled: boolean) => void
  onFinishSoloMatch?: () => void
  activeProps?: TablePropMessage[]
  onSendProp?: (targetSeat: number, prop: TablePropKind) => void
  propCooldown?: boolean
  achievementToasts?: AchievementUnlock[]
}

const previewActions: LiveAction[] = [
  { label: '杠', tone: 'gang' },
  { label: '碰', tone: 'peng' },
  { label: '胡', tone: 'hu' },
  { label: '过', tone: 'pass' },
]

function detectCallStamp(eventText?: string): { text: string; tone: 'hu' | 'gang' | 'peng' } | null {
  if (!eventText) {
    return null
  }
  if (eventText.includes('自摸')) {
    return { text: '自摸', tone: 'hu' }
  }
  if (eventText.includes('点炮') || eventText.includes('胡')) {
    return { text: '胡', tone: 'hu' }
  }
  if (eventText.includes('杠')) {
    return { text: '杠', tone: 'gang' }
  }
  if (eventText.includes('碰')) {
    return { text: '碰', tone: 'peng' }
  }
  return null
}

export function DongfengTable({
  model,
  phoneRef,
  discardSlotRef,
  dealing,
  flyer,
  onReset,
  onSelfTile,
  onFlyerEnd,
  banner,
  actions,
  onAction,
  selfName,
  wildcardTile,
  extras,
  overlay,
  holdLastDiscard = false,
  waits,
  discardWaits,
  hintInitiallyOpen = false,
  chatBubbles,
  chatMessages = [],
  onSendChat,
  onSendVoice,
  activeEffect = null,
  selfSeat = 0,
  effectSkippable = false,
  onSkipEffect,
  trusteeEnabled,
  onToggleTrustee,
  onFinishSoloMatch,
  activeProps = [],
  onSendProp,
  propCooldown = false,
  achievementToasts = [],
}: Props) {
  const { vfxQuality } = useTheme()
  const waiting = waits ?? []
  const discardWaitEntries = useMemo(() => Object.entries(discardWaits ?? {}), [discardWaits])
  const tenpaiTiles = useMemo(() => new Set(discardWaitEntries.map(([tile]) => tile)), [discardWaitEntries])
  const hasAnyTenpai = waiting.length > 0 || discardWaitEntries.length > 0
  const [hintOpen, setHintOpen] = useState(hintInitiallyOpen && waiting.length > 0)
  const [raisedTile, setRaisedTile] = useState<string | null>(null)
  const [pendingWildDiscard, setPendingWildDiscard] = useState<{
    source: 'hand' | 'draw'
    index: number
    tile: string
    element: HTMLElement
  } | null>(null)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [inspectedPlayer, setInspectedPlayer] = useState<PublicPlayerProfile | null>(null)
  const [chatOpen, setChatOpen] = useState(false)
  const [unreadCount, setUnreadCount] = useState(0)
  const seenChatCountRef = useRef(chatMessages.length)
  const [stamp, setStamp] = useState<{ text: string; tone: 'hu' | 'gang' | 'peng'; key: number } | null>(null)
  const lastEventRef = useRef<string | undefined>(banner?.eventText)

  useEffect(() => {
    if (chatOpen) {
      seenChatCountRef.current = chatMessages.length
      setUnreadCount(0)
    } else if (chatMessages.length > seenChatCountRef.current) {
      setUnreadCount(chatMessages.length - seenChatCountRef.current)
    }
  }, [chatMessages.length, chatOpen])

  useEffect(() => {
    if (!hasAnyTenpai) {
      setHintOpen(false)
    }
  }, [hasAnyTenpai])

  useEffect(() => {
    if (!raisedTile) {
      return
    }
    const stillInHand =
      model.self.hand.some((card) => card.tile === raisedTile) || model.self.draw?.tile === raisedTile
    if (!stillInHand) {
      setRaisedTile(null)
    }
  }, [model.self.draw, model.self.hand, raisedTile])

  useEffect(() => {
    if (!model.self.currentTurn) {
      setPendingWildDiscard(null)
    }
  }, [model.self.currentTurn])

  const handleSelfTile = (source: 'hand' | 'draw', index: number, element: HTMLElement) => {
    const clickedTile = source === 'draw' ? model.self.draw?.tile : model.self.hand[index]?.tile
    if (wildcardTile && clickedTile === wildcardTile) {
      setPendingWildDiscard({ source, index, tile: clickedTile, element })
      return
    }
    onSelfTile?.(source, index, element)
  }

  useEffect(() => {
    const nextEvent = banner?.eventText
    if (nextEvent && nextEvent !== lastEventRef.current) {
      const detected = detectCallStamp(nextEvent)
      if (detected) {
        const key = Date.now()
        setStamp({ ...detected, key })
        const timer = window.setTimeout(() => {
          setStamp((current) => (current?.key === key ? null : current))
        }, 950)
        lastEventRef.current = nextEvent
        return () => window.clearTimeout(timer)
      }
    }
    lastEventRef.current = nextEvent
  }, [banner?.eventText])

  const shownActions = actions ?? previewActions
  const selfInitial = (selfName ?? '你').trim().charAt(0).toUpperCase()
  const selfAvatarSrc = avatarImageSrc(model.selfAvatar)
  const selfLvClass = levelClassName(model.selfLevel)
  const numericSelfScore = Number(model.selfScore)
  const selfNegative = !Number.isNaN(numericSelfScore) && numericSelfScore < 0
  const isOffline = banner?.networkStatus.includes('中断') ?? false
  const isTrustee = trusteeEnabled ?? Boolean(model.self.trustee)

  return (
    <main className="df-stage df-stage-table">
      <div className="df-phone" ref={phoneRef}>
        {banner ? (
          <header className="df-top df-live-head">
            <div className="df-hud-left">
              <span className="df-hud-pill df-hud-room">{banner.roomLabel}</span>
              {banner.ruleLabel ? <span className="df-hud-pill df-hud-rule">{banner.ruleLabel}</span> : null}
              <span className="df-hud-pill">{banner.roundLabel}</span>
              <span className={`df-hud-pill df-hud-net${isOffline ? ' is-offline' : ''}`}>
                {isOffline ? <WifiOff size={12} aria-hidden="true" /> : <Wifi size={12} aria-hidden="true" />}
                {banner.networkStatus}
              </span>
            </div>

            <div className="df-hud-center">
              <span className="df-hud-phase">{banner.phaseText}</span>
              <span className="df-hud-dot" aria-hidden="true">·</span>
              <span className="df-hud-remaining">{banner.remainingLabel}</span>
              {banner.countdownLabel ? <span className="df-hud-countdown">{banner.countdownLabel}</span> : null}
              {banner.eventText ? <span className="df-live-event">{banner.eventText}</span> : null}
            </div>
          </header>
        ) : (
          <header className="df-top df-demo-head">
            <div className="df-hud-left">
              <span className="df-brand-seal df-brand-seal-sm">
                <img src="/brand-icon.png" alt="塞狗红中" draggable={false} />
              </span>
              <span className="df-hud-pill">塞狗红中 · 3D 牌桌演示</span>
              <time className="df-hud-time">14:12</time>
            </div>
          </header>
        )}

        <TableCloth
          model={model}
          discardSlotRef={discardSlotRef}
          showNames={Boolean(banner)}
          holdLastDiscard={holdLastDiscard}
          highlightTile={raisedTile}
          chatBubbles={chatBubbles}
          onInspectPlayer={setInspectedPlayer}
        >
          <SelfHand
            melds={model.self.melds}
            hand={model.self.hand}
            draw={model.self.draw}
            dealing={dealing}
            acting={model.self.currentTurn}
            wildcardTile={wildcardTile}
            tenpaiTiles={tenpaiTiles}
            highlightTile={raisedTile}
            onRaiseTile={setRaisedTile}
            onTile={handleSelfTile}
          />
          {isTrustee && onToggleTrustee ? (
            <button
              type="button"
              className="df-trustee-banner"
              onClick={() => onToggleTrustee(false)}
            >
              <Bot size={15} aria-hidden="true" />
              <span>智能托管中 · 点击取消</span>
            </button>
          ) : null}
          {shownActions.length > 0 ? (
            <div className="df-actions">
              {shownActions.map((action, index) => (
                <button
                  key={`${action.tone}-${action.label}-${index}`}
                  type="button"
                  className={`df-act ${action.tone}`}
                  onClick={() => onAction?.(index)}
                >
                  <span>{action.label}</span>
                </button>
              ))}
            </div>
          ) : null}
        </TableCloth>

        {activeEffect ? (
          <CallEffectOverlay
            effect={activeEffect}
            selfSeat={selfSeat}
            quality={vfxQuality}
            skippable={effectSkippable}
            onSkip={onSkipEffect}
          />
        ) : stamp && vfxQuality !== 'off' ? (
          <div className={`df-event-stamp tone-${stamp.tone}`} aria-hidden="true">
            <span>{stamp.text}</span>
          </div>
        ) : null}

        {flyer ? (
          <img
            className={flyer.phase === 'go' ? 'df-flyer go' : 'df-flyer'}
            src={tileImage(flyer.tile)}
            alt=""
            style={{
              left: flyer.x,
              top: flyer.y,
              width: flyer.phase === 'go' ? flyer.tw : flyer.w,
              height: flyer.phase === 'go' ? flyer.th : flyer.h,
              transform: flyer.phase === 'go' ? `translate(${flyer.tx - flyer.x}px, ${flyer.ty - flyer.y}px) scale(0.92)` : 'translate(0, 0)',
            }}
            onTransitionEnd={(event) => {
              if (event.propertyName === 'transform' && flyer.phase === 'go') {
                onFlyerEnd?.()
              }
            }}
          />
        ) : null}

        {(() => {
          const previewWaits = raisedTile && discardWaits?.[raisedTile] ? discardWaits[raisedTile] : null
          const showPopover = Boolean(previewWaits) || (hintOpen && hasAnyTenpai)
          if (!showPopover) {
            return null
          }
          const activeList = previewWaits ?? waiting
          return (
            <section className="df-wait-hint" aria-label="听牌">
              <div className="df-wait-hint-title">
                <Sparkles size={13} aria-hidden="true" />
                {previewWaits && raisedTile ? (
                  <p className="df-wait-title-with-tile">
                    <span>打</span>
                    <Face tile={raisedTile} variant="mini" />
                    <span>听</span>
                  </p>
                ) : (
                  <p>{waiting.length > 0 ? '听牌' : '出牌听牌'}</p>
                )}
                <button
                  type="button"
                  className="df-wait-close"
                  aria-label="收起听牌提示"
                  onClick={() => {
                    setHintOpen(false)
                    setRaisedTile(null)
                  }}
                >
                  ×
                </button>
              </div>
              {activeList.length > 0 ? (
                <ul>
                  {activeList.map((wait) =>
                    wait.tile === '任意' ? (
                      <li key="any" className="is-any-wait">
                        <span className="df-wait-any-chip">任意</span>
                      </li>
                    ) : (
                      <li key={wait.tile}>
                        <Face tile={wait.tile} variant="mini" />
                        <span>
                          <b>
                            {wait.reason && wait.reason !== '平胡' ? `${wait.reason} ` : ''}
                            {wait.multiplier}倍
                          </b>
                          <em>剩{wait.remaining}张</em>
                        </span>
                      </li>
                    ),
                  )}
                </ul>
              ) : (
                <ul className="df-wait-discard-summary">
                  {discardWaitEntries.map(([discardTile, nextWaits]) => (
                    <li key={discardTile} className="df-wait-discard-row">
                      <span className="df-wait-discard-tag">
                        <i>打</i>
                        <Face tile={discardTile} variant="mini" />
                      </span>
                      <span className="df-wait-discard-arrow" aria-hidden="true">
                        听
                      </span>
                      <div className="df-wait-discard-targets">
                        {nextWaits.length === 1 && nextWaits[0].tile === '任意' ? (
                          <span className="df-wait-any-chip">任意</span>
                        ) : (
                          nextWaits.map((item) => (
                            <span key={item.tile} className="df-wait-mini-item">
                              <Face tile={item.tile} variant="mini" />
                              <em>剩{item.remaining}</em>
                            </span>
                          ))
                        )}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )
        })()}

        <footer className="df-dock">
          <div className={`df-dock-player${selfLvClass ? ` ${selfLvClass}` : ''}`}>
            {chatBubbles?.self ? (
              <div key={chatBubbles.self.id} className={chatBubbles.self.hasVoice ? 'df-chat-bubble df-chat-bubble-self is-voice' : 'df-chat-bubble df-chat-bubble-self'} role="status">
                {chatBubbles.self.hasVoice ? <Volume2 size={12} className="df-chat-bubble-voice-icon" aria-hidden="true" /> : null}
                <span>{chatBubbles.self.text}</span>
              </div>
            ) : null}
            <span className="df-avatar-slot" data-seat-anchor="self">
              <span
                className={`${model.self.currentTurn ? 'df-avatar df-avatar-self df-avatar-tone-0 is-turn' : 'df-avatar df-avatar-self df-avatar-tone-0'}${selfAvatarSrc ? ' has-photo' : ''}${selfLvClass ? ` ${selfLvClass}` : ''}`}
                role="img"
                aria-label={selfName ?? '自己'}
              >
                {selfAvatarSrc ? (
                  <img className="df-avatar-img" src={selfAvatarSrc} alt="" draggable={false} />
                ) : (
                  <span className="df-avatar-glyph" aria-hidden="true">
                    {selfInitial}
                  </span>
                )}
              </span>
              {model.selfIsDealer ? (
                <span className="df-dealer-seal" aria-hidden="true">
                  庄
                </span>
              ) : null}
              {model.selfWind ? (
                <span className="df-wind-pip" aria-hidden="true">
                  {model.selfWind}
                </span>
              ) : null}
              {isTrustee ? <em className="df-trustee-flag">托管</em> : null}
              {model.self.currentTurn ? <em className="df-turn-flag">出牌</em> : null}
            </span>
            <div className="df-dock-meta">
              <div className="df-dock-name-row">
                {selfName ? <span className="df-self-name">{selfName}</span> : <span className="df-self-name">本家</span>}
                <span className={selfNegative ? 'df-coins is-down' : 'df-coins'}>{model.selfScore}</span>
              </div>
              {model.selfLevel ? <LevelBadge level={model.selfLevel} title={model.selfTitle} showTitle size="xs" /> : null}
            </div>
          </div>

          <div className="df-tools">
            <button
              type="button"
              className={hasAnyTenpai ? 'bulb is-lit' : 'bulb'}
              disabled={!hasAnyTenpai}
              aria-pressed={hintOpen}
              aria-label={hasAnyTenpai ? '听牌提示' : '未听牌'}
              onClick={() => setHintOpen((open) => !open)}
            >
              <Sparkles size={14} aria-hidden="true" />
              {hasAnyTenpai ? (
                <span>
                  {waiting.length > 0
                    ? waiting.length === 1 && waiting[0].tile === '任意'
                      ? '听·任意'
                      : `听 ${waiting.length}`
                    : '听'}
                </span>
              ) : null}
            </button>
            {onToggleTrustee ? (
              <button
                type="button"
                className={isTrustee ? 'df-tool-pill is-active' : 'df-tool-pill'}
                aria-pressed={isTrustee}
                aria-label={isTrustee ? '取消托管' : '开启智能托管'}
                onClick={() => onToggleTrustee(!isTrustee)}
              >
                <Bot size={15} aria-hidden="true" />
                <span>{isTrustee ? '取消托管' : '托管'}</span>
              </button>
            ) : null}
            <button
              type="button"
              className="df-tool-pill df-chat-trigger"
              aria-label="打开聊天"
              aria-expanded={chatOpen}
              onClick={() => setChatOpen((open) => !open)}
            >
              <MessageSquareText size={15} aria-hidden="true" />
              <span>聊天</span>
              {unreadCount > 0 ? <em className="df-unread-dot" aria-hidden="true" /> : null}
            </button>
            <button type="button" className="df-tool-pill" aria-label="牌桌风格与规则" onClick={() => setSettingsOpen(true)}>
              <Palette size={15} aria-hidden="true" />
              <span>风格</span>
            </button>
            {onFinishSoloMatch ? (
              <button
                type="button"
                className="df-tool-pill df-tool-pill-danger"
                aria-label="结束牌局"
                onClick={onFinishSoloMatch}
              >
                <LogOut size={15} aria-hidden="true" />
                <span>结束</span>
              </button>
            ) : null}
          </div>
        </footer>

        {/* Placed after TableCloth in DOM so hand tile button indices stay deterministic */}
        {!banner && onReset ? (
          <div className="df-top-controls">
            <button type="button" className="df-top-btn df-skip" onClick={onReset}>
              <RotateCcw size={13} aria-hidden="true" />
              <span>重置牌局</span>
            </button>
          </div>
        ) : null}

        {extras ? <div className="df-live-extra">{extras}</div> : null}
        {onSendVoice ? (
          <div className="df-ptt-anchor">
            <HoldToTalkButton scope="table" onSent={onSendVoice} />
          </div>
        ) : null}
        {overlay}
        <TablePropOverlay propsList={activeProps} selfSeat={selfSeat} phoneRef={phoneRef} />
        {achievementToasts.length > 0 ? (
          <div className="df-ach-toast-stack" role="status" aria-live="polite" aria-label="成就解锁提醒">
            {achievementToasts.map((item) => (
              <div key={`${item.id}-${item.tier}`} className={`df-ach-toast ${achievementTierClass(item.tier)}`}>
                <AchievementIcon id={item.id} tier={item.tier} size={34} />
                <div className="df-ach-toast-copy">
                  <small>{item.upgraded ? '徽章升级' : '解锁新成就'}</small>
                  <strong>
                    {item.name} · {achievementTierLabel(item.tier)}
                  </strong>
                </div>
              </div>
            ))}
          </div>
        ) : null}
        <ChatPanel
          open={chatOpen}
          messages={chatMessages}
          onClose={() => setChatOpen(false)}
          onSend={(text, quick) => onSendChat?.(text, quick)}
        />
        <PlayerCardModal
          player={inspectedPlayer}
          onClose={() => setInspectedPlayer(null)}
          onSendProp={onSendProp}
          propCooldown={propCooldown}
        />
        <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
        {pendingWildDiscard ? (
          <div
            className="df-modal-backdrop"
            role="alertdialog"
            aria-modal="true"
            aria-label="确认打出红中"
            onClick={() => setPendingWildDiscard(null)}
          >
            <div className="df-modal-panel df-wild-confirm-panel" onClick={(event) => event.stopPropagation()}>
              <div className="df-wild-confirm-head">
                <Face tile={pendingWildDiscard.tile} variant="mini" />
                <div>
                  <h3>确认打出百变牌「红中」？</h3>
                  <p>红中为万能百变牌，打出后不可撤销（他家不可碰杠）。确认要打出红中冲击无红中翻倍吗？</p>
                </div>
              </div>
              <div className="df-modal-actions">
                <button
                  type="button"
                  className="df-btn df-btn-danger"
                  onClick={() => {
                    const target = pendingWildDiscard
                    setPendingWildDiscard(null)
                    onSelfTile?.(target.source, target.index, target.element)
                  }}
                >
                  确认打出红中
                </button>
                <button type="button" className="df-btn df-btn-ghost" onClick={() => setPendingWildDiscard(null)}>
                  取消保留
                </button>
              </div>
            </div>
          </div>
        ) : null}
      </div>
    </main>
  )
}

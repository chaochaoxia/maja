import type { ReactNode, RefObject } from 'react'
import '../../styles/dongfeng.css'
import { SelfHand } from './SelfHand'
import { TableCloth } from './TableCloth'
import { tileImage } from './tiles'
import type { DongfengTableModel } from './types'

export type LiveAction = {
  label: string
  tone: 'gang' | 'peng' | 'hu' | 'pass'
}

export type LiveBanner = {
  roomLabel: string
  roundLabel: string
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
  extras?: ReactNode
  overlay?: ReactNode
  holdLastDiscard?: boolean
}

const previewActions: LiveAction[] = [
  { label: '杠', tone: 'gang' },
  { label: '碰', tone: 'peng' },
  { label: '胡', tone: 'hu' },
  { label: '过', tone: 'pass' },
]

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
  extras,
  overlay,
  holdLastDiscard = false,
}: Props) {
  const shownActions = actions ?? previewActions
  return (
    <main className="df-stage">
      <div className="df-phone" ref={phoneRef}>
        {banner ? (
          <header className="df-top df-live-head">
            <span>{banner.roomLabel}</span>
            <span>{banner.roundLabel}</span>
            <span>{banner.networkStatus}</span>
            <span>{banner.phaseText}</span>
            <span>{banner.remainingLabel}</span>
            {banner.countdownLabel ? <span>{banner.countdownLabel}</span> : null}
            {banner.eventText ? <span className="df-live-event">{banner.eventText}</span> : null}
          </header>
        ) : (
          <header className="df-top">
            <span className="df-menu" aria-hidden="true" />
            <time>14:12</time>
            <button type="button" className="df-skip" onClick={onReset}>
              跳过<span>&gt;&gt;</span>
            </button>
          </header>
        )}

        <TableCloth model={model} discardSlotRef={discardSlotRef} showNames={Boolean(banner)} holdLastDiscard={holdLastDiscard}>
          <SelfHand melds={model.self.melds} hand={model.self.hand} draw={model.self.draw} dealing={dealing} acting={model.self.currentTurn} onTile={onSelfTile} />
          {shownActions.length > 0 ? (
            <div className="df-actions">
              {shownActions.map((action, index) => (
                <button key={`${action.tone}-${action.label}-${index}`} type="button" className={`df-act ${action.tone}`} onClick={() => onAction?.(index)}>
                  {action.label}
                </button>
              ))}
            </div>
          ) : null}
        </TableCloth>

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
              transform: flyer.phase === 'go' ? `translate(${flyer.tx - flyer.x}px, ${flyer.ty - flyer.y}px)` : 'translate(0, 0)',
            }}
            onTransitionEnd={(event) => {
              if (event.propertyName === 'transform' && flyer.phase === 'go') {
                onFlyerEnd?.()
              }
            }}
          />
        ) : null}

        <footer className="df-dock">
          <span className="df-avatar-slot">
            <span className={model.self.currentTurn ? 'df-avatar df-avatar-self is-turn' : 'df-avatar df-avatar-self'} role="img" aria-label={selfName ?? '自己'} />
            {model.self.currentTurn ? <em className="df-turn-flag">出牌</em> : null}
          </span>
          {selfName ? <span className="df-self-name">{selfName}</span> : null}
          <span className="df-coins">{model.selfScore}</span>
          <div className="df-tools" aria-hidden="true">
            <i className="bulb" />
            <i className="chart" />
            <i className="check" />
            <i className="more" />
          </div>
        </footer>
        {extras ? <div className="df-live-extra">{extras}</div> : null}
        {overlay}
      </div>
    </main>
  )
}

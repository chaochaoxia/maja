import type { ReactNode, RefObject } from 'react'
import { Compass } from './Compass'
import { DiscardArea } from './DiscardArea'
import { MeldGroups } from './MeldGroups'
import { PlayerAvatar } from './PlayerAvatar'
import type { DongfengTableModel } from './types'

type Props = {
  model: DongfengTableModel
  discardSlotRef?: RefObject<HTMLDivElement>
  showNames?: boolean
  holdLastDiscard?: boolean
  children?: ReactNode
}

function Wall({ count, className }: { count: number; className: string }) {
  return (
    <div className={className} aria-hidden="true">
      {Array.from({ length: count }, (_, index) => (
        <i key={index} />
      ))}
    </div>
  )
}

export function TableCloth({ model, discardSlotRef, showNames = false, holdLastDiscard = false, children }: Props) {
  return (
    <section className="df-felt" aria-label={model.caption}>
      <p className="df-wind">{model.windLabel}</p>
      <div className="df-side df-side-left">
        <Wall count={model.walls.left} className="df-wall df-wall-side" />
      </div>
      <div className="df-side df-side-right">
        <Wall count={model.walls.right} className="df-wall df-wall-side" />
      </div>
      {model.top.name ? (
        <div className="df-seat df-seat-top">
          <PlayerAvatar
            name={model.top.name}
            score={model.top.score}
            badge={showNames ? undefined : model.top.badge}
            badgeFirst={!showNames}
            showName={showNames}
            currentTurn={model.top.currentTurn}
          />
        </div>
      ) : null}

      <div className="df-board">
        <div className="df-cloth">
          <div className="df-above">
            <div className="df-opp-hand" aria-label="对家手牌">
              {Array.from({ length: model.top.concealed }, (_, index) => (
                <i key={index} />
              ))}
            </div>
            <div className="df-opp df-opp-top">
              <MeldGroups groups={model.top.melds} />
            </div>
          </div>
          {model.left.name ? (
            <div className="df-corner df-corner-nw">
              <PlayerAvatar name={model.left.name} score={model.left.score} badge={showNames ? undefined : model.left.badge} showName={showNames} currentTurn={model.left.currentTurn} />
            </div>
          ) : null}
          {model.right.name ? (
            <div className="df-corner df-corner-se">
              <PlayerAvatar name={model.right.name} score={model.right.score} showName={showNames} currentTurn={model.right.currentTurn} />
            </div>
          ) : null}
          <div className="df-opp df-opp-left">
            <MeldGroups groups={model.left.melds} flat />
          </div>
          <div className="df-opp df-opp-right">
            <MeldGroups groups={model.right.melds} flat />
          </div>
          <div className="df-river-frame" data-testid="center-desk">
            <DiscardArea className="df-discards df-discards-top" tiles={model.top.discards} columns={10} rows={4} flow="up-left" />
            <DiscardArea className="df-discards df-discards-left" tiles={model.left.discards} columns={4} rows={10} flow="turn-left" />
            <Compass
              countdown={model.countdown}
              centerValue={model.centerValue}
              caption={model.caption}
              captionDetail={model.captionDetail}
            />
            <DiscardArea className="df-discards df-discards-right" tiles={model.right.discards} columns={4} rows={10} flow="turn-right" />
            <DiscardArea
              className="df-discards df-discards-bottom"
              tiles={model.self.discards}
              columns={10}
              rows={4}
              slotRef={discardSlotRef}
              holdLast={holdLastDiscard}
            />
          </div>
        </div>
      </div>
      {children}
    </section>
  )
}

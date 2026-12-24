import { useEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from 'react'
import { playTileSelect } from '../../lib/sound'
import type { HandCard } from './types'
import { Face } from './tiles'

const DRAG_START_PX = 10
const SWIPE_DISCARD_PX = 36
const MAX_DRAG_PX = 68
const DISCARD_COOLDOWN_MS = 300

type Props = {
  melds: string[][]
  hand: HandCard[]
  draw: HandCard | null
  dealing?: boolean
  acting?: boolean
  wildcardTile?: string
  tenpaiTiles?: Set<string>
  highlightTile?: string | null
  onRaiseTile?: (tile: string | null) => void
  onTile?: (source: 'hand' | 'draw', index: number, element: HTMLElement) => void
}

type DragMeta = {
  pointerId: number
  source: 'hand' | 'draw'
  index: number
  id: string
  tile: string
  startX: number
  startY: number
  dragging: boolean
  offsetY: number
}

export function SelfHand({
  melds,
  hand,
  draw,
  dealing = false,
  acting = false,
  wildcardTile,
  tenpaiTiles,
  highlightTile,
  onRaiseTile,
  onTile,
}: Props) {
  const [raisedId, setRaisedId] = useState<string | null>(null)
  const [dragVisual, setDragVisual] = useState<{ id: string; offsetY: number } | null>(null)
  const dragRef = useRef<DragMeta | null>(null)
  const suppressClickRef = useRef(false)
  const lastDiscardAtRef = useRef(0)

  useEffect(() => {
    if (!acting) {
      setRaisedId(null)
      setDragVisual(null)
      dragRef.current = null
      onRaiseTile?.(null)
    }
  }, [acting, onRaiseTile])

  const isWildcard = (tile: string) => Boolean(wildcardTile && tile === wildcardTile)

  const commitDiscard = (source: 'hand' | 'draw', index: number, element: HTMLElement) => {
    const now = Date.now()
    if (now - lastDiscardAtRef.current < DISCARD_COOLDOWN_MS) {
      return
    }
    lastDiscardAtRef.current = now
    onRaiseTile?.(null)
    onTile?.(source, index, element)
  }

  const press = (source: 'hand' | 'draw', index: number, id: string, tile: string, element: HTMLElement) => {
    if (suppressClickRef.current) {
      suppressClickRef.current = false
      return
    }
    if (raisedId === id) {
      commitDiscard(source, index, element)
      return
    }
    setRaisedId(id)
    onRaiseTile?.(tile)
    playTileSelect()
  }

  const handlePointerDown = (
    event: ReactPointerEvent<HTMLButtonElement>,
    source: 'hand' | 'draw',
    index: number,
    id: string,
    tile: string,
  ) => {
    if (!acting || event.button > 0) {
      return
    }
    dragRef.current = {
      pointerId: event.pointerId,
      source,
      index,
      id,
      tile,
      startX: event.clientX,
      startY: event.clientY,
      dragging: false,
      offsetY: 0,
    }
    try {
      event.currentTarget.setPointerCapture?.(event.pointerId)
    } catch {
      // ignore synthetic pointer events without active pointer id
    }
  }

  const handlePointerMove = (event: ReactPointerEvent<HTMLButtonElement>) => {
    const active = dragRef.current
    if (!active || active.pointerId !== event.pointerId) {
      return
    }
    const dx = event.clientX - active.startX
    const dy = active.startY - event.clientY // positive when swiping upward
    if (!active.dragging) {
      // 只有明显向上滑且纵向位移大于横向位移才进入拖牌态，避免左右挑牌误触
      if (dy >= DRAG_START_PX && Math.abs(dy) > Math.abs(dx)) {
        active.dragging = true
        setRaisedId(active.id)
        onRaiseTile?.(active.tile)
        playTileSelect()
      } else {
        return
      }
    }
    const clamped = Math.max(0, Math.min(MAX_DRAG_PX, Math.round(dy)))
    active.offsetY = clamped
    setDragVisual({ id: active.id, offsetY: clamped })
  }

  const finishPointerDrag = (event: ReactPointerEvent<HTMLButtonElement>, cancelled: boolean) => {
    const active = dragRef.current
    if (!active || active.pointerId !== event.pointerId) {
      return
    }
    dragRef.current = null
    setDragVisual(null)
    try {
      event.currentTarget.releasePointerCapture?.(event.pointerId)
    } catch {
      // ignore
    }
    if (!active.dragging) {
      return
    }
    // 阻断紧随 pointerup 的模拟 click，避免重复触发
    suppressClickRef.current = true
    window.setTimeout(() => {
      suppressClickRef.current = false
    }, 60)

    if (!cancelled && active.offsetY >= SWIPE_DISCARD_PX) {
      commitDiscard(active.source, active.index, event.currentTarget)
    }
  }

  const renderTileButton = (card: HandCard, source: 'hand' | 'draw', index: number) => {
    const wild = isWildcard(card.tile)
    const canTenpai = acting && Boolean(tenpaiTiles?.has(card.tile))
    const isDragging = dragVisual?.id === card.id
    const dragOffset = isDragging ? dragVisual.offsetY : 0
    const swipeReady = isDragging && dragOffset >= SWIPE_DISCARD_PX
    const isRaised = raisedId === card.id

    return (
      <button
        key={card.id}
        type="button"
        className={[
          'df-tile',
          source === 'draw' ? 'df-draw latest-draw' : '',
          source === 'draw' && dealing ? 'is-dealing' : '',
          isRaised ? 'is-raised' : '',
          isDragging ? 'is-dragging' : '',
          swipeReady ? 'is-swipe-ready' : '',
          wild ? 'is-wildcard' : '',
          canTenpai ? 'is-tenpai-discard' : '',
        ]
          .filter(Boolean)
          .join(' ')}
        style={isDragging ? { transform: `translateY(${-dragOffset}px) scale(1.04)` } : undefined}
        aria-label={card.tile}
        title={wild ? '红中为百变牌，打出需二次确认' : undefined}
        onPointerDown={(event) => handlePointerDown(event, source, index, card.id, card.tile)}
        onPointerMove={handlePointerMove}
        onPointerUp={(event) => finishPointerDrag(event, false)}
        onPointerCancel={(event) => finishPointerDrag(event, true)}
        onClick={(event) => press(source, index, card.id, card.tile, event.currentTarget)}
      >
        <Face tile={card.tile} variant="stand" />
        {wild ? (
          <span className="df-wild-badge" aria-hidden="true">
            赖
          </span>
        ) : null}
        {canTenpai ? (
          <span className="df-tenpai-pip" aria-hidden="true">
            听
          </span>
        ) : null}
        {source === 'hand' && card.lack ? <span className="df-lack">条</span> : null}
        {acting && (isRaised || isDragging) ? (
          <span className={swipeReady ? 'df-tile-confirm is-ready' : 'df-tile-confirm'} aria-hidden="true">
            {swipeReady ? '松手打出' : '打出'}
          </span>
        ) : null}
      </button>
    )
  }

  return (
    <div className={acting ? 'df-rack is-acting' : 'df-rack'}>
      {acting ? <p className="df-turn-tip">轮到你出牌</p> : null}

      <div className="df-rack-rail">
        {melds.length > 0 ? (
          <div className="df-melds">
            {melds.map((group, groupIndex) => (
              <div key={`${group.join('-')}-${groupIndex}`} className="df-meld">
                {group.map((tile, index) => (
                  <span
                    key={`${tile}-${index}`}
                    className={highlightTile && tile === highlightTile ? 'df-meld-tile is-match-highlight' : 'df-meld-tile'}
                  >
                    <Face tile={tile} variant="flat" />
                  </span>
                ))}
              </div>
            ))}
          </div>
        ) : null}

        <div className="df-hand">
          {hand.map((card, index) => renderTileButton(card, 'hand', index))}
          {draw ? renderTileButton(draw, 'draw', 0) : null}
        </div>
      </div>
    </div>
  )
}

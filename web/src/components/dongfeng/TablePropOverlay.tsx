import { useEffect, useState, type RefObject } from 'react'
import type { TablePropMessage } from '../../types/protocol'
import { TABLE_PROP_OPTIONS } from './PlayerCardModal'
import type { SeatDirection } from './types'

type Props = {
  propsList: TablePropMessage[]
  selfSeat: number
  phoneRef?: RefObject<HTMLDivElement>
}

type FlightVisual = {
  id: string
  emoji: string
  burst: string
  prop: TablePropMessage['prop']
  x: number
  y: number
  scale: number
  rotate: number
  impacted: boolean
}

function seatToDirection(selfSeat: number, seat: number): SeatDirection {
  const dist = (seat - selfSeat + 4) % 4
  if (dist === 0) return 'self'
  if (dist === 1) return 'right'
  if (dist === 2) return 'top'
  return 'left'
}

function fallbackPoint(dir: SeatDirection, width: number, height: number): { x: number; y: number } {
  switch (dir) {
    case 'self':
      return { x: width * 0.14, y: height * 0.92 }
    case 'right':
      return { x: width * 0.88, y: height * 0.54 }
    case 'top':
      return { x: width * 0.5, y: height * 0.14 }
    case 'left':
      return { x: width * 0.12, y: height * 0.34 }
  }
}

function resolveAnchorPoint(
  phone: HTMLElement | null,
  dir: SeatDirection,
): { x: number; y: number } {
  const width = phone?.clientWidth || 390
  const height = phone?.clientHeight || 844
  if (!phone) {
    return fallbackPoint(dir, width, height)
  }
  const hostBox = phone.getBoundingClientRect()
  const anchor = phone.querySelector<HTMLElement>(`[data-seat-anchor="${dir}"]`)
  if (!anchor) {
    return fallbackPoint(dir, width, height)
  }
  const rect = anchor.getBoundingClientRect()
  if (rect.width === 0 && rect.height === 0) {
    return fallbackPoint(dir, width, height)
  }
  return {
    x: rect.left - hostBox.left + rect.width / 2,
    y: rect.top - hostBox.top + rect.height / 2,
  }
}

function PropFlightItem({
  item,
  selfSeat,
  phoneRef,
}: {
  item: TablePropMessage
  selfSeat: number
  phoneRef?: RefObject<HTMLDivElement>
}) {
  const meta = TABLE_PROP_OPTIONS.find((opt) => opt.id === item.prop) ?? TABLE_PROP_OPTIONS[0]
  const [visual, setVisual] = useState<FlightVisual | null>(null)

  useEffect(() => {
    const phone = phoneRef?.current ?? null
    const fromDir = seatToDirection(selfSeat, item.fromSeat)
    const toDir = seatToDirection(selfSeat, item.targetSeat)
    const p0 = resolveAnchorPoint(phone, fromDir)
    const p1 = resolveAnchorPoint(phone, toDir)
    const midX = (p0.x + p1.x) / 2
    const arcLift = Math.min(130, Math.max(58, Math.hypot(p1.x - p0.x, p1.y - p0.y) * 0.32))
    const ctrlY = Math.min(p0.y, p1.y) - arcLift

    const flightMs = 620
    const startAt = performance.now()
    let rafId = 0
    let disposed = false

    const tick = (now: number) => {
      if (disposed) {
        return
      }
      const rawT = Math.min(1, (now - startAt) / flightMs)
      // easeOutCubic
      const t = 1 - Math.pow(1 - rawT, 3)
      const inv = 1 - t
      const x = inv * inv * p0.x + 2 * inv * t * midX + t * t * p1.x
      const y = inv * inv * p0.y + 2 * inv * t * ctrlY + t * t * p1.y
      const spin = item.prop === 'slipper' ? rawT * 720 : item.prop === 'clock' ? Math.sin(rawT * 24) * 16 : rawT * 25
      const scale = rawT < 0.85 ? 0.9 + Math.sin(rawT * Math.PI) * 0.42 : 1.15

      setVisual({
        id: item.id,
        emoji: meta.emoji,
        burst: meta.burst,
        prop: item.prop,
        x,
        y,
        scale,
        rotate: spin,
        impacted: rawT >= 1,
      })

      if (rawT < 1) {
        rafId = window.requestAnimationFrame(tick)
      }
    }

    rafId = window.requestAnimationFrame(tick)
    return () => {
      disposed = true
      window.cancelAnimationFrame(rafId)
    }
  }, [item.fromSeat, item.id, item.prop, item.targetSeat, meta.burst, meta.emoji, phoneRef, selfSeat])

  if (!visual) {
    return null
  }

  return (
    <div
      className={`df-prop-flight is-${visual.prop}${visual.impacted ? ' is-impacted' : ''}`}
      style={{
        left: `${visual.x}px`,
        top: `${visual.y}px`,
      }}
      aria-hidden="true"
    >
      <span
        className="df-prop-flight-emoji"
        style={{
          transform: `translate(-50%, -50%) scale(${visual.scale}) rotate(${visual.rotate}deg)`,
        }}
      >
        {visual.emoji}
      </span>
      {visual.impacted ? <em className="df-prop-burst-label">{visual.burst}</em> : null}
    </div>
  )
}

export function TablePropOverlay({ propsList, selfSeat, phoneRef }: Props) {
  if (propsList.length === 0) {
    return null
  }
  return (
    <div className="df-prop-layer" aria-hidden="true">
      {propsList.map((item) => (
        <PropFlightItem key={item.id} item={item} selfSeat={selfSeat} phoneRef={phoneRef} />
      ))}
    </div>
  )
}

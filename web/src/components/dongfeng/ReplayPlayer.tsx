import { useEffect, useMemo, useRef, useState } from 'react'
import {
  AlertTriangle,
  ChevronLeft,
  ChevronRight,
  Clock3,
  Pause,
  Play,
  SkipBack,
  SkipForward,
  Sparkles,
  X,
} from 'lucide-react'
import type { AdminReplayFrame, AdminReplaySeatState, AdminRoundReplay } from '../../types/protocol'
import { avatarImageSrc } from './avatars'
import { Compass } from './Compass'
import { sortTiles } from './tileOrder'
import { Face } from './tiles'
import type { SeatDirection } from './types'

const WIND_LABELS = ['东', '南', '西', '北']
const SPEED_OPTIONS = [
  { label: '0.5x', ms: 1600 },
  { label: '1x', ms: 850 },
  { label: '2x', ms: 400 },
]

type Props = {
  replay: AdminRoundReplay
  onClose?: () => void
}

function formatTime(iso?: string): string {
  if (!iso) {
    return ''
  }
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) {
    return ''
  }
  return d.toLocaleTimeString('zh-CN', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function seatToRelativeDirection(seatIndex: number, perspectiveSeat: number): SeatDirection | undefined {
  if (seatIndex < 0 || seatIndex > 3) {
    return undefined
  }
  const offset = (seatIndex - perspectiveSeat + 4) % 4
  switch (offset) {
    case 0:
      return 'self'
    case 1:
      return 'right'
    case 2:
      return 'top'
    case 3:
      return 'left'
    default:
      return undefined
  }
}

function ReplaySeatBadge({
  seat,
  isDealer,
  isTurn,
  isError,
  isMainPerspective,
  onSelectPerspective,
}: {
  seat: AdminReplaySeatState
  isDealer: boolean
  isTurn: boolean
  isError: boolean
  isMainPerspective?: boolean
  onSelectPerspective?: () => void
}) {
  const src = avatarImageSrc(seat.avatar)
  const wind = WIND_LABELS[seat.seatIndex] ?? String(seat.seatIndex + 1)
  return (
    <button
      type="button"
      className={[
        'adm-tbl-player',
        isTurn ? 'is-turn' : '',
        isError ? 'is-error' : '',
        isMainPerspective ? 'is-perspective' : '',
      ]
        .filter(Boolean)
        .join(' ')}
      title={isMainPerspective ? '当前主视角' : `切换 ${seat.nickname} 为主视角`}
      onClick={onSelectPerspective}
    >
      <span className="adm-tbl-avatar">
        {src ? <img src={src} alt={seat.nickname} draggable={false} /> : <b>{seat.nickname.slice(0, 1)}</b>}
        <i className="adm-tbl-wind">{wind}</i>
        {isDealer ? <em className="adm-tbl-dealer">庄</em> : null}
      </span>
      <div className="adm-tbl-player-meta">
        <strong>{seat.nickname}</strong>
        <small>{(Array.isArray(seat.concealedTiles) ? seat.concealedTiles : []).length} 张</small>
      </div>
    </button>
  )
}

function ReplayOpenHand({
  seat,
  variant = 'mini',
  position,
}: {
  seat: AdminReplaySeatState
  variant?: 'mini' | 'flat'
  position: 'bottom' | 'top' | 'left' | 'right'
}) {
  const concealed = Array.isArray(seat.concealedTiles) ? seat.concealedTiles : []
  const melds = Array.isArray(seat.melds) ? seat.melds : []
  const sorted = sortTiles(concealed)
  const drawIdx = seat.latestDraw ? sorted.lastIndexOf(seat.latestDraw) : -1
  const vertical = position === 'left' || position === 'right'
  const meldsAfter = position === 'top' || position === 'right'

  const meldsNode =
    melds.length > 0 ? (
      <div className="adm-tbl-melds">
        {melds.map((group, gIdx) => {
          const grp = Array.isArray(group) ? group : []
          return (
            <span key={`${gIdx}-${grp.join('-')}`} className="adm-tbl-meld-group">
              {grp.map((tile, tIdx) => (
                <Face key={`${tile}-${tIdx}`} tile={tile} variant="mini" />
              ))}
            </span>
          )
        })}
      </div>
    ) : null

  const concealedNode = (
    <div className="adm-tbl-concealed">
      {sorted.map((tile, tIdx) => (
        <span
          key={`${tile}-${tIdx}`}
          className={tIdx === drawIdx ? 'adm-tile-wrap is-draw' : 'adm-tile-wrap'}
        >
          <Face tile={tile} variant={variant} />
        </span>
      ))}
    </div>
  )

  return (
    <div
      className={`adm-tbl-hand is-${position}${vertical ? ' is-vertical' : ''}`}
      aria-label={`${seat.nickname} 明牌手牌`}
    >
      {meldsAfter ? (
        <>
          {concealedNode}
          {meldsNode}
        </>
      ) : (
        <>
          {meldsNode}
          {concealedNode}
        </>
      )}
    </div>
  )
}

function ReplayDiscardRiver({
  seat,
  position,
  lastDiscardSeat,
  lastDiscardTile,
}: {
  seat: AdminReplaySeatState
  position: 'top' | 'bottom' | 'left' | 'right'
  lastDiscardSeat: number
  lastDiscardTile?: string
}) {
  const discards = Array.isArray(seat.discards) ? seat.discards : []
  return (
    <div className={`adm-tbl-river is-${position}`} aria-label={`${seat.nickname} 弃牌区`}>
      {discards.map((tile, dIdx) => {
        const isLatest =
          lastDiscardSeat === seat.seatIndex &&
          dIdx === discards.length - 1 &&
          lastDiscardTile === tile
        return (
          <span
            key={`${tile}-${dIdx}`}
            className={isLatest ? 'adm-tile-wrap is-latest-discard' : 'adm-tile-wrap'}
          >
            <Face tile={tile} variant="mini" />
          </span>
        )
      })}
    </div>
  )
}

export function ReplayPlayer({ replay, onClose }: Props) {
  const [step, setStep] = useState(0)
  const [playing, setPlaying] = useState(false)
  const [speedMs, setSpeedMs] = useState(850)
  const [perspectiveSeat, setPerspectiveSeat] = useState(0)
  const [logFilter, setLogFilter] = useState<'all' | 'rejected' | 'timeout'>('all')
  const activeLogRef = useRef<HTMLButtonElement | null>(null)

  const frames = Array.isArray(replay.frames) ? replay.frames : []
  const maxStep = Math.max(0, frames.length - 1)
  const clampedStep = Math.min(step, maxStep)
  const frame: AdminReplayFrame | undefined = frames[clampedStep]

  useEffect(() => {
    setStep(0)
    setPlaying(false)
    setPerspectiveSeat(0)
  }, [replay.roomCode, replay.roundIndex])

  useEffect(() => {
    if (!playing) {
      return
    }
    if (clampedStep >= maxStep) {
      setPlaying(false)
      return
    }
    const timer = window.setTimeout(() => {
      setStep((current) => Math.min(maxStep, current + 1))
    }, speedMs)
    return () => window.clearTimeout(timer)
  }, [clampedStep, maxStep, playing, speedMs])

  useEffect(() => {
    activeLogRef.current?.scrollIntoView?.({ block: 'nearest' })
  }, [clampedStep])

  const filteredFrames = useMemo(() => {
    const list = Array.isArray(replay.frames) ? replay.frames : []
    if (logFilter === 'rejected') {
      return list.filter((item) => !item.accepted)
    }
    if (logFilter === 'timeout') {
      return list.filter((item) => item.source === 'timeout')
    }
    return list
  }, [logFilter, replay.frames])

  if (!frame) {
    return null
  }

  const seats = Array.isArray(frame.seats) ? frame.seats : []
  const seatByIndex = (idx: number): AdminReplaySeatState =>
    seats.find((s) => s.seatIndex === idx) ?? {
      seatIndex: idx,
      nickname: `座位 ${idx + 1}`,
      concealedTiles: [],
      melds: [],
      discards: [],
    }

  const seatBottom = seatByIndex(perspectiveSeat)
  const seatRight = seatByIndex((perspectiveSeat + 1) % 4)
  const seatTop = seatByIndex((perspectiveSeat + 2) % 4)
  const seatLeft = seatByIndex((perspectiveSeat + 3) % 4)

  const isOccupied = (s: AdminReplaySeatState) =>
    Boolean(
      s.playerId ||
        (Array.isArray(s.concealedTiles) && s.concealedTiles.length > 0) ||
        (Array.isArray(s.discards) && s.discards.length > 0),
    )

  const perspectiveCandidates = [0, 1, 2, 3].map((idx) => seatByIndex(idx)).filter((s) => isOccupied(s))

  return (
    <section className="adm-replay-shell" aria-label="上帝视角录像回放">
      <header className="adm-replay-topbar">
        <div className="adm-replay-title">
          <strong>
            房号 {replay.joinCode || replay.roomCode} · 第 {replay.roundIndex} 局
          </strong>
          <span className={`adm-pill ${replay.ruleSet === 'hongzhong' ? 'is-gold' : ''}`}>
            {replay.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
          </span>
          <span className="adm-pill">余牌 {frame.wallRemaining}</span>
          {replay.rejectedCount > 0 ? (
            <span className="adm-pill is-danger">
              <AlertTriangle size={12} aria-hidden="true" />
              异常/拒绝 {replay.rejectedCount}
            </span>
          ) : null}
          {replay.timeoutCount > 0 ? (
            <span className="adm-pill is-warn">
              <Clock3 size={12} aria-hidden="true" />
              超时托管 {replay.timeoutCount}
            </span>
          ) : null}
        </div>
        {onClose ? (
          <button type="button" className="df-icon-close" aria-label="关闭录像" onClick={onClose}>
            <X size={17} />
          </button>
        ) : null}
      </header>

      <div className="adm-replay-body">
        <div className="adm-replay-stage">
          <div className={`adm-replay-banner${!frame.accepted ? ' is-rejected' : ''}`}>
            <span className="adm-replay-step-tag">
              第 {frame.step} / {maxStep} 步
            </span>
            <strong>{frame.description}</strong>
            {frame.timestamp ? <time>{formatTime(frame.timestamp)}</time> : null}
          </div>

          {perspectiveCandidates.length > 1 ? (
            <div className="adm-perspective-bar" role="group" aria-label="切换主视角">
              <span>主视角：</span>
              {perspectiveCandidates.map((s) => (
                <button
                  key={s.seatIndex}
                  type="button"
                  className={perspectiveSeat === s.seatIndex ? 'adm-perspective-btn is-active' : 'adm-perspective-btn'}
                  aria-pressed={perspectiveSeat === s.seatIndex}
                  onClick={() => setPerspectiveSeat(s.seatIndex)}
                >
                  {WIND_LABELS[s.seatIndex]} · {s.nickname}
                </button>
              ))}
            </div>
          ) : null}

          <div className="adm-mahjong-table" aria-label="上帝视角牌桌画面">
            <div className="adm-mahjong-felt">
              {/* 对家（顶部） */}
              <div className={`adm-tbl-zone adm-tbl-top${!isOccupied(seatTop) ? ' is-empty' : ''}`}>
                <div className="adm-tbl-top-bar">
                  <ReplaySeatBadge
                    seat={seatTop}
                    isDealer={frame.dealerSeatIndex === seatTop.seatIndex}
                    isTurn={frame.currentTurnSeatIndex === seatTop.seatIndex}
                    isError={frame.seatIndex === seatTop.seatIndex && !frame.accepted}
                    onSelectPerspective={() => setPerspectiveSeat(seatTop.seatIndex)}
                  />
                  <ReplayOpenHand seat={seatTop} variant="mini" position="top" />
                </div>
              </div>

              {/* 中间行：上家（左） + 弃牌河与中央罗盘 + 下家（右） */}
              <div className="adm-tbl-middle">
                <div className={`adm-tbl-zone adm-tbl-left${!isOccupied(seatLeft) ? ' is-empty' : ''}`}>
                  <ReplaySeatBadge
                    seat={seatLeft}
                    isDealer={frame.dealerSeatIndex === seatLeft.seatIndex}
                    isTurn={frame.currentTurnSeatIndex === seatLeft.seatIndex}
                    isError={frame.seatIndex === seatLeft.seatIndex && !frame.accepted}
                    onSelectPerspective={() => setPerspectiveSeat(seatLeft.seatIndex)}
                  />
                  <ReplayOpenHand seat={seatLeft} variant="mini" position="left" />
                </div>

                <div className="adm-tbl-center-arena">
                  <ReplayDiscardRiver
                    seat={seatTop}
                    position="top"
                    lastDiscardSeat={frame.lastDiscardSeat}
                    lastDiscardTile={frame.lastDiscardTile}
                  />

                  <div className="adm-tbl-center-mid">
                    <ReplayDiscardRiver
                      seat={seatLeft}
                      position="left"
                      lastDiscardSeat={frame.lastDiscardSeat}
                      lastDiscardTile={frame.lastDiscardTile}
                    />

                    <div className="adm-tbl-compass-wrap">
                      <Compass
                        countdown={String(frame.step)}
                        centerValue={String(frame.wallRemaining)}
                        caption="塞狗红中"
                        captionDetail={replay.ruleSet === 'hongzhong' ? '红中百变' : ''}
                        activeDirection={seatToRelativeDirection(frame.currentTurnSeatIndex, perspectiveSeat)}
                        winds={{
                          self: WIND_LABELS[seatBottom.seatIndex],
                          right: WIND_LABELS[seatRight.seatIndex],
                          top: WIND_LABELS[seatTop.seatIndex],
                          left: WIND_LABELS[seatLeft.seatIndex],
                        }}
                      />
                    </div>

                    <ReplayDiscardRiver
                      seat={seatRight}
                      position="right"
                      lastDiscardSeat={frame.lastDiscardSeat}
                      lastDiscardTile={frame.lastDiscardTile}
                    />
                  </div>

                  <ReplayDiscardRiver
                    seat={seatBottom}
                    position="bottom"
                    lastDiscardSeat={frame.lastDiscardSeat}
                    lastDiscardTile={frame.lastDiscardTile}
                  />
                </div>

                <div className={`adm-tbl-zone adm-tbl-right${!isOccupied(seatRight) ? ' is-empty' : ''}`}>
                  <ReplaySeatBadge
                    seat={seatRight}
                    isDealer={frame.dealerSeatIndex === seatRight.seatIndex}
                    isTurn={frame.currentTurnSeatIndex === seatRight.seatIndex}
                    isError={frame.seatIndex === seatRight.seatIndex && !frame.accepted}
                    onSelectPerspective={() => setPerspectiveSeat(seatRight.seatIndex)}
                  />
                  <ReplayOpenHand seat={seatRight} variant="mini" position="right" />
                </div>
              </div>

              {/* 本家（底部主视角） */}
              <div className={`adm-tbl-zone adm-tbl-bottom${!isOccupied(seatBottom) ? ' is-empty' : ''}`}>
                <ReplaySeatBadge
                  seat={seatBottom}
                  isDealer={frame.dealerSeatIndex === seatBottom.seatIndex}
                  isTurn={frame.currentTurnSeatIndex === seatBottom.seatIndex}
                  isError={frame.seatIndex === seatBottom.seatIndex && !frame.accepted}
                  isMainPerspective
                />
                <ReplayOpenHand seat={seatBottom} variant="flat" position="bottom" />
              </div>
            </div>
          </div>

          <div className="adm-replay-controls">
            <div className="adm-replay-btn-group">
              <button
                type="button"
                className="adm-ctrl-btn"
                aria-label="回到开局"
                disabled={clampedStep <= 0}
                onClick={() => {
                  setPlaying(false)
                  setStep(0)
                }}
              >
                <SkipBack size={15} />
              </button>
              <button
                type="button"
                className="adm-ctrl-btn"
                aria-label="上一步"
                disabled={clampedStep <= 0}
                onClick={() => {
                  setPlaying(false)
                  setStep((current) => Math.max(0, current - 1))
                }}
              >
                <ChevronLeft size={16} />
              </button>
              <button
                type="button"
                className="adm-ctrl-btn is-primary"
                aria-label={playing ? '暂停播放' : '自动播放'}
                onClick={() => {
                  if (clampedStep >= maxStep) {
                    setStep(0)
                    setPlaying(true)
                  } else {
                    setPlaying((prev) => !prev)
                  }
                }}
              >
                {playing ? <Pause size={15} /> : <Play size={15} />}
                <span>{playing ? '暂停' : '播放'}</span>
              </button>
              <button
                type="button"
                className="adm-ctrl-btn"
                aria-label="下一步"
                disabled={clampedStep >= maxStep}
                onClick={() => {
                  setPlaying(false)
                  setStep((current) => Math.min(maxStep, current + 1))
                }}
              >
                <ChevronRight size={16} />
              </button>
              <button
                type="button"
                className="adm-ctrl-btn"
                aria-label="跳到结尾"
                disabled={clampedStep >= maxStep}
                onClick={() => {
                  setPlaying(false)
                  setStep(maxStep)
                }}
              >
                <SkipForward size={15} />
              </button>
            </div>

            <input
              type="range"
              aria-label="录像进度条"
              className="adm-replay-slider"
              min={0}
              max={maxStep}
              value={clampedStep}
              onChange={(event) => {
                setPlaying(false)
                setStep(Number(event.target.value))
              }}
            />

            <div className="adm-speed-group" role="group" aria-label="播放倍速">
              {SPEED_OPTIONS.map((opt) => (
                <button
                  key={opt.label}
                  type="button"
                  className={speedMs === opt.ms ? 'adm-speed-btn is-active' : 'adm-speed-btn'}
                  onClick={() => setSpeedMs(opt.ms)}
                >
                  {opt.label}
                </button>
              ))}
            </div>
          </div>

          {replay.result ? (
            <div className="adm-replay-result-bar">
              <Sparkles size={14} aria-hidden="true" />
              <strong>
                {replay.result.isLiuju
                  ? '流局'
                  : `${(replay.result.winnerNames ?? []).join('、')} 胡牌${replay.result.patternLabel ? ` · ${replay.result.patternLabel}` : ''}${replay.result.multiplier ? ` ${replay.result.multiplier}×` : ''}`}
              </strong>
              {replay.result.scoreDeltas ? (
                <div className="adm-replay-deltas">
                  {Object.entries(replay.result.scoreDeltas).map(([name, delta]) => (
                    <span key={name} className={delta > 0 ? 'is-up' : delta < 0 ? 'is-down' : ''}>
                      {name} {delta > 0 ? `+${delta}` : delta}
                    </span>
                  ))}
                </div>
              ) : null}
            </div>
          ) : null}
        </div>

        <aside className="adm-replay-log-panel" aria-label="操作日志时间线">
          <div className="adm-log-filters">
            <button
              type="button"
              className={logFilter === 'all' ? 'is-active' : undefined}
              onClick={() => setLogFilter('all')}
            >
              全部 ({frames.length})
            </button>
            <button
              type="button"
              className={logFilter === 'rejected' ? 'is-active' : undefined}
              onClick={() => setLogFilter('rejected')}
            >
              异常 ({replay.rejectedCount})
            </button>
            <button
              type="button"
              className={logFilter === 'timeout' ? 'is-active' : undefined}
              onClick={() => setLogFilter('timeout')}
            >
              超时 ({replay.timeoutCount})
            </button>
          </div>

          <div className="adm-log-list">
            {filteredFrames.length === 0 ? (
              <p className="adm-empty-note">无匹配记录</p>
            ) : (
              filteredFrames.map((item) => {
                const isActive = item.step === clampedStep
                return (
                  <button
                    key={item.step}
                    ref={isActive ? activeLogRef : null}
                    type="button"
                    className={[
                      'adm-log-row',
                      isActive ? 'is-active' : '',
                      !item.accepted ? 'is-rejected' : '',
                      item.source === 'timeout' ? 'is-timeout' : '',
                    ]
                      .filter(Boolean)
                      .join(' ')}
                    onClick={() => {
                      setPlaying(false)
                      setStep(item.step)
                    }}
                  >
                    <span className="adm-log-seq">#{item.step}</span>
                    <span className="adm-log-text">{item.description}</span>
                    {item.timestamp ? <time>{formatTime(item.timestamp)}</time> : null}
                  </button>
                )
              })
            )}
          </div>
        </aside>
      </div>
    </section>
  )
}

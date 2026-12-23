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
import type { AdminReplayFrame, AdminRoundReplay } from '../../types/protocol'
import { sortTiles } from './tileOrder'
import { Face } from './tiles'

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

export function ReplayPlayer({ replay, onClose }: Props) {
  const [step, setStep] = useState(0)
  const [playing, setPlaying] = useState(false)
  const [speedMs, setSpeedMs] = useState(850)
  const [logFilter, setLogFilter] = useState<'all' | 'rejected' | 'timeout'>('all')
  const activeLogRef = useRef<HTMLButtonElement | null>(null)

  const frames = Array.isArray(replay.frames) ? replay.frames : []
  const maxStep = Math.max(0, frames.length - 1)
  const clampedStep = Math.min(step, maxStep)
  const frame: AdminReplayFrame | undefined = frames[clampedStep]

  useEffect(() => {
    setStep(0)
    setPlaying(false)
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

          <div className="adm-god-grid">
            {(Array.isArray(frame.seats) ? frame.seats : []).map((seat) => {
              const isTurn = frame.currentTurnSeatIndex === seat.seatIndex
              const isDealer = frame.dealerSeatIndex === seat.seatIndex
              const isActionSeat = frame.seatIndex === seat.seatIndex
              const concealedTiles = Array.isArray(seat.concealedTiles) ? seat.concealedTiles : []
              const melds = Array.isArray(seat.melds) ? seat.melds : []
              const discards = Array.isArray(seat.discards) ? seat.discards : []
              const sortedHand = sortTiles(concealedTiles)
              const hasPlayer = Boolean(seat.playerId || concealedTiles.length > 0 || discards.length > 0)
              return (
                <article
                  key={seat.seatIndex}
                  className={[
                    'adm-god-seat',
                    isTurn ? 'is-turn' : '',
                    isActionSeat && !frame.accepted ? 'is-error-seat' : '',
                    !hasPlayer ? 'is-empty' : '',
                  ]
                    .filter(Boolean)
                    .join(' ')}
                >
                  <div className="adm-god-seat-head">
                    <span className="adm-wind-badge">{WIND_LABELS[seat.seatIndex] ?? seat.seatIndex + 1}</span>
                    <strong>{seat.nickname}</strong>
                    {isDealer ? <em className="adm-dealer-tag">庄</em> : null}
                    {isTurn ? <em className="adm-turn-tag">行动</em> : null}
                    <small>{concealedTiles.length} 张</small>
                  </div>

                  <div className="adm-god-hand-row" aria-label={`${seat.nickname} 明牌手牌`}>
                    {melds.length > 0 ? (
                      <div className="adm-god-melds">
                        {melds.map((group, gIdx) => {
                          const grp = Array.isArray(group) ? group : []
                          return (
                            <span key={`${gIdx}-${grp.join('-')}`} className="adm-god-meld-group">
                              {grp.map((tile, tIdx) => (
                                <Face key={`${tile}-${tIdx}`} tile={tile} variant="mini" />
                              ))}
                            </span>
                          )
                        })}
                      </div>
                    ) : null}
                    <div className="adm-god-concealed">
                      {sortedHand.map((tile, tIdx) => (
                        <span
                          key={`${tile}-${tIdx}`}
                          className={
                            seat.latestDraw && tile === seat.latestDraw && tIdx === sortedHand.lastIndexOf(tile)
                              ? 'adm-tile-wrap is-draw'
                              : 'adm-tile-wrap'
                          }
                        >
                          <Face tile={tile} variant="mini" />
                        </span>
                      ))}
                    </div>
                  </div>

                  <div className="adm-god-discards" aria-label={`${seat.nickname} 弃牌区`}>
                    <span className="adm-god-section-label">弃牌 ({discards.length})</span>
                    <div className="adm-god-discard-list">
                      {discards.map((tile, dIdx) => {
                        const isLatest =
                          frame.lastDiscardSeat === seat.seatIndex &&
                          dIdx === discards.length - 1 &&
                          frame.lastDiscardTile === tile
                        return (
                          <span key={`${tile}-${dIdx}`} className={isLatest ? 'adm-tile-wrap is-latest-discard' : 'adm-tile-wrap'}>
                            <Face tile={tile} variant="mini" />
                          </span>
                        )
                      })}
                    </div>
                  </div>
                </article>
              )
            })}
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

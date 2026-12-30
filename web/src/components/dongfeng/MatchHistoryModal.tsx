import { useEffect, useState } from 'react'
import { Crown, History, Image as ImageIcon, RefreshCw, X } from 'lucide-react'
import * as api from '../../lib/api'
import type { MatchPosterOptions } from '../../lib/posterGenerator'
import type { UserMatchHistoryItem, UserMatchHistoryResponse } from '../../types/protocol'
import { MatchPosterModal } from './MatchPosterModal'

type Props = {
  open: boolean
  onClose: () => void
}

function formatShortTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function MatchHistoryModal({ open, onClose }: Props) {
  const [data, setData] = useState<UserMatchHistoryResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [posterOptions, setPosterOptions] = useState<MatchPosterOptions | null>(null)

  const loadHistory = async () => {
    setLoading(true)
    setError('')
    try {
      const resp = await api.fetchUserMatchHistory(30)
      setData(resp)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载历史战绩失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (!open) {
      return
    }
    void loadHistory()
  }, [open])

  if (!open) {
    return null
  }

  const openPoster = (item: UserMatchHistoryItem) => {
    setPosterOptions({
      summary: item.summary,
      ruleSet: item.ruleSet,
      roomCode: item.joinCode || item.roomCode,
      finishedAt: item.finishedAt,
    })
  }

  return (
    <>
      <div
        className="df-modal-backdrop"
        role="dialog"
        aria-modal="true"
        aria-label="历史战绩"
        onClick={onClose}
      >
        <div className="df-modal-panel df-history-modal" onClick={(event) => event.stopPropagation()}>
          <header className="df-modal-header">
            <div className="df-download-title">
              <History size={16} aria-hidden="true" />
              <h3>历史战绩</h3>
            </div>
            <div className="df-history-header-actions">
              <button
                type="button"
                className="df-icon-close"
                aria-label="刷新战绩"
                disabled={loading}
                onClick={() => void loadHistory()}
              >
                <RefreshCw size={15} className={loading ? 'df-spin-icon' : undefined} />
              </button>
              <button type="button" className="df-icon-close" aria-label="关闭历史战绩" onClick={onClose}>
                <X size={18} />
              </button>
            </div>
          </header>

          <div className="df-history-kpis">
            <div className="df-history-kpi">
              <small>完赛场次</small>
              <strong>{data?.totalMatches ?? 0}</strong>
            </div>
            <div className="df-history-kpi">
              <small>大赢家</small>
              <strong className="is-gold">{data?.totalWins ?? 0}</strong>
            </div>
            <div className="df-history-kpi">
              <small>累计净分</small>
              <strong className={(data?.totalScore ?? 0) < 0 ? 'is-down' : 'is-up'}>
                {(data?.totalScore ?? 0) > 0 ? `+${data?.totalScore}` : data?.totalScore ?? 0}
              </strong>
            </div>
            <div className="df-history-kpi">
              <small>单场最高</small>
              <strong className={(data?.bestScore ?? 0) < 0 ? 'is-down' : 'is-gold'}>
                {(data?.bestScore ?? 0) > 0 ? `+${data?.bestScore}` : data?.bestScore ?? 0}
              </strong>
            </div>
          </div>

          <div className="df-history-list-wrap">
            {loading && !data ? (
              <div className="df-updater-state">
                <RefreshCw size={20} className="df-spin-icon" aria-hidden="true" />
                <p>正在加载战绩…</p>
              </div>
            ) : error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : !data || data.items.length === 0 ? (
              <div className="df-updater-state">
                <p>暂无已完赛的好友房战绩</p>
              </div>
            ) : (
              <ul className="df-history-list">
                {data.items.map((item) => {
                  const scoreText = item.myScore > 0 ? `+${item.myScore}` : String(item.myScore)
                  const isChamp = item.myRank === 1
                  return (
                    <li key={item.roomCode} className={`df-history-item${isChamp ? ' is-champion' : ''}`}>
                      <div className="df-history-item-top">
                        <div className="df-history-item-meta">
                          <span className={item.ruleSet === 'hongzhong' ? 'df-history-rule is-hz' : 'df-history-rule'}>
                            {item.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'}
                          </span>
                          <span className="df-history-code">房号 {item.joinCode || item.roomCode}</span>
                          <span className="df-history-rounds">
                            {item.completedRounds || item.totalRounds}/{item.totalRounds}局
                          </span>
                          <span className="df-history-time">{formatShortTime(item.finishedAt)}</span>
                        </div>
                        <button
                          type="button"
                          className="df-history-poster-btn"
                          onClick={() => openPoster(item)}
                        >
                          <ImageIcon size={13} aria-hidden="true" />
                          <span>海报</span>
                        </button>
                      </div>

                      <div className="df-history-item-main">
                        <div className="df-history-my-stat">
                          <span className={`df-history-rank${isChamp ? ' is-first' : ''}`}>
                            {isChamp ? <Crown size={12} aria-hidden="true" /> : null}
                            第 {item.myRank || '-'} 名
                          </span>
                          <b className={item.myScore < 0 ? 'is-down' : item.myScore > 0 ? 'is-up' : undefined}>
                            {scoreText}
                          </b>
                          <small>
                            胡 {item.myHuCount} · 炮 {item.myDiscardLoss} · 胜 {item.myWinRounds}
                          </small>
                        </div>
                        <div className="df-history-players">
                          {item.summary.rankings.map((p) => (
                            <span key={p.nickname} className="df-history-player-chip">
                              <em>{p.nickname}</em>
                              <b className={p.score < 0 ? 'is-down' : p.score > 0 ? 'is-up' : undefined}>
                                {p.score > 0 ? `+${p.score}` : p.score}
                              </b>
                            </span>
                          ))}
                        </div>
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </div>
        </div>
      </div>

      <MatchPosterModal
        open={Boolean(posterOptions)}
        options={posterOptions}
        onClose={() => setPosterOptions(null)}
      />
    </>
  )
}

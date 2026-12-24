import { useCallback, useEffect, useState } from 'react'
import { Crown, Flame, RefreshCw, Sparkles, Trophy, Waves, X } from 'lucide-react'
import { fetchLeaderboard } from '../../lib/api'
import type { LeaderboardBoard, LeaderboardEntry } from '../../types/protocol'
import { avatarImageSrc } from './avatars'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'

type Props = {
  open: boolean
  onClose: () => void
}

function boardIcon(key: string) {
  switch (key) {
    case 'god':
      return <Crown size={14} aria-hidden="true" />
    case 'dianpao':
      return <Flame size={14} aria-hidden="true" />
    case 'hongzhong':
      return <Sparkles size={14} aria-hidden="true" />
    case 'draw':
      return <Waves size={14} aria-hidden="true" />
    default:
      return <Trophy size={14} aria-hidden="true" />
  }
}

function rankClass(rank: number) {
  if (rank === 1) return 'is-gold'
  if (rank === 2) return 'is-silver'
  if (rank === 3) return 'is-bronze'
  return ''
}

function renderRow(entry: LeaderboardEntry) {
  const avatarSrc = avatarImageSrc(entry.avatar)
  const lvClass = levelClassName(entry.level)
  const medal = rankClass(entry.rank)

  return (
    <li
      key={entry.userId}
      className={`df-lb-row${medal ? ` ${medal}` : ''}${entry.isSelf ? ' is-self' : ''}`}
    >
      <span className={`df-lb-rank${medal ? ` ${medal}` : ''}`}>
        {entry.rank <= 3 ? <Crown size={13} aria-hidden="true" /> : null}
        <b>{entry.rank}</b>
      </span>

      <span className={`df-lb-avatar${lvClass ? ` ${lvClass}` : ''}`}>
        {avatarSrc ? (
          <img src={avatarSrc} alt={entry.nickname} draggable={false} />
        ) : (
          <span>{entry.nickname.slice(0, 1) || '雀'}</span>
        )}
      </span>

      <div className="df-lb-info">
        <div className="df-lb-name-line">
          <strong>{entry.nickname}</strong>
          {entry.isSelf ? <em className="df-lb-self-tag">我</em> : null}
          {entry.level ? <LevelBadge level={entry.level} title={entry.title} size="xs" /> : null}
        </div>
        <small>{entry.secondary}</small>
      </div>

      <div className="df-lb-metric">
        <b>{entry.valueLabel}</b>
      </div>
    </li>
  )
}

export function LeaderboardModal({ open, onClose }: Props) {
  const [boards, setBoards] = useState<LeaderboardBoard[]>([])
  const [activeKey, setActiveKey] = useState<string>('god')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const resp = await fetchLeaderboard(20)
      const list = Array.isArray(resp.boards) ? resp.boards : []
      setBoards(list)
      if (list.length > 0 && !list.some((b) => b.key === activeKey)) {
        setActiveKey(list[0].key)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载排行榜失败')
    } finally {
      setLoading(false)
    }
  }, [activeKey])

  useEffect(() => {
    if (!open) {
      return
    }
    void load()
  }, [open, load])

  useEffect(() => {
    if (!open) {
      return
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        onClose()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [open, onClose])

  if (!open) {
    return null
  }

  const activeBoard = boards.find((b) => b.key === activeKey) ?? boards[0] ?? null

  return (
    <div
      className="df-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label="熟人趣味排行榜"
      onClick={onClose}
    >
      <div className="df-modal-panel df-lb-modal" onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-lb-title-wrap">
            <span className="df-lb-title-icon" aria-hidden="true">
              <Trophy size={16} />
            </span>
            <h2>熟人趣味榜</h2>
          </div>
          <div className="df-lb-head-actions">
            <button
              type="button"
              className="df-lb-refresh-btn"
              aria-label="刷新榜单"
              disabled={loading}
              onClick={() => void load()}
            >
              <RefreshCw size={15} className={loading ? 'is-spin' : undefined} aria-hidden="true" />
            </button>
            <button type="button" className="df-icon-close" aria-label="关闭排行榜" onClick={onClose}>
              <X size={18} aria-hidden="true" />
            </button>
          </div>
        </header>

        <div className="df-lb-shell">
          <nav className="df-lb-tabs" aria-label="排行榜分类">
            {boards.map((board) => {
              const isActive = activeBoard?.key === board.key
              return (
                <button
                  key={board.key}
                  type="button"
                  className={isActive ? 'df-lb-tab is-active' : 'df-lb-tab'}
                  aria-pressed={isActive}
                  onClick={() => setActiveKey(board.key)}
                >
                  {boardIcon(board.key)}
                  <span>{board.title}</span>
                </button>
              )
            })}
          </nav>

          <div className="df-lb-content">
            {activeBoard ? (
              <div className="df-lb-banner">
                <strong>{activeBoard.title}</strong>
                <span>{activeBoard.subtitle}</span>
              </div>
            ) : null}

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}

            {loading && boards.length === 0 ? (
              <div className="df-lb-empty">正在加载榜单数据…</div>
            ) : !activeBoard || activeBoard.entries.length === 0 ? (
              <div className="df-lb-empty">暂无上榜记录，快开一局抢占榜首吧</div>
            ) : (
              <ol className="df-lb-list">{activeBoard.entries.map(renderRow)}</ol>
            )}
          </div>
        </div>

        {activeBoard?.selfEntry ? (
          <footer className="df-lb-self-footer" aria-label="我的排名">
            <span>
              我的排名：<b>第 {activeBoard.selfEntry.rank} 名</b>
            </span>
            <em>
              {activeBoard.selfEntry.valueLabel} · {activeBoard.selfEntry.secondary}
            </em>
          </footer>
        ) : null}
      </div>
    </div>
  )
}

import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { DoorOpen, Palette, Plus, Sparkles, User, Users } from 'lucide-react'
import { writeSession } from '../app/session-context'
import { AvatarPicker } from '../components/dongfeng/AvatarPicker'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import { Face } from '../components/dongfeng/tiles'
import * as api from '../lib/api'
import type { RuleSet } from '../types/protocol'
import '../styles/dongfeng.css'

const rounds = [4, 8, 16]
const ruleSets: Array<{ id: RuleSet; title: string; desc: string }> = [
  { id: 'classic', title: '经典东风', desc: '136 张 · 碰杠点炮 · 翻码大番' },
  { id: 'hongzhong', title: '红中百变', desc: '112 张 · 红中万能 · 仅自摸扎8码' },
]
const HERO_TILES = ['1万', '中', '东', '发', '1筒']

export function JoinRoomPage() {
  const navigate = useNavigate()
  const [roomCode, setRoomCode] = useState('')
  const [nickname, setNickname] = useState('')
  const [totalRounds, setTotalRounds] = useState(8)
  const [ruleSet, setRuleSet] = useState<RuleSet>('classic')
  const [selectedAvatar, setSelectedAvatar] = useState('')
  const [takenAvatars, setTakenAvatars] = useState<string[]>([])
  const [joinOpen, setJoinOpen] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const normalizedRoomCode = useMemo(() => roomCode.trim(), [roomCode])
  const normalizedNickname = useMemo(() => nickname.trim(), [nickname])

  useEffect(() => {
    if (!joinOpen || !/^\d{6}$/.test(normalizedRoomCode)) {
      setTakenAvatars([])
      return
    }
    let fetchRoom: typeof api.getRoom | undefined
    try {
      fetchRoom = api.getRoom
    } catch {
      fetchRoom = undefined
    }
    if (typeof fetchRoom !== 'function') {
      setTakenAvatars([])
      return
    }
    let disposed = false
    fetchRoom(normalizedRoomCode)
      .then((room) => {
        if (disposed) {
          return
        }
        const used = (room.seats ?? [])
          .filter((seat) => Boolean(seat.playerId && seat.avatar))
          .map((seat) => seat.avatar as string)
        setTakenAvatars(used)
        setSelectedAvatar((current) => (current && used.includes(current) ? '' : current))
      })
      .catch(() => {
        if (!disposed) {
          setTakenAvatars([])
        }
      })
    return () => {
      disposed = true
    }
  }, [joinOpen, normalizedRoomCode])

  const handleJoin = async () => {
    if (!normalizedNickname) {
      setError('请填写昵称')
      return
    }
    if (!/^\d{6}$/.test(normalizedRoomCode)) {
      setError('请输入 6 位房号')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload = selectedAvatar
        ? { roomCode: normalizedRoomCode, nickname: normalizedNickname, avatar: selectedAvatar }
        : { roomCode: normalizedRoomCode, nickname: normalizedNickname }
      const result = await api.joinRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`)
    } catch (err) {
      const message = err instanceof Error ? err.message : '加入房间失败'
      setError(message === 'avatar already taken' ? '该头像已被同房玩家使用，请换一个或留空随机分配' : message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleSolo = async () => {
    if (!normalizedNickname) {
      setError('请填写昵称')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet } = {
        nickname: normalizedNickname,
        totalRounds,
      }
      if (selectedAvatar) {
        payload.avatar = selectedAvatar
      }
      if (ruleSet !== 'classic') {
        payload.ruleSet = ruleSet
      }
      const result = await api.createSoloMatch(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/table`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '单人游玩失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleCreate = async () => {
    if (!normalizedNickname) {
      setError('请填写昵称')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet } = {
        nickname: normalizedNickname,
        totalRounds,
      }
      if (selectedAvatar) {
        payload.avatar = selectedAvatar
      }
      if (ruleSet !== 'classic') {
        payload.ruleSet = ruleSet
      }
      const result = await api.createRoom(payload)
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`, {
        state: {
          createdRoom: true,
          totalRounds,
          nickname: normalizedNickname,
        },
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const codeDigits = Array.from({ length: 6 }, (_, index) => roomCode[index] ?? '')

  return (
    <main className="df-stage df-stage-shell">
      <div className="df-shell-bg" aria-hidden="true" />

      <header className="df-shell-nav">
        <div className="df-brand-pill">
          <span className="df-brand-seal">東</span>
          <div className="df-brand-copy">
            <strong>MAJA · 东风厅</strong>
            <small>私人麻将在线对战</small>
          </div>
        </div>
        <button type="button" className="df-nav-btn" onClick={() => setSettingsOpen(true)}>
          <Palette size={15} />
          <span>风格与规则</span>
        </button>
      </header>

      <section className="df-lobby-layout" aria-label="东风厅">
        <div className="df-lobby-hero">
          <div className="df-hero-plinth" aria-hidden="true">
            <div className="df-hero-table-disc" />
            <div className="df-hero-tiles">
              {HERO_TILES.map((tile, index) => (
                <div key={tile} className={`df-hero-tile df-hero-tile-${index}`}>
                  <Face tile={tile} variant="stand" />
                </div>
              ))}
            </div>
          </div>

          <div className="df-hero-copy">
            <span className="df-eyebrow-tag">SGMAJA · DONGFENG HALL</span>
            <h1>东风厅</h1>
            <p className="df-hero-desc">房号入座 · 自由选座 · 8 款抽象搞笑头像 · 翻码计分与听牌余张实时推演</p>
            <div className="df-hero-badges">
              <span>
                <Users size={13} />
                2–4 人自由选座
              </span>
              <span>
                <Sparkles size={13} />
                只碰杠不吃 · 翻码大番
              </span>
            </div>
          </div>
        </div>

        <form
          className="df-glass-card df-lobby-card"
          onSubmit={(event) => {
            event.preventDefault()
            void handleCreate()
          }}
        >
          <div className="df-card-heading">
            <h2>入座开局</h2>
            <p>填好昵称，可选一个抽象头像（不选则入局自动随机分配）</p>
          </div>

          <label className="df-field-group">
            <span>昵称</span>
            <div className="df-input-wrap">
              <User size={16} className="df-input-icon" aria-hidden="true" />
              <input
                aria-label="昵称"
                placeholder="请输入昵称"
                maxLength={16}
                value={nickname}
                onChange={(event) => setNickname(event.target.value)}
              />
            </div>
          </label>

          <AvatarPicker value={selectedAvatar} allowRandom compact disabled={submitting} onChange={setSelectedAvatar} />

          <fieldset className="df-rule-selector">
            <legend>玩法模式</legend>
            <div className="df-rule-pills">
              {ruleSets.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  className={ruleSet === item.id ? 'is-selected' : undefined}
                  aria-pressed={ruleSet === item.id}
                  onClick={() => setRuleSet(item.id)}
                >
                  <strong>{item.title}</strong>
                  <small>{item.desc}</small>
                </button>
              ))}
            </div>
          </fieldset>

          <fieldset className="df-round-selector">
            <legend>总局数</legend>
            <div className="df-round-pills">
              {rounds.map((count) => (
                <button
                  key={count}
                  type="button"
                  className={totalRounds === count ? 'is-selected' : undefined}
                  aria-pressed={totalRounds === count}
                  onClick={() => setTotalRounds(count)}
                >
                  <strong>{count} 局</strong>
                  <small>{count === 4 ? '快局' : count === 8 ? '经典' : '畅玩'}</small>
                </button>
              ))}
            </div>
          </fieldset>

          {!joinOpen && error ? (
            <p className="df-alert df-inline-alert" role="alert">
              {error}
            </p>
          ) : null}

          <div className="df-lobby-actions">
            <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
              <Plus size={17} aria-hidden="true" />
              创建房间
            </button>
            <div className="df-lobby-actions-row">
              <button
                type="button"
                className="df-btn df-btn-secondary"
                disabled={submitting}
                onClick={() => {
                  setError('')
                  setJoinOpen(true)
                }}
              >
                <DoorOpen size={16} aria-hidden="true" />
                加入房间
              </button>
              <button type="button" className="df-btn df-btn-ghost" disabled={submitting} onClick={() => void handleSolo()}>
                <Sparkles size={15} aria-hidden="true" />
                单人游玩
              </button>
            </div>
          </div>
        </form>
      </section>

      {joinOpen ? (
        <div
          className="df-modal-backdrop"
          onClick={() => {
            setJoinOpen(false)
            setError('')
          }}
        >
          <form
            className="df-modal-panel df-join-modal"
            onClick={(event) => event.stopPropagation()}
            onSubmit={(event) => {
              event.preventDefault()
              void handleJoin()
            }}
          >
            <div className="df-card-heading">
              <h2>加入房间</h2>
              <p>输入 6 位房号，已占用的头像将自动锁定不可选</p>
            </div>

            <label className="df-field-group df-code-field">
              <span>房号</span>
              <div className="df-code-box-wrap">
                <input
                  aria-label="房号"
                  className="df-code-hidden-input"
                  inputMode="numeric"
                  maxLength={6}
                  autoFocus
                  placeholder="6 位房号"
                  value={roomCode}
                  onChange={(event) => setRoomCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
                />
                <div className="df-code-slots" aria-hidden="true">
                  {codeDigits.map((digit, index) => (
                    <span
                      key={index}
                      className={[
                        'df-code-slot',
                        digit ? 'is-filled' : '',
                        index === roomCode.length ? 'is-caret' : '',
                      ]
                        .filter(Boolean)
                        .join(' ')}
                    >
                      {digit}
                    </span>
                  ))}
                </div>
              </div>
            </label>

            <AvatarPicker
              value={selectedAvatar}
              takenAvatars={takenAvatars}
              allowRandom
              compact
              disabled={submitting}
              onChange={setSelectedAvatar}
            />

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}

            <div className="df-modal-actions">
              <button type="submit" className="df-btn df-btn-primary" disabled={submitting}>
                加入
              </button>
              <button
                type="button"
                className="df-btn df-btn-ghost"
                onClick={() => {
                  setJoinOpen(false)
                  setError('')
                }}
              >
                取消
              </button>
            </div>
          </form>
        </div>
      ) : null}

      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </main>
  )
}

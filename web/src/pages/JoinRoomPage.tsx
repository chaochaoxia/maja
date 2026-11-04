import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { writeSession } from '../app/session-context'
import { createRoom, joinRoom } from '../lib/api'
import '../styles/dongfeng.css'

const rounds = [4, 8, 16]

export function JoinRoomPage() {
  const navigate = useNavigate()
  const [roomCode, setRoomCode] = useState('824613')
  const [nickname, setNickname] = useState('玩家一')
  const [totalRounds, setTotalRounds] = useState(8)
  const [error, setError] = useState('')

  const normalizedRoomCode = useMemo(() => roomCode.trim(), [roomCode])
  const normalizedNickname = useMemo(() => nickname.trim(), [nickname])
  const nicknameValue = normalizedNickname || '玩家一'

  const handleJoin = async () => {
    setError('')
    try {
      const result = await joinRoom({ roomCode: normalizedRoomCode || '824613', nickname: nicknameValue })
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加入房间失败')
    }
  }

  const handleCreate = async () => {
    setError('')
    try {
      const result = await createRoom({ nickname: nicknameValue, totalRounds })
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`, {
        state: {
          createdRoom: true,
          totalRounds,
          nickname: nicknameValue,
        },
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建房间失败')
    }
  }

  return (
    <main className="df-stage">
      <div className="df-phone">
        <header className="df-top">
          <span className="df-menu" aria-hidden="true" />
          <span>东风厅</span>
        </header>
        <section className="df-felt df-home" aria-label="东风厅">
          <form
            className="df-home-card"
            onSubmit={(event) => {
              event.preventDefault()
              void handleJoin()
            }}
          >
            <div className="df-home-brand">
              <span>SGMAJA</span>
              <h1>东风厅</h1>
              <p>房号入座 · 2 到 4 人</p>
            </div>

            <label className="df-home-field">
              <span>房号</span>
              <input aria-label="房号" inputMode="numeric" value={roomCode} onChange={(event) => setRoomCode(event.target.value)} />
            </label>
            <label className="df-home-field">
              <span>昵称</span>
              <input aria-label="昵称" value={nickname} onChange={(event) => setNickname(event.target.value)} />
            </label>

            <fieldset className="df-home-rounds">
              <legend>总局数</legend>
              <div>
                {rounds.map((count) => (
                  <button
                    key={count}
                    type="button"
                    className={totalRounds === count ? 'is-selected' : undefined}
                    aria-pressed={totalRounds === count}
                    onClick={() => setTotalRounds(count)}
                  >
                    {count} 局
                  </button>
                ))}
              </div>
            </fieldset>

            {error ? (
              <p className="df-alert" role="alert">
                {error}
              </p>
            ) : null}

            <div className="df-home-actions">
              <button type="submit" className="df-home-join">
                加入房间
              </button>
              <button type="button" className="df-home-create" onClick={() => void handleCreate()}>
                创建房间
              </button>
            </div>
          </form>
        </section>
        <footer className="df-dock">
          <span className="df-avatar df-avatar-self" role="img" aria-label="未入座" />
          <span className="df-home-wait">候场</span>
        </footer>
      </div>
    </main>
  )
}

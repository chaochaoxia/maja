import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { writeSession } from '../app/session-context'
import { createRoom, joinRoom } from '../lib/api'

export function JoinRoomPage() {
  const navigate = useNavigate()
  const [roomCode, setRoomCode] = useState('824613')
  const [nickname, setNickname] = useState('玩家一')
  const [totalRounds, setTotalRounds] = useState(8)
  const [error, setError] = useState('')

  const normalizedRoomCode = useMemo(() => roomCode.trim(), [roomCode])
  const normalizedNickname = useMemo(() => nickname.trim(), [nickname])

  const handleJoin = async () => {
    setError('')
    try {
      const result = await joinRoom({ roomCode: normalizedRoomCode || '824613', nickname: normalizedNickname || '玩家一' })
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加入房间失败')
    }
  }

  const handleCreate = async () => {
    setError('')
    try {
      const result = await createRoom({ nickname: normalizedNickname || '玩家一', totalRounds })
      writeSession({ playerId: result.playerId, playerToken: result.playerToken, roomCode: result.room.roomCode })
      navigate(`/room/${result.room.roomCode}/waiting`, {
        state: {
          createdRoom: true,
          totalRounds,
          nickname: normalizedNickname || '玩家一',
        },
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建房间失败')
    }
  }

  return (
    <main className="join-page shell-page">
      <div className="panel join-panel">
        <p className="eyebrow">岭南夜桌</p>
        <h1>潮汕麻将</h1>
        <p className="subcopy">2-4 人联机 · 房号进入 · 固定总局数</p>

        <label className="field">
          <span>房号</span>
          <input aria-label="房号" value={roomCode} onChange={(event) => setRoomCode(event.target.value)} />
        </label>

        <label className="field">
          <span>昵称</span>
          <input aria-label="昵称" value={nickname} onChange={(event) => setNickname(event.target.value)} />
        </label>

        <label className="field">
          <span>总局数</span>
          <select value={totalRounds} onChange={(event) => setTotalRounds(Number(event.target.value))}>
            <option value={4}>4 局</option>
            <option value={8}>8 局</option>
            <option value={16}>16 局</option>
          </select>
        </label>

        {error ? <p role="alert">{error}</p> : null}

        <div className="button-row">
          <button type="button" className="primary-button" onClick={handleJoin}>
            加入房间
          </button>
          <button type="button" className="secondary-button" onClick={handleCreate}>
            创建房间
          </button>
        </div>
      </div>
    </main>
  )
}

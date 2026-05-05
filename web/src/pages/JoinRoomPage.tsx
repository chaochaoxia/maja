import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { writeSession } from '../app/session-context'

export function JoinRoomPage() {
  const navigate = useNavigate()
  const [roomCode, setRoomCode] = useState('824613')
  const [nickname, setNickname] = useState('玩家一')
  const [totalRounds, setTotalRounds] = useState(8)

  const normalizedRoomCode = useMemo(() => roomCode.trim(), [roomCode])

  const handleJoin = () => {
    writeSession({ playerToken: 'mock-player-token', roomCode: normalizedRoomCode || '824613' })
    navigate(`/room/${normalizedRoomCode || '824613'}/waiting`)
  }

  const handleCreate = () => {
    writeSession({ playerToken: 'mock-player-token', roomCode: '824613' })
    navigate('/room/824613/waiting', {
      state: {
        createdRoom: true,
        totalRounds,
        nickname,
      },
    })
  }

  return (
    <main className="join-page shell-page">
      <div className="panel join-panel">
        <p className="eyebrow">岭南夜桌</p>
        <h1>潮汕麻将</h1>
        <p className="subcopy">四人联机 · 房号进入 · 固定总局数</p>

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

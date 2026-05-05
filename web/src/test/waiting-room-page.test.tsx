import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { WaitingRoomPage } from '../pages/WaitingRoomPage'

describe('WaitingRoomPage', () => {
  it('renders four seats and a start button', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByText('房号 824613')).toBeInTheDocument()
    expect(screen.getAllByText(/空座位|玩家一|林叔|阿强/).length).toBeGreaterThanOrEqual(4)
    expect(screen.getByRole('button', { name: '开始对局' })).toBeDisabled()
  })
})

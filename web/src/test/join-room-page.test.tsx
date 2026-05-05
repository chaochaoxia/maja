import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { JoinRoomPage } from '../pages/JoinRoomPage'

describe('JoinRoomPage', () => {
  it('renders room code and nickname inputs', () => {
    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    expect(screen.getByLabelText('房号')).toBeInTheDocument()
    expect(screen.getByLabelText('昵称')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '加入房间' })).toBeInTheDocument()
  })
})

import { createBrowserRouter } from 'react-router-dom'
import { App } from '../App'
import { JoinRoomPage } from '../pages/JoinRoomPage'
import { WaitingRoomPage } from '../pages/WaitingRoomPage'
import { TablePage } from '../pages/TablePage'

export const router = createBrowserRouter([
  {
    path: '/',
    element: <App />,
    children: [
      { index: true, element: <JoinRoomPage /> },
      { path: 'room/:roomCode/waiting', element: <WaitingRoomPage /> },
      { path: 'room/:roomCode/table', element: <TablePage /> },
    ],
  },
])

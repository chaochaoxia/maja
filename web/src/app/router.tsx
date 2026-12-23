import { createBrowserRouter } from 'react-router-dom'
import { App } from '../App'
import { WelcomePage } from '../pages/WelcomePage'
import { JoinRoomPage } from '../pages/JoinRoomPage'
import { WaitingRoomPage } from '../pages/WaitingRoomPage'
import { DongfengTablePage } from '../pages/DongfengTablePage'
import { AdminPage } from '../pages/AdminPage'
import { TablePage } from '../pages/TablePage'
import { matchEndExample, roundSettleExample } from '../pages/tableExamples'

export const router = createBrowserRouter([
  {
    path: '/',
    element: <App />,
    children: [
      { index: true, element: <WelcomePage /> },
      { path: 'lobby', element: <JoinRoomPage /> },
      { path: 'admin', element: <AdminPage /> },
      { path: 'room/:roomCode/waiting', element: <WaitingRoomPage /> },
      { path: 'room/:roomCode/table', element: <TablePage /> },
      { path: 'hall', element: <DongfengTablePage /> },
      { path: 'hall/home', element: <JoinRoomPage /> },
      { path: 'hall/settle', element: <TablePage state={roundSettleExample} example="settle" /> },
      { path: 'hall/finish', element: <TablePage state={matchEndExample} example="finish" /> },
    ],
  },
])

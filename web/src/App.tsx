import { Outlet } from 'react-router-dom'
import { ThemeProvider } from './app/theme-context'
import { DesktopUpdater } from './components/dongfeng/DesktopUpdater'
import { RoomInviteToast } from './components/dongfeng/RoomInviteToast'
import { SplashIntro } from './components/dongfeng/SplashIntro'

export function App() {
  return (
    <ThemeProvider>
      <Outlet />
      <DesktopUpdater />
      <RoomInviteToast />
      <SplashIntro />
    </ThemeProvider>
  )
}

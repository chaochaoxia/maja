import { Outlet } from 'react-router-dom'
import { ThemeProvider } from './app/theme-context'
import { DesktopUpdater } from './components/dongfeng/DesktopUpdater'

export function App() {
  return (
    <ThemeProvider>
      <Outlet />
      <DesktopUpdater />
    </ThemeProvider>
  )
}

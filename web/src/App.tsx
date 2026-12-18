import { Outlet } from 'react-router-dom'
import { ThemeProvider } from './app/theme-context'

export function App() {
  return (
    <ThemeProvider>
      <Outlet />
    </ThemeProvider>
  )
}

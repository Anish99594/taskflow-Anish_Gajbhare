import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { CssBaseline, ThemeProvider, createTheme } from '@mui/material'

const KEY = 'taskflow_theme_mode'

type Mode = 'light' | 'dark'

type Ctx = {
  mode: Mode
  toggle: () => void
}

const ThemeCtx = createContext<Ctx | null>(null)

export function AppThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setMode] = useState<Mode>(() => {
    const s = localStorage.getItem(KEY) as Mode | null
    return s === 'dark' ? 'dark' : 'light'
  })

  const toggle = useCallback(() => {
    setMode((m) => {
      const next = m === 'light' ? 'dark' : 'light'
      localStorage.setItem(KEY, next)
      return next
    })
  }, [])

  const theme = useMemo(
    () =>
      createTheme({
        palette: {
          mode,
          primary: { main: mode === 'light' ? '#2563eb' : '#93c5fd' },
          background:
            mode === 'light'
              ? { default: '#f8fafc', paper: '#ffffff' }
              : { default: '#0f172a', paper: '#1e293b' },
        },
        shape: { borderRadius: 10 },
        typography: {
          fontFamily: '"DM Sans", "Inter", system-ui, sans-serif',
        },
      }),
    [mode],
  )

  const value = useMemo(() => ({ mode, toggle }), [mode, toggle])

  return (
    <ThemeCtx.Provider value={value}>
      <ThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </ThemeProvider>
    </ThemeCtx.Provider>
  )
}

export function useAppTheme() {
  const c = useContext(ThemeCtx)
  if (!c) throw new Error('useAppTheme outside provider')
  return c
}

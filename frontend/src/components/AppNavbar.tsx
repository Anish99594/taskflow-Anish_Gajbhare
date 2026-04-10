import {
  AppBar,
  Box,
  Button,
  IconButton,
  Toolbar,
  Typography,
  useMediaQuery,
} from '@mui/material'
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined'
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'
import { useAppTheme } from '../theme/ThemeContext'

export function AppNavbar() {
  const { user, logout } = useAuth()
  const nav = useNavigate()
  const { mode, toggle } = useAppTheme()
  const narrow = useMediaQuery('(max-width:600px)')

  return (
    <AppBar position="sticky" color="default" elevation={0} sx={{ borderBottom: 1, borderColor: 'divider' }}>
      <Toolbar sx={{ gap: 2, flexWrap: 'wrap' }}>
        <Typography
          variant="h6"
          component={RouterLink}
          to={user ? '/projects' : '/login'}
          sx={{ textDecoration: 'none', color: 'text.primary', fontWeight: 700, mr: 'auto' }}
        >
          TaskFlow
        </Typography>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap', ml: user ? 0 : 'auto' }}>
          <IconButton aria-label="toggle theme" onClick={toggle} size="small">
            {mode === 'dark' ? <LightModeOutlinedIcon /> : <DarkModeOutlinedIcon />}
          </IconButton>
          {user && (
            <>
              {!narrow && (
                <Typography variant="body2" color="text.secondary">
                  {user.name}
                </Typography>
              )}
              <Button
                size="small"
                variant="outlined"
                onClick={() => {
                  logout()
                  nav('/login', { replace: true })
                }}
              >
                Log out
              </Button>
            </>
          )}
        </Box>
      </Toolbar>
    </AppBar>
  )
}

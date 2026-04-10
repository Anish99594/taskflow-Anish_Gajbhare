import { useState } from 'react'
import {
  Alert,
  Box,
  Button,
  Container,
  Link,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'
import { ApiError } from '../api/client'

export function RegisterPage() {
  const { register } = useAuth()
  const nav = useNavigate()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [fieldErr, setFieldErr] = useState<Record<string, string>>({})

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    setFieldErr({})
    const fe: Record<string, string> = {}
    if (!name.trim()) fe.name = 'Required'
    if (!email.trim()) fe.email = 'Required'
    else if (!email.includes('@')) fe.email = 'Enter a valid email'
    if (!password) fe.password = 'Required'
    else if (password.length < 8) fe.password = 'At least 8 characters'
    if (Object.keys(fe).length) {
      setFieldErr(fe)
      return
    }
    setSubmitting(true)
    try {
      await register(name.trim(), email.trim(), password)
      nav('/projects', { replace: true })
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.body.fields) {
          const human: Record<string, string> = {}
          Object.entries(err.body.fields).forEach(([k, v]) => {
            human[k] = v.replace(/^is /, '').replace(/_/g, ' ')
          })
          setFieldErr(human)
        } else setError(err.body.error || 'Could not register')
      } else setError('Something went wrong')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Container maxWidth="sm" sx={{ py: 6 }}>
      <Paper sx={{ p: { xs: 2, sm: 4 } }}>
        <Typography variant="h5" gutterBottom sx={{ fontWeight: 700 }}>
          Create account
        </Typography>
        {error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {error}
          </Alert>
        )}
        <Box component="form" onSubmit={onSubmit}>
          <Stack spacing={2}>
            <TextField
              label="Name"
              autoComplete="name"
              fullWidth
              value={name}
              onChange={(e) => setName(e.target.value)}
              error={Boolean(fieldErr.name)}
              helperText={fieldErr.name}
            />
            <TextField
              label="Email"
              type="email"
              autoComplete="email"
              fullWidth
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              error={Boolean(fieldErr.email)}
              helperText={fieldErr.email}
            />
            <TextField
              label="Password"
              type="password"
              autoComplete="new-password"
              fullWidth
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              error={Boolean(fieldErr.password)}
              helperText={fieldErr.password || 'Minimum 8 characters'}
            />
            <Button type="submit" variant="contained" disabled={submitting} size="large">
              {submitting ? 'Creating…' : 'Register'}
            </Button>
          </Stack>
        </Box>
        <Typography variant="body2" sx={{ mt: 2 }}>
          Already have an account?{' '}
          <Link component={RouterLink} to="/login">
            Sign in
          </Link>
        </Typography>
      </Paper>
    </Container>
  )
}

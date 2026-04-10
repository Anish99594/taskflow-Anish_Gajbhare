import { api } from './client'
import type { User } from '../types'

export async function register(payload: {
  name: string
  email: string
  password: string
}): Promise<{ access_token: string; user: User }> {
  return api('/auth/register', {
    method: 'POST',
    body: JSON.stringify(payload),
    skipAuth: true,
  })
}

export async function login(payload: {
  email: string
  password: string
}): Promise<{ access_token: string; user: User }> {
  return api('/auth/login', {
    method: 'POST',
    body: JSON.stringify(payload),
    skipAuth: true,
  })
}

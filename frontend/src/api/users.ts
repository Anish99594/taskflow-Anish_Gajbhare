import { api } from './client'
import type { User } from '../types'

export async function listUsers(): Promise<{ users: User[] }> {
  return api('/users')
}

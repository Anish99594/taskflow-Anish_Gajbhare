import type { ApiErrorBody } from '../types'

const base = () => import.meta.env.VITE_API_URL || 'http://localhost:8080'

export class ApiError extends Error {
  status: number
  body: ApiErrorBody

  constructor(status: number, body: ApiErrorBody) {
    super(body.error || `HTTP ${status}`)
    this.status = status
    this.body = body
  }
}

function getToken(): string | null {
  return localStorage.getItem('taskflow_token')
}

export async function api<T>(
  path: string,
  init: RequestInit & { skipAuth?: boolean } = {},
): Promise<T> {
  const headers: Record<string, string> = {
    Accept: 'application/json',
    ...(init.headers as Record<string, string>),
  }
  const body = init.body
  if (body && typeof body === 'string' && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json'
  }
  if (!init.skipAuth) {
    const t = getToken()
    if (t) headers.Authorization = `Bearer ${t}`
  }
  const res = await fetch(`${base()}${path}`, { ...init, headers })
  if (res.status === 204) {
    return undefined as T
  }
  const text = await res.text()
  let json: unknown = null
  if (text) {
    try {
      json = JSON.parse(text)
    } catch {
      json = { error: text }
    }
  }
  if (res.status === 401 && !init.skipAuth) {
    localStorage.removeItem('taskflow_token')
    localStorage.removeItem('taskflow_user')
    if (!path.startsWith('/auth/')) {
      window.location.assign('/login')
    }
  }
  if (!res.ok) {
    const b = (json || { error: 'request failed' }) as ApiErrorBody
    throw new ApiError(res.status, b)
  }
  return json as T
}

/** Turns validation `fields` or `error` into a single message for alerts. */
export function formatApiError(err: unknown): string {
  if (err instanceof ApiError) {
    const f = err.body.fields
    if (f && Object.keys(f).length > 0) {
      return Object.entries(f)
        .map(([k, v]) => `${k.replace(/_/g, ' ')}: ${v}`)
        .join(' · ')
    }
    return err.body.error || 'Request failed'
  }
  return 'Something went wrong'
}

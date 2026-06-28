export const API_BASE =
  import.meta.env.VITE_API_BASE ?? 'http://localhost:8080'

export interface ShortURL {
  id: number
  user_id: number
  original: string
  short: string
  clicks: number
  created_at: string
  updated_at: string
}

export interface User {
  id: number
  email: string
}

interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
}

// All API calls use relative paths — Vite proxies /api to the Go backend.
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })

  if (res.status === 204) return undefined as T

  const body = (await res.json()) as ApiResponse<T>
  if (!res.ok || !body.success) {
    throw new Error(body.error || `Request failed (${res.status})`)
  }
  return body.data as T
}

export const authApi = {
  register: (email: string, password: string) =>
    request<User>('/api/v1/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),

  login: (email: string, password: string) =>
    request<User>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),

  // Cookie cleared server-side; response is 204.
  logout: () => request<void>('/api/v1/auth/logout', { method: 'POST' }),

  // Called on mount to restore the session from the existing cookie.
  // Returns null (throws) if no valid session exists.
  me: () => request<User>('/api/v1/auth/me'),
}

export const api = {
  list: () => request<ShortURL[]>('/api/v1/urls'),

  shorten: (url: string) =>
    request<ShortURL>('/api/v1/urls', {
      method: 'POST',
      body: JSON.stringify({ url }),
    }),

  remove: (short: string) =>
    request<void>(`/api/v1/urls/${short}`, { method: 'DELETE' }),
}

// Build the full clickable short link for a code.
export const shortLink = (short: string) => `${API_BASE}/${short}`

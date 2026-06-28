// Base URL of the Go backend. Short links resolve here (the backend issues the
// redirect), so we also use it to build clickable short URLs.
export const API_BASE =
  import.meta.env.VITE_API_BASE ?? 'http://localhost:8080'

export interface ShortURL {
  id: number
  original: string
  short: string
  clicks: number
  created_at: string
  updated_at: string
}

interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })

  // 204 No Content (e.g. delete) has no body to parse.
  if (res.status === 204) return undefined as T

  const body = (await res.json()) as ApiResponse<T>
  if (!res.ok || !body.success) {
    throw new Error(body.error || `Request failed (${res.status})`)
  }
  return body.data as T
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

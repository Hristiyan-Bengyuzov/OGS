import axios, { AxiosError } from 'axios'
import { sessionStore } from './token'
import type { ApiErrorBody, ListParams } from './types'

export const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL ?? '/api',
  headers: { Accept: 'application/json' },
})

api.interceptors.request.use((config) => {
  const session = sessionStore.get()
  if (session) config.headers.Authorization = `Bearer ${session.token}`
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiErrorBody>) => {
    // A 401 on an authenticated call means the token expired or was revoked by logout.
    if (error.response?.status === 401 && sessionStore.get()) sessionStore.set(null)
    return Promise.reject(ApiError.from(error))
  },
)

export class ApiError extends Error {
  readonly status: number
  readonly fields: Record<string, string>

  constructor(message: string, status: number, fields: Record<string, string> = {}) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.fields = fields
  }

  static from(error: AxiosError<ApiErrorBody>): ApiError {
    if (!error.response) return new ApiError('Could not reach the server. Check your connection and try again.', 0)
    const body = error.response.data
    const message = typeof body === 'object' && body?.error ? body.error : error.message
    return new ApiError(message, error.response.status, body?.fields ?? {})
  }
}

// Drops empty values so the query string carries only real filters.
export function params<T extends ListParams | object>(filters?: T): Record<string, string | number> {
  const out: Record<string, string | number> = {}
  if (!filters) return out
  for (const [key, value] of Object.entries(filters)) {
    if (value === undefined || value === null || value === '') continue
    out[key] = value as string | number
  }
  return out
}

import type { User } from './types'

// The session lives in localStorage so a reload keeps the user signed in.
// The JWT expires on its own (JWT_TTL on the server); expiresAt lets us drop it early.

const KEY = 'ogs.session'

export interface Session {
  token: string
  expiresAt: string
  user: User
}

type Listener = (session: Session | null) => void
const listeners = new Set<Listener>()

function read(): Session | null {
  try {
    const raw = localStorage.getItem(KEY)
    if (!raw) return null
    const session = JSON.parse(raw) as Session
    if (new Date(session.expiresAt).getTime() <= Date.now()) {
      localStorage.removeItem(KEY)
      return null
    }
    return session
  } catch {
    return null
  }
}

let current = read()

export const sessionStore = {
  get: () => current,
  set(session: Session | null) {
    current = session
    if (session) localStorage.setItem(KEY, JSON.stringify(session))
    else localStorage.removeItem(KEY)
    listeners.forEach((l) => l(session))
  },
  subscribe(listener: Listener) {
    listeners.add(listener)
    return () => {
      listeners.delete(listener)
    }
  },
}

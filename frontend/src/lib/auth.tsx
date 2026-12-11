import { createContext, useContext, useSyncExternalStore, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { sessionStore, type Session } from '@/api/token'
import type { LoginRequest, User } from '@/api/types'
import { authService } from '@/services/authService'

interface Auth {
  user: User | null
  isAdmin: boolean
  login: (body: LoginRequest) => Promise<User>
  logout: () => Promise<void>
  setUser: (user: User) => void
}

const AuthContext = createContext<Auth | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const session = useSyncExternalStore(sessionStore.subscribe, sessionStore.get)
  const queryClient = useQueryClient()
  const user = session?.user ?? null

  const value: Auth = {
    user,
    isAdmin: user?.role === 'administrator',
    async login(body) {
      const res = await authService.login(body)
      sessionStore.set({ token: res.accessToken, expiresAt: res.expiresAt, user: res.user })
      queryClient.clear()
      return res.user
    },
    async logout() {
      // The server revokes every token issued before now; drop ours even if the call fails.
      await authService.logout().catch(() => undefined)
      sessionStore.set(null)
      queryClient.clear()
    },
    setUser(next) {
      const current = sessionStore.get()
      if (current) sessionStore.set({ ...current, user: next } satisfies Session)
    },
  }

  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth() {
  const auth = useContext(AuthContext)
  if (!auth) throw new Error('useAuth must be used inside AuthProvider')
  return auth
}

import { api } from '@/api/client'
import type { LoginRequest, LoginResponse, RegisterRequest, User } from '@/api/types'

export const authService = {
  async login(body: LoginRequest) {
    const { data } = await api.post<LoginResponse>('/login', body)
    return data
  },
  async register(body: RegisterRequest) {
    const { data } = await api.post<User>('/register', body)
    return data
  },
  async logout() {
    await api.post('/logout')
  },
}

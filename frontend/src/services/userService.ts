import { api, params } from '@/api/client'
import type { CreateUserRequest, ID, Page, UpdateUserRequest, User, UserFilters } from '@/api/types'

export const userService = {
  async list(filters?: UserFilters) {
    const { data } = await api.get<Page<User>>('/users', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<User>(`/users/${id}`)
    return data
  },
  async create(body: CreateUserRequest) {
    const { data } = await api.post<User>('/users', body)
    return data
  },
  async update(id: ID, body: UpdateUserRequest) {
    const { data } = await api.put<User>(`/users/${id}`, body)
    return data
  },
  async remove(id: ID) {
    await api.delete(`/users/${id}`)
  },
}

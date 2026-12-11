import { api, params } from '@/api/client'
import type { Genre, ID, ListParams, Page } from '@/api/types'

export const genreService = {
  async list(filters?: ListParams) {
    const { data } = await api.get<Page<Genre>>('/genres', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Genre>(`/genres/${id}`)
    return data
  },
  async create(name: string) {
    const { data } = await api.post<Genre>('/genres', { name })
    return data
  },
  async update(id: ID, name: string) {
    const { data } = await api.put<Genre>(`/genres/${id}`, { name })
    return data
  },
  async remove(id: ID) {
    await api.delete(`/genres/${id}`)
  },
}

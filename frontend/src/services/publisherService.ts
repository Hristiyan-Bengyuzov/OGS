import { api, params } from '@/api/client'
import type { Game, ID, ListParams, Page, Publisher, PublisherRequest } from '@/api/types'

export const publisherService = {
  async list(filters?: ListParams) {
    const { data } = await api.get<Page<Publisher>>('/publishers', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Publisher>(`/publishers/${id}`)
    return data
  },
  async games(id: ID, filters?: ListParams) {
    const { data } = await api.get<Page<Game>>(`/publishers/${id}/games`, { params: params(filters) })
    return data
  },
  async create(body: PublisherRequest) {
    const { data } = await api.post<Publisher>('/publishers', body)
    return data
  },
  async update(id: ID, body: PublisherRequest) {
    const { data } = await api.put<Publisher>(`/publishers/${id}`, body)
    return data
  },
  async remove(id: ID) {
    await api.delete(`/publishers/${id}`)
  },
}

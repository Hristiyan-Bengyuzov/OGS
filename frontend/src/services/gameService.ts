import type { AxiosProgressEvent } from 'axios'
import { api, params } from '@/api/client'
import type { Game, GameFilters, GameRequest, GenreSuggestions, ID, Page } from '@/api/types'

export const gameService = {
  async list(filters?: GameFilters) {
    const { data } = await api.get<Page<Game>>('/games', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Game>(`/games/${id}`)
    return data
  },
  async create(body: GameRequest) {
    const { data } = await api.post<Game>('/games', body)
    return data
  },
  async update(id: ID, body: GameRequest) {
    const { data } = await api.put<Game>(`/games/${id}`, body)
    return data
  },
  async remove(id: ID) {
    await api.delete(`/games/${id}`)
  },
  async uploadCover(id: ID, cover: File) {
    const form = new FormData()
    form.append('cover', cover)
    const { data } = await api.put<Game>(`/games/${id}/cover`, form)
    return data
  },
  // Game files can be gigabytes, so the caller gets upload progress.
  async uploadFile(id: ID, file: File, onProgress?: (e: AxiosProgressEvent) => void) {
    const form = new FormData()
    form.append('file', file)
    const { data } = await api.put<Game>(`/games/${id}/file`, form, { onUploadProgress: onProgress })
    return data
  },
  async suggestGenres(id: ID) {
    const { data } = await api.post<GenreSuggestions>(`/games/${id}/suggest-genres`)
    return data
  },
}

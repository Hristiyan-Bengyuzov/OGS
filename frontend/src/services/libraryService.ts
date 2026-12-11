import { api, params } from '@/api/client'
import type { ID, LibraryEntry, ListParams, Page } from '@/api/types'

function fileName(disposition: string | undefined, fallback: string) {
  const match = disposition?.match(/filename\*?=(?:UTF-8'')?"?([^";]+)"?/i)
  return match ? decodeURIComponent(match[1]) : fallback
}

export const libraryService = {
  async list(filters?: ListParams) {
    const { data } = await api.get<Page<LibraryEntry>>('/library', { params: params(filters) })
    return data
  },
  // The download needs the Authorization header, so it goes through axios as a blob
  // and is handed to the browser through an object URL.
  async download(gameId: ID, fallbackName = 'game') {
    const response = await api.post<Blob>(`/library/${gameId}/download`, null, { responseType: 'blob' })
    const url = URL.createObjectURL(response.data)
    const link = document.createElement('a')
    link.href = url
    link.download = fileName(response.headers['content-disposition'], fallbackName)
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  },
}

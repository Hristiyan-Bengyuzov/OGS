import { api, params } from '@/api/client'
import type {
  Guide,
  GuideFilters,
  GuideImage,
  GuideRequest,
  GuideSection,
  GuideSummary,
  GuideVotes,
  ID,
  Page,
  SectionRequest,
} from '@/api/types'

export const guideService = {
  async listForGame(gameId: ID, filters?: GuideFilters) {
    const { data } = await api.get<Page<GuideSummary>>(`/games/${gameId}/guides`, { params: params(filters) })
    return data
  },
  async create(gameId: ID, body: GuideRequest) {
    const { data } = await api.post<Guide>(`/games/${gameId}/guides`, body)
    return data
  },
  // Every GET counts as a view on the server.
  async get(id: ID) {
    const { data } = await api.get<Guide>(`/guides/${id}`)
    return data
  },
  async update(id: ID, body: GuideRequest) {
    const { data } = await api.put<Guide>(`/guides/${id}`, body)
    return data
  },
  async remove(id: ID) {
    await api.delete(`/guides/${id}`)
  },

  async addSection(guideId: ID, body: SectionRequest) {
    const { data } = await api.post<GuideSection>(`/guides/${guideId}/sections`, body)
    return data
  },
  async updateSection(guideId: ID, sectionId: ID, body: SectionRequest & { position: number }) {
    const { data } = await api.put<GuideSection>(`/guides/${guideId}/sections/${sectionId}`, body)
    return data
  },
  async removeSection(guideId: ID, sectionId: ID) {
    await api.delete(`/guides/${guideId}/sections/${sectionId}`)
  },

  async uploadImage(guideId: ID, sectionId: ID, image: File) {
    const form = new FormData()
    form.append('image', image)
    const { data } = await api.post<GuideImage>(`/guides/${guideId}/sections/${sectionId}/images`, form)
    return data
  },
  async moveImage(guideId: ID, sectionId: ID, imageId: ID, position: number) {
    const { data } = await api.put<GuideImage>(`/guides/${guideId}/sections/${sectionId}/images/${imageId}`, {
      position,
    })
    return data
  },
  async removeImage(guideId: ID, sectionId: ID, imageId: ID) {
    await api.delete(`/guides/${guideId}/sections/${sectionId}/images/${imageId}`)
  },

  // Where the short link of a Share button leads.
  async followShareLink(url: string) {
    const { data } = await api.get<{ url: string }>('/guides/video-link', { params: { url } })
    return data.url
  },

  async vote(guideId: ID, helpful: boolean) {
    const { data } = await api.put<GuideVotes>(`/guides/${guideId}/vote`, { helpful })
    return data
  },
  async clearVote(guideId: ID) {
    await api.delete(`/guides/${guideId}/vote`)
  },
}

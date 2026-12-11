import { api, params } from '@/api/client'
import type {
  ID,
  ListParams,
  ModerationFilters,
  ModerationReview,
  Page,
  Review,
  ReviewPage,
  ReviewRequest,
} from '@/api/types'

export const reviewService = {
  async listForGame(gameId: ID, filters?: ListParams) {
    const { data } = await api.get<ReviewPage>(`/games/${gameId}/reviews`, { params: params(filters) })
    return data
  },
  async create(gameId: ID, body: ReviewRequest) {
    const { data } = await api.post<Review>(`/games/${gameId}/reviews`, body)
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Review>(`/reviews/${id}`)
    return data
  },
  async update(id: ID, body: ReviewRequest) {
    const { data } = await api.put<Review>(`/reviews/${id}`, body)
    return data
  },
  async remove(id: ID) {
    await api.delete(`/reviews/${id}`)
  },
}

export const moderationService = {
  async list(filters?: ModerationFilters) {
    const { data } = await api.get<Page<ModerationReview>>('/admin/moderation', { params: params(filters) })
    return data
  },
  async decide(reviewId: ID, decision: 'approve' | 'hide') {
    const { data } = await api.put<ModerationReview>('/admin/moderation', { reviewId, decision })
    return data
  },
}

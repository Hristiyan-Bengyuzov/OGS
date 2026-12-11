import { api, params } from '@/api/client'
import type { ID, Page, Refund, RefundFilters, RefundRequest } from '@/api/types'

export const refundService = {
  async list(filters?: RefundFilters) {
    const { data } = await api.get<Page<Refund>>('/refunds', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Refund>(`/refunds/${id}`)
    return data
  },
  async request(body: RefundRequest) {
    const { data } = await api.post<Refund>('/refunds', body)
    return data
  },
  async decide(id: ID, decision: 'approve' | 'reject') {
    const { data } = await api.put<Refund>(`/refunds/${id}`, { decision })
    return data
  },
}

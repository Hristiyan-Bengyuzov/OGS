import { api, params } from '@/api/client'
import type { ID, Page, Receipt, ReceiptFilters } from '@/api/types'

export const receiptService = {
  async list(filters?: ReceiptFilters) {
    const { data } = await api.get<Page<Receipt>>('/receipts', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Receipt>(`/receipts/${id}`)
    return data
  },
}

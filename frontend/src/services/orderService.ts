import { api, params } from '@/api/client'
import type { CheckoutResponse, ID, Order, OrderFilters, Page } from '@/api/types'

export const orderService = {
  async list(filters?: OrderFilters) {
    const { data } = await api.get<Page<Order>>('/orders', { params: params(filters) })
    return data
  },
  async get(id: ID) {
    const { data } = await api.get<Order>(`/orders/${id}`)
    return data
  },
  // Creates a pending order and a Stripe Checkout session; the caller redirects to checkoutUrl.
  async checkout(gameIds: ID[]) {
    const { data } = await api.post<CheckoutResponse>('/orders', { gameIds })
    return data
  },
}

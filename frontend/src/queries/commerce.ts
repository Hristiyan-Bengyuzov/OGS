import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { ID, OrderFilters, ReceiptFilters, RefundFilters, RefundRequest } from '@/api/types'
import { useAuth } from '@/lib/auth'
import { libraryService } from '@/services/libraryService'
import { orderService } from '@/services/orderService'
import { receiptService } from '@/services/receiptService'
import { refundService } from '@/services/refundService'
import { keys } from './keys'

export const useOrders = (filters?: OrderFilters, options?: { poll?: boolean }) => {
  const { user } = useAuth()
  return useQuery({
    queryKey: keys.orders(filters),
    queryFn: () => orderService.list(filters),
    enabled: !!user,
    placeholderData: keepPreviousData,
    // After Stripe sends the customer back, the webhook may land a moment later.
    refetchInterval: (query) =>
      options?.poll && query.state.data?.items.some((o) => o.status === 'pending') ? 2000 : false,
  })
}

export const useReceipts = (filters?: ReceiptFilters) => {
  const { user } = useAuth()
  return useQuery({
    queryKey: keys.receipts(filters),
    queryFn: () => receiptService.list(filters),
    enabled: !!user,
    placeholderData: keepPreviousData,
  })
}

export const useReceipt = (id: ID) =>
  useQuery({ queryKey: keys.receipt(id), queryFn: () => receiptService.get(id), enabled: Number.isFinite(id) })

export const useRefunds = (filters?: RefundFilters) => {
  const { user } = useAuth()
  return useQuery({ queryKey: keys.refunds(filters), queryFn: () => refundService.list(filters), enabled: !!user })
}

// The answer already holds the decision: an approved refund also changes the library, orders and receipts.
export const useRequestRefund = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: RefundRequest) => refundService.request(body),
    onSuccess: () =>
      Promise.all(
        ['refunds', 'library', 'orders', 'receipts'].map((k) => queryClient.invalidateQueries({ queryKey: [k] })),
      ),
  })
}

export const useDownload = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ gameId, name }: { gameId: ID; name: string }) => libraryService.download(gameId, name),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['library'] }),
  })
}

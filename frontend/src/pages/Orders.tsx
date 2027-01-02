import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import type { Order, OrderItem, OrderStatus, Refund, RefundReason } from '@/api/types'
import { Button } from '@/components/Button'
import { CustomerFilter } from '@/components/CustomerFilter'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date, money } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useOrders, useRefunds, useRequestRefund } from '@/queries/commerce'

const LIMIT = 10
const REFUND_DAYS = 14

const statusStyle: Record<OrderStatus, string> = {
  paid: 'bg-tone-soft text-tone-ink',
  pending: 'bg-accent-soft text-warn',
  cancelled: 'bg-raised-2 text-ink-3',
}

const reasons: { value: RefundReason; label: string }[] = [
  { value: 'technical_problem', label: 'It does not run or has a technical problem' },
  { value: 'not_as_described', label: 'It is not as described' },
  { value: 'accidental_purchase', label: 'I bought it by accident' },
  { value: 'other', label: 'Something else' },
]

const refundLabel: Record<Refund['status'], string> = {
  pending: 'Refund requested, waiting for review',
  approved: 'Refunded',
  rejected: 'Refund declined',
}

export default function Orders() {
  const url = useUrlState<'status' | 'userId' | 'offset'>()
  const { isAdmin } = useAuth()
  const status = (url.get('status') || undefined) as OrderStatus | undefined
  // The API refuses ids that cannot exist, and the URL can be edited by hand.
  const customer = url.num('userId') ?? 0
  const userId = isAdmin && Number.isSafeInteger(customer) && customer > 0 ? customer : undefined
  const orders = useOrders({ orderBy: 'createdAt', order: 'desc', status, userId, limit: LIMIT, offset: url.num('offset') ?? 0 })
  // One request per item at most, so every refund of the customer fits in one page.
  const refunds = useRefunds({ limit: 100 })
  const refundByItem = new Map(refunds.data?.items.map((r) => [r.orderItemId, r]))
  // Read once per visit; the 14-day window does not need to tick while the page is open.
  const [now] = useState(Date.now)

  return (
    <Page narrow>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">{isAdmin ? 'All orders' : 'Orders'}</h1>
        <label>
          <span className="sr-only">Status</span>
          <select className="field" value={url.get('status')} onChange={(e) => url.set({ status: e.target.value })}>
            <option value="">Every status</option>
            <option value="paid">Paid</option>
            <option value="pending">Pending</option>
            <option value="cancelled">Cancelled</option>
          </select>
        </label>
      </div>

      {isAdmin && (
        <div className="mb-6 flex">
          <CustomerFilter userId={userId} onChange={(id) => url.set({ userId: id })} />
        </div>
      )}

      {orders.isError ? (
        <ErrorState error={orders.error} retry={() => orders.refetch()} />
      ) : !orders.data ? (
        <div className="flex flex-col gap-4" aria-hidden>
          <Skeleton className="h-40" />
          <Skeleton className="h-40" />
        </div>
      ) : orders.data.items.length === 0 ? (
        <EmptyState title={userId ? 'No orders match these filters.' : status ? `No ${status} orders.` : 'No orders yet.'}>
          <Link to="/games" className="underline underline-offset-4 hover:text-ink">
            Browse games
          </Link>
        </EmptyState>
      ) : (
        <>
          <ol className={`flex flex-col gap-5 transition-opacity ${orders.isPlaceholderData ? 'opacity-60' : ''}`}>
            {orders.data.items.map((order) => (
              <OrderCard key={order.id} order={order} admin={isAdmin} refundByItem={refundByItem} now={now} />
            ))}
          </ol>
          <div className="mt-10 flex justify-center">
            <Pagination {...orders.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}
    </Page>
  )
}

function OrderCard({
  order,
  admin,
  refundByItem,
  now,
}: {
  order: Order
  admin: boolean
  refundByItem: Map<number, Refund>
  now: number
}) {
  const refundable = !admin && order.status === 'paid'
  // Later requests are allowed too, but a person decides them.
  const late = !!order.paidAt && now - new Date(order.paidAt).getTime() > REFUND_DAYS * 24 * 60 * 60 * 1000

  return (
    <li className="rounded-[var(--radius-card)] border border-line bg-raised">
      <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line px-5 py-3.5">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="tabular font-medium">Order {order.id}</span>
          <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${statusStyle[order.status]}`}>
            {order.status}
          </span>
          <span className="text-sm text-ink-3">
            {date(order.paidAt ?? order.createdAt)}
            {admin && ` · Customer ${order.userId}`}
          </span>
        </div>
        <span className="tabular font-semibold">{money(order.totalAmount, order.currency)}</span>
      </header>
      <ul className="divide-y divide-line">
        {order.items.map((item) => (
          <OrderLine
            key={item.id}
            item={item}
            currency={order.currency}
            refund={refundByItem.get(item.id)}
            refundable={refundable && item.price > 0}
            late={late}
          />
        ))}
      </ul>
      {order.receiptIds.length > 0 && (
        <footer className="flex flex-wrap gap-x-4 gap-y-1 border-t border-line px-5 py-3 text-sm">
          {order.receiptIds.map((id, i) => (
            <Link key={id} to={`/receipts/${id}`} className="text-ink-2 underline underline-offset-4 hover:text-ink">
              {i === 0 ? 'Receipt' : `Refund receipt ${i}`}
            </Link>
          ))}
        </footer>
      )}
    </li>
  )
}

function OrderLine({
  item,
  currency,
  refund,
  refundable,
  late,
}: {
  item: OrderItem
  currency: string
  refund?: Refund
  refundable: boolean
  late: boolean
}) {
  const [open, setOpen] = useState(false)

  return (
    <li className="flex flex-col gap-3 px-5 py-3.5">
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <Link to={`/games/${item.gameId}`} className="font-medium hover:underline">
          {item.gameTitle}
        </Link>
        <div className="flex items-center gap-4">
          {refund ? (
            <span className={`text-sm ${refund.status === 'rejected' ? 'text-danger' : 'text-ink-2'}`}>{refundLabel[refund.status]}</span>
          ) : (
            refundable &&
            !open && (
              <button className="press text-sm text-ink-2 underline underline-offset-4 hover:text-ink" onClick={() => setOpen(true)}>
                Request a refund
              </button>
            )
          )}
          <span className="tabular text-ink-2">{money(item.price, currency)}</span>
        </div>
      </div>
      {open && !refund && <RefundForm itemId={item.id} title={item.gameTitle} late={late} onClose={() => setOpen(false)} />}
    </li>
  )
}

function RefundForm({ itemId, title, late, onClose }: { itemId: number; title: string; late: boolean; onClose: () => void }) {
  const request = useRequestRefund()
  const [reason, setReason] = useState<RefundReason>('technical_problem')
  const [description, setDescription] = useState('')

  const submit = (e: FormEvent) => {
    e.preventDefault()
    request.mutate({ orderItemId: itemId, reason, description: description.trim() }, { onSuccess: onClose })
  }

  return (
    <form onSubmit={submit} className="flex animate-enter flex-col gap-3 rounded-[var(--radius-control)] border border-line bg-ground p-4">
      <p className="text-sm text-ink-2">
        Refund for <span className="font-medium text-ink">{title}</span>.{' '}
        {late
          ? `You bought it more than ${REFUND_DAYS} days ago, so a person reviews the request.`
          : 'If you never downloaded it, the refund is immediate; otherwise it may go to a person for review.'}{' '}
        An approved refund removes the game from your library.
      </p>
      <label className="flex flex-col gap-1.5">
        <span className="text-sm font-medium text-ink-2">Reason</span>
        <select className="field" value={reason} onChange={(e) => setReason(e.target.value as RefundReason)}>
          {reasons.map((r) => (
            <option key={r.value} value={r.value}>
              {r.label}
            </option>
          ))}
        </select>
      </label>
      <label className="flex flex-col gap-1.5">
        <span className="text-sm font-medium text-ink-2">What happened</span>
        <textarea
          className="field min-h-24"
          required
          maxLength={2000}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="A sentence or two is enough."
        />
      </label>
      {request.isError && <p className="text-sm text-danger">{request.error.message}</p>}
      <div className="flex gap-2">
        <Button type="submit" variant="secondary" loading={request.isPending}>
          Send request
        </Button>
        <Button type="button" variant="ghost" onClick={onClose}>
          Cancel
        </Button>
      </div>
    </form>
  )
}

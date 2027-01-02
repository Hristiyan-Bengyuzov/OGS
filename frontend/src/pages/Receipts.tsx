import { ChevronRight, X } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { CustomerFilter } from '@/components/CustomerFilter'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { SearchInput } from '@/components/SearchInput'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date, money } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useReceipts } from '@/queries/commerce'

const LIMIT = 20

type Key = 'kind' | 'userId' | 'orderId' | 'from' | 'to' | 'offset'

// The URL can be edited by hand, and the API refuses ids and dates that cannot exist.
const toId = (v?: number) => (v !== undefined && Number.isSafeInteger(v) && v > 0 ? v : undefined)
const toDay = (v: string) => {
  const time = Date.parse(v)
  return !Number.isNaN(time) && new Date(time).toISOString().slice(0, 10) === v ? v : undefined
}

export default function Receipts() {
  const url = useUrlState<Key>()
  const { isAdmin } = useAuth()
  const kind = (url.get('kind') || undefined) as 'purchase' | 'refund' | undefined
  // Customers only ever see their own receipts, so the other filters are for administrators.
  const userId = isAdmin ? toId(url.num('userId')) : undefined
  const orderId = isAdmin ? toId(url.num('orderId')) : undefined
  const from = isAdmin ? toDay(url.get('from')) : undefined
  const to = isAdmin ? toDay(url.get('to')) : undefined

  const wrongOrder = isAdmin && !!url.get('orderId') && !orderId
  const wrongDates = !!from && !!to && from > to
  const receipts = useReceipts({
    orderBy: 'issuedAt',
    order: 'desc',
    kind,
    userId,
    orderId,
    ...(wrongDates ? {} : { from, to }),
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  })

  const keys: Key[] = isAdmin ? ['kind', 'userId', 'orderId', 'from', 'to'] : ['kind']
  const hasFilters = keys.some((key) => url.get(key))
  // The fields keep their own text, so clearing the filters mounts them again. That happens before the URL changes, so they start empty then.
  const [cleared, setCleared] = useState(0)

  return (
    <Page narrow>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">{isAdmin ? 'All receipts' : 'Receipts'}</h1>
        <label>
          <span className="sr-only">Kind</span>
          <select className="field" value={url.get('kind')} onChange={(e) => url.set({ kind: e.target.value })}>
            <option value="">Purchases and refunds</option>
            <option value="purchase">Purchases</option>
            <option value="refund">Refunds</option>
          </select>
        </label>
      </div>

      {isAdmin && (
        <div key={cleared} className="mb-6 flex flex-wrap items-center gap-3">
          <CustomerFilter userId={userId} onChange={(id) => url.set({ userId: id })} />
          <SearchInput label="Order number" value={cleared ? '' : url.get('orderId')} onSearch={(value) => url.set({ orderId: value })} />
          <div className="flex flex-wrap gap-3">
            <DayInput label="From" value={cleared ? '' : from} onChange={(day) => url.set({ from: day })} />
            <DayInput label="To" value={cleared ? '' : to} onChange={(day) => url.set({ to: day })} />
          </div>
          {hasFilters && (
            <button
              className="press inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm text-ink-2 hover:text-ink"
              onClick={() => {
                setCleared((n) => n + 1)
                url.set({ kind: '', userId: '', orderId: '', from: '', to: '' })
              }}
            >
              <X className="size-3.5" /> Clear filters
            </button>
          )}
        </div>
      )}

      {wrongOrder ? (
        <EmptyState title="This is not an order number.">An order number is a whole number, such as 12.</EmptyState>
      ) : wrongDates ? (
        <EmptyState title="The first date is after the last date.">Change one of them to see the receipts.</EmptyState>
      ) : receipts.isError ? (
        <ErrorState error={receipts.error} retry={() => receipts.refetch()} />
      ) : !receipts.data ? (
        <Skeleton className="h-64" />
      ) : receipts.data.items.length === 0 && hasFilters ? (
        <EmptyState title="No receipts match these filters." />
      ) : receipts.data.items.length === 0 ? (
        <EmptyState title="No receipts yet.">A receipt is issued for every paid order and every approved refund.</EmptyState>
      ) : (
        <>
          <ul className={`divide-y divide-line border-y border-line transition-opacity ${receipts.isPlaceholderData ? 'opacity-60' : ''}`}>
            {receipts.data.items.map((r) => (
              <li key={r.id}>
                <Link
                  to={`/receipts/${r.id}`}
                  className="group flex items-center gap-4 py-4 transition-colors hover:bg-raised sm:px-3"
                >
                  <div className="min-w-0 flex-1">
                    <p className="tabular font-medium">{r.number}</p>
                    <p className="truncate text-sm text-ink-3">
                      {date(r.issuedAt)} · {r.items.map((i) => i.gameTitle).join(', ')}
                      {isAdmin && ` · ${r.billingName}`}
                    </p>
                  </div>
                  {r.kind === 'refund' && (
                    <span className="rounded-full bg-raised-2 px-2.5 py-0.5 text-xs text-ink-2">Refund</span>
                  )}
                  <span className="tabular font-medium">{money(r.kind === 'refund' ? -r.total : r.total, r.currency)}</span>
                  <ChevronRight className="size-4 text-ink-3 transition-transform duration-200 ease-[var(--ease-out)] group-hover:translate-x-0.5" />
                </Link>
              </li>
            ))}
          </ul>
          <div className="mt-10 flex justify-center">
            <Pagination {...receipts.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}
    </Page>
  )
}

function DayInput({ label, value, onChange }: { label: string; value?: string; onChange: (day: string) => void }) {
  return (
    <label className="flex items-center gap-2">
      <span className="text-sm text-ink-2">{label}</span>
      {/* While a year is typed the browser reports years such as 0002; the minimum keeps them out of the filter. */}
      <input
        type="date"
        min="1000-01-01"
        max="9999-12-31"
        defaultValue={value}
        className="field"
        onChange={(e) => e.target.validity.valid && onChange(e.target.value)}
      />
    </label>
  )
}

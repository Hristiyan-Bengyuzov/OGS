import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date, money } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useReceipts } from '@/queries/commerce'

const LIMIT = 20

export default function Receipts() {
  const url = useUrlState<'kind' | 'offset'>()
  const { isAdmin } = useAuth()
  const kind = (url.get('kind') || undefined) as 'purchase' | 'refund' | undefined
  const receipts = useReceipts({ orderBy: 'issuedAt', order: 'desc', kind, limit: LIMIT, offset: url.num('offset') ?? 0 })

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

      {receipts.isError ? (
        <ErrorState error={receipts.error} retry={() => receipts.refetch()} />
      ) : !receipts.data ? (
        <Skeleton className="h-64" />
      ) : receipts.data.items.length === 0 ? (
        <EmptyState title="No receipts yet.">A receipt is issued for every paid order and every approved refund.</EmptyState>
      ) : (
        <>
          <ul className="divide-y divide-line border-y border-line">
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

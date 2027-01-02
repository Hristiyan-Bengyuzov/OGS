import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { DecisionSource, Refund, RefundReason, RefundStatus } from '@/api/types'
import { Badge } from '@/components/Badge'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { dateTime, money, percent, plural } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useDecideRefund, useRefund, useRefundQueue, useUser } from '@/queries/admin'

const LIMIT = 10

const reasonLabel: Record<RefundReason, string> = {
  technical_problem: 'Technical problem',
  not_as_described: 'Not as described',
  accidental_purchase: 'Bought by accident',
  other: 'Something else',
}

const statusBadge: Record<RefundStatus, { label: string; tone?: 'tone' | 'warn' }> = {
  pending: { label: 'Waiting', tone: 'warn' },
  approved: { label: 'Approved', tone: 'tone' },
  rejected: { label: 'Rejected' },
  failed: { label: 'Failed', tone: 'warn' },
}

const decidedBy: Record<DecisionSource, string> = {
  policy: 'automatically: never downloaded, within 14 days',
  ai: 'automatically after the Jev check',
  admin: 'by an administrator',
}

export default function Refunds() {
  // "all" stands for no filter, since an empty value in the URL means the default.
  const url = useUrlState<'status' | 'order' | 'offset'>({ status: 'pending', order: 'asc' })
  const status = url.get('status')
  const queue = useRefundQueue({
    status: status === 'all' ? undefined : (status as RefundStatus),
    orderBy: 'createdAt',
    order: url.get('order') as 'asc' | 'desc',
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  })

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Refunds</h1>
        <div className="flex flex-wrap gap-3">
          <label>
            <span className="sr-only">Status</span>
            <select className="field" value={status} onChange={(e) => url.set({ status: e.target.value })}>
              <option value="pending">Waiting for a decision</option>
              <option value="approved">Approved</option>
              <option value="rejected">Rejected</option>
              <option value="failed">Failed</option>
              <option value="all">Every status</option>
            </select>
          </label>
          <label>
            <span className="sr-only">Sort</span>
            <select className="field" value={url.get('order')} onChange={(e) => url.set({ order: e.target.value })}>
              <option value="asc">Oldest first</option>
              <option value="desc">Newest first</option>
            </select>
          </label>
        </div>
      </div>

      {queue.isError ? (
        <ErrorState error={queue.error} retry={() => queue.refetch()} />
      ) : !queue.data ? (
        <div className="flex flex-col gap-4" aria-hidden>
          <Skeleton className="h-64" />
          <Skeleton className="h-64" />
        </div>
      ) : queue.data.items.length === 0 ? (
        <EmptyState title={status === 'pending' ? 'No refund requests are waiting.' : 'No refund requests match this filter.'}>
          Clear cases are approved automatically; the rest wait here for you.
        </EmptyState>
      ) : (
        <>
          <ul className={`flex flex-col gap-4 transition-opacity ${queue.isPlaceholderData ? 'opacity-60' : ''}`}>
            {queue.data.items.map((r) => (
              <RefundCard key={r.id} refund={r} />
            ))}
          </ul>
          <div className="mt-10 flex justify-center">
            <Pagination {...queue.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}
    </>
  )
}

function RefundCard({ refund }: { refund: Refund }) {
  const decide = useDecideRefund()
  const user = useUser(refund.userId)
  const customer = useRefund(refund.id).data?.customer
  const { analysis } = refund
  const amount = money(refund.amount, refund.currency, false)

  return (
    <li className="rounded-[var(--radius-card)] border border-line bg-raised">
      <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line px-5 py-3.5">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <Link to={`/games/${refund.game.id}`} className="font-medium hover:underline">
            {refund.game.title}
          </Link>
          <Badge tone={statusBadge[refund.status].tone}>{statusBadge[refund.status].label}</Badge>
          <span className="text-sm text-ink-3">
            Order {refund.orderId} · {dateTime(refund.createdAt)}
          </span>
        </div>
        <span className="tabular font-semibold">{amount}</span>
      </header>

      <div className="grid gap-6 p-5 md:grid-cols-[minmax(0,1fr)_18rem]">
        <div className="flex flex-col gap-2">
          <p className="text-sm font-medium">{reasonLabel[refund.reason]}</p>
          <p className="max-w-[70ch] whitespace-pre-line text-ink-2">{refund.description}</p>
        </div>
        <dl className="flex flex-col gap-2.5 text-sm">
          <Fact label="Customer">
            {user.data ? (
              <>
                {user.data.firstName} {user.data.lastName}
                <span className="block truncate text-ink-3">{user.data.email}</span>
              </>
            ) : (
              `User ${refund.userId}`
            )}
          </Fact>
          {customer && (
            <>
              <Fact label="Bought">{dateTime(customer.paidAt)}</Fact>
              <Fact label="Downloads">{customer.downloadCount === 0 ? 'Never downloaded' : plural(customer.downloadCount, 'download')}</Fact>
              <Fact label="All refunds">
                {customer.approvedRefunds} approved, {customer.rejectedRefunds} rejected, {customer.pendingRefunds} waiting
                {customer.failedRefunds > 0 && `, ${customer.failedRefunds} failed`}
              </Fact>
            </>
          )}
          <Fact label="Jev check">
            {analysis?.abuseProbability == null ? (
              'Not checked'
            ) : (
              <>
                {percent(analysis.abuseProbability)} likely abuse
                {analysis.reasonCategory && analysis.reasonProbability !== null && (
                  <span className="block text-ink-3">
                    Reads as: {reasonLabel[analysis.reasonCategory].toLowerCase()} ({percent(analysis.reasonProbability)})
                  </span>
                )}
              </>
            )}
          </Fact>
        </dl>
      </div>

      <footer className="flex flex-wrap items-center gap-2 border-t border-line px-5 py-3 text-sm">
        {refund.status === 'pending' ? (
          <>
            <ConfirmButton
              label="Approve"
              variant="secondary"
              confirm={`Send ${amount} back and remove the game`}
              loading={decide.isPending && decide.variables.decision === 'approve'}
              onConfirm={() => decide.mutate({ id: refund.id, decision: 'approve' })}
            />
            <ConfirmButton
              label="Reject"
              confirm="Reject the request"
              loading={decide.isPending && decide.variables.decision === 'reject'}
              onConfirm={() => decide.mutate({ id: refund.id, decision: 'reject' })}
            />
            {decide.isError && (
              <p role="alert" className="text-danger">
                {decide.error.message}
              </p>
            )}
          </>
        ) : (
          <p className="text-ink-3">
            {refund.status === 'rejected' ? 'Rejected' : 'Approved'} {refund.decisionSource && decidedBy[refund.decisionSource]}
            {refund.decidedAt && `, ${dateTime(refund.decidedAt)}`}
          </p>
        )}
        {refund.status === 'failed' && (
          <p className="text-danger">
            The bank returned the money, so the customer did not get it. Pay {amount} back another way. The Stripe dashboard
            shows why it failed.
          </p>
        )}
      </footer>
    </li>
  )
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid grid-cols-[6rem_minmax(0,1fr)] gap-3">
      <dt className="text-ink-3">{label}</dt>
      <dd className="min-w-0">{children}</dd>
    </div>
  )
}

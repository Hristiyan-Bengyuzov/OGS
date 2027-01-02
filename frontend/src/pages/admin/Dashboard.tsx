import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { DashboardStats } from '@/api/types'
import { Badge } from '@/components/Badge'
import { Stars } from '@/components/Stars'
import { ErrorState, Skeleton } from '@/components/States'
import { date, money, percent } from '@/lib/format'
import { useDashboardStream, useModerationQueue, useRefundQueue, type DashboardActivity } from '@/queries/admin'

const QUEUE = 5

export default function Dashboard() {
  const { stats, activity, live } = useDashboardStream()
  const reviews = useModerationQueue({ status: 'flagged', limit: QUEUE, orderBy: 'createdAt', order: 'desc' })
  const refunds = useRefundQueue({ status: 'pending', limit: QUEUE, orderBy: 'createdAt', order: 'desc' })

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Dashboard</h1>
        <p role="status" className="flex items-center gap-2 text-sm text-ink-2">
          <span className={`size-2 rounded-full ${live ? 'bg-accent' : 'animate-pulse bg-line-strong'}`} aria-hidden />
          {live ? 'Live' : stats ? 'Connection lost, reconnecting' : 'Connecting'}
        </p>
      </div>

      {stats ? <Stats stats={stats} /> : <Skeleton className="h-64" />}

      <div className="mt-12 grid gap-10 lg:grid-cols-2">
        <Queue title="Reviews to moderate" to="/admin/moderation" query={reviews} empty="No reviews are waiting.">
          {reviews.data?.items.map((r) => (
            <li key={r.id} className="flex flex-col gap-1.5 py-3.5">
              <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
                <span className="font-medium">{r.game.title}</span>
                <Stars value={r.rating} size="size-3.5" />
                <span className="text-ink-3">
                  {r.author.name} · {date(r.createdAt)}
                </span>
              </div>
              <p className="line-clamp-2 text-sm text-ink-2">{r.text}</p>
            </li>
          ))}
        </Queue>
        <Queue title="Refunds to decide" to="/admin/refunds" query={refunds} empty="No refund requests are waiting.">
          {refunds.data?.items.map((r) => (
            <li key={r.id} className="flex flex-col gap-1.5 py-3.5">
              <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
                <span className="font-medium">{r.game.title}</span>
                <span className="tabular">{money(r.amount, r.currency, false)}</span>
                <span className="text-ink-3">{date(r.createdAt)}</span>
              </div>
              <p className="line-clamp-2 text-sm text-ink-2">{r.description}</p>
            </li>
          ))}
        </Queue>
      </div>

      <section aria-labelledby="activity" className="mt-12">
        <h2 id="activity" className="mb-2 text-xl font-semibold">
          Since you opened this page
        </h2>
        {activity.length === 0 ? (
          <p className="text-sm text-ink-3">Nothing yet. New reviews, refund requests and decisions show up here as they happen.</p>
        ) : (
          <ol className="divide-y divide-line border-y border-line" aria-live="polite">
            {activity.map((a) => (
              <li key={a.key} className="flex animate-enter flex-wrap items-center gap-x-4 gap-y-1 py-2.5 text-sm">
                <time className="tabular text-ink-3">{a.at.toLocaleTimeString()}</time>
                <span>{describe(a)}</span>
              </li>
            ))}
          </ol>
        )}
      </section>
    </>
  )
}

function describe(a: DashboardActivity) {
  switch (a.type) {
    case 'review.queued':
      return `A review of ${a.data.game.title} was ${a.data.status === 'hidden' ? 'hidden' : 'flagged for moderation'}`
    case 'review.moderated':
      return `A review of ${a.data.game.title} was ${a.data.status === 'hidden' ? 'hidden' : 'approved'} by an administrator`
    case 'refund.requested':
      return a.data.status === 'approved'
        ? `A refund for ${a.data.game.title} was approved automatically`
        : `A refund for ${a.data.game.title} was requested and needs a decision`
    case 'refund.decided':
      return `A refund for ${a.data.game.title} was ${a.data.status} by an administrator`
    case 'refund.failed':
      return `A refund for ${a.data.game.title} failed: the bank returned the money`
  }
}

function Stats({ stats }: { stats: DashboardStats }) {
  const { reviews, refunds } = stats
  const share = (value: number | null) => (value === null ? '–' : percent(value))
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
      <Stat label="Reviews waiting" value={reviews.awaitingModeration} waiting={reviews.awaitingModeration > 0} />
      <Stat label="Refunds waiting" value={refunds.pending} waiting={refunds.pending > 0} />
      <Stat
        label="Reviews decided by AI"
        value={share(reviews.automaticShare)}
        note={reviews.checked ? `${reviews.automatic} of ${reviews.checked} checked` : 'No review checked by Jev yet'}
      />
      <Stat
        label="AI decisions changed"
        value={share(reviews.changedShare)}
        note={reviews.automatic ? `${reviews.changedByAdministrator} of ${reviews.automatic} by an administrator` : 'No AI decision yet'}
      />
      <Stat
        label="Refunds decided automatically"
        value={share(refunds.automaticShare)}
        note={refunds.requests ? `${refunds.automatic} of ${refunds.requests} requests` : 'No refund requested yet'}
      />
    </div>
  )
}

function Stat({ label, value, note, waiting }: { label: string; value: ReactNode; note?: string; waiting?: boolean }) {
  return (
    <div className="flex flex-col gap-1 rounded-[var(--radius-card)] border border-line bg-raised p-5">
      <p className="text-sm text-ink-2">{label}</p>
      <p className="font-display text-4xl font-semibold">{value}</p>
      {note && <p className="tabular text-sm text-ink-3">{note}</p>}
      {waiting !== undefined && (
        <p className="mt-0.5">{waiting ? <Badge tone="warn">Needs a decision</Badge> : <Badge>All clear</Badge>}</p>
      )}
    </div>
  )
}

function Queue({
  title,
  to,
  query,
  empty,
  children,
}: {
  title: string
  to: string
  query: { isError: boolean; error: unknown; data?: { total: number }; refetch: () => unknown }
  empty: string
  children: ReactNode
}) {
  return (
    <section>
      <div className="mb-2 flex items-baseline justify-between gap-4">
        <h2 className="text-xl font-semibold">{title}</h2>
        <Link to={to} className="text-sm text-ink-2 underline-offset-4 hover:text-ink hover:underline">
          {query.data?.total ? `Open all ${query.data.total}` : 'Open'}
        </Link>
      </div>
      {query.isError ? (
        <ErrorState error={query.error} retry={() => query.refetch()} />
      ) : !query.data ? (
        <Skeleton className="h-32" />
      ) : query.data.total === 0 ? (
        <p className="border-t border-line py-3.5 text-sm text-ink-3">{empty}</p>
      ) : (
        <ul className="divide-y divide-line border-y border-line">{children}</ul>
      )}
    </section>
  )
}

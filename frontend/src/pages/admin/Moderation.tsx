import { Link } from 'react-router'
import type { DecisionSource, ModerationReview, ReviewStatus } from '@/api/types'
import { Badge } from '@/components/Badge'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Pagination } from '@/components/Pagination'
import { Stars } from '@/components/Stars'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { dateTime, percent, sentimentLabel } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useModerationMutations, useModerationQueue } from '@/queries/admin'

const LIMIT = 10

const sorts = [
  { value: 'createdAt:asc', label: 'Oldest first' },
  { value: 'createdAt:desc', label: 'Newest first' },
  { value: 'abuseProbability:desc', label: 'Most likely abuse' },
]

const decidedBy: Record<DecisionSource, string> = {
  ai: 'by Jev',
  policy: 'because Jev could not check it',
  admin: 'by an administrator',
}

export default function Moderation() {
  // "all" stands for no filter, since an empty value in the URL means the default.
  const url = useUrlState<'status' | 'source' | 'orderBy' | 'order' | 'offset'>({
    status: 'flagged',
    orderBy: 'createdAt',
    order: 'asc',
  })
  const status = url.get('status')
  const queue = useModerationQueue({
    status: status === 'all' ? undefined : (status as ReviewStatus),
    decisionSource: (url.get('source') || undefined) as DecisionSource | undefined,
    orderBy: url.get('orderBy'),
    order: url.get('order') as 'asc' | 'desc',
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  })

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Moderation</h1>
        <div className="flex flex-wrap gap-3">
          <label>
            <span className="sr-only">Status</span>
            <select className="field" value={status} onChange={(e) => url.set({ status: e.target.value })}>
              <option value="flagged">Waiting for a decision</option>
              <option value="hidden">Hidden</option>
              <option value="all">Waiting and hidden</option>
            </select>
          </label>
          <label>
            <span className="sr-only">Status set by</span>
            <select className="field" value={url.get('source')} onChange={(e) => url.set({ source: e.target.value })}>
              <option value="">Set by anyone</option>
              <option value="ai">Set by Jev</option>
              <option value="policy">Not checked by Jev</option>
              <option value="admin">Set by an administrator</option>
            </select>
          </label>
          <label>
            <span className="sr-only">Sort</span>
            <select
              className="field"
              value={`${url.get('orderBy')}:${url.get('order')}`}
              onChange={(e) => {
                const [orderBy, order] = e.target.value.split(':')
                url.set({ orderBy, order })
              }}
            >
              {sorts.map((s) => (
                <option key={s.value} value={s.value}>
                  {s.label}
                </option>
              ))}
            </select>
          </label>
        </div>
      </div>

      {queue.isError ? (
        <ErrorState error={queue.error} retry={() => queue.refetch()} />
      ) : !queue.data ? (
        <div className="flex flex-col gap-4" aria-hidden>
          <Skeleton className="h-44" />
          <Skeleton className="h-44" />
        </div>
      ) : queue.data.items.length === 0 ? (
        <EmptyState title={status === 'flagged' ? 'No reviews are waiting.' : 'No reviews match these filters.'}>
          New reviews that Jev is unsure about, or could not check, land here.
        </EmptyState>
      ) : (
        <>
          <ul className={`flex flex-col gap-4 transition-opacity ${queue.isPlaceholderData ? 'opacity-60' : ''}`}>
            {queue.data.items.map((r) => (
              <ReviewCard key={r.id} review={r} />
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

function ReviewCard({ review }: { review: ModerationReview }) {
  const { decide, remove } = useModerationMutations()
  const error = decide.error ?? remove.error
  const busy = decide.isPending || remove.isPending

  return (
    <li className="rounded-[var(--radius-card)] border border-line bg-raised">
      <div className="flex flex-col gap-3 p-5">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
          <Link to={`/games/${review.game.id}`} className="font-medium hover:underline">
            {review.game.title}
          </Link>
          <Stars value={review.rating} size="size-3.5" />
          <span className="text-sm text-ink-3">
            {review.author.name} · {dateTime(review.createdAt)}
          </span>
        </div>
        <p className="max-w-[75ch] whitespace-pre-line text-ink-2">{review.text}</p>
        <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm text-ink-2">
          {review.status === 'hidden' ? (
            <Badge>Hidden {decidedBy[review.decisionSource]}</Badge>
          ) : (
            <Badge tone="warn">Flagged {decidedBy[review.decisionSource]}</Badge>
          )}
          {review.abuseProbability !== null && (
            <span>
              Abuse <span className="tabular font-medium text-ink">{percent(review.abuseProbability)}</span>
            </span>
          )}
          {review.sentimentScore !== null && (
            <span>
              Sentiment <span className="font-medium text-ink">{sentimentLabel(review.sentimentScore).toLowerCase()}</span>
            </span>
          )}
        </div>
      </div>
      <footer className="flex flex-wrap items-center gap-2 border-t border-line px-5 py-3">
        <Button
          size="sm"
          variant="secondary"
          disabled={busy}
          loading={decide.isPending && decide.variables.decision === 'approve'}
          onClick={() => decide.mutate({ id: review.id, decision: 'approve' })}
        >
          {review.status === 'hidden' ? 'Show the review' : 'Approve'}
        </Button>
        {review.status !== 'hidden' && (
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            loading={decide.isPending && decide.variables.decision === 'hide'}
            onClick={() => decide.mutate({ id: review.id, decision: 'hide' })}
          >
            Hide
          </Button>
        )}
        <ConfirmButton label="Delete" confirm="Delete for good" loading={remove.isPending} onConfirm={() => remove.mutate(review.id)} />
        {error && (
          <p role="alert" className="text-sm text-danger">
            {error.message}
          </p>
        )}
      </footer>
    </li>
  )
}

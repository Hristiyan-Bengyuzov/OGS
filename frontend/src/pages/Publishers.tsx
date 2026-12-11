import { useQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'react-router'
import type { Publisher } from '@/api/types'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { plural } from '@/lib/format'
import { usePublishers } from '@/queries/catalog'
import { keys } from '@/queries/keys'
import { publisherService } from '@/services/publisherService'

const LIMIT = 24

export default function Publishers() {
  const [offset, setOffset] = useState(0)
  const publishers = usePublishers({ limit: LIMIT, offset, orderBy: 'name', order: 'asc' })
  const items = publishers.data?.items ?? []

  // The API has no game count on a publisher; a one-item page of its games carries the total.
  const counts = useQueries({
    queries: items.map((p) => ({
      queryKey: keys.publisherGames(p.id, { limit: 1 }),
      queryFn: () => publisherService.games(p.id, { limit: 1 }),
      select: (page: { total: number }) => page.total,
      staleTime: 60_000,
    })),
  })

  return (
    <Page>
      <h1 className="mb-10 text-4xl font-bold sm:text-5xl">Publishers</h1>
      {publishers.isError ? (
        <ErrorState error={publishers.error} retry={() => publishers.refetch()} />
      ) : !publishers.data ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-40" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <EmptyState title="No publishers yet." />
      ) : (
        <>
          <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((p, i) => (
              <li key={p.id}>
                <PublisherCard publisher={p} count={counts[i]?.data} />
              </li>
            ))}
          </ul>
          <div className="mt-12 flex justify-center">
            <Pagination {...publishers.data} onChange={setOffset} />
          </div>
        </>
      )}
    </Page>
  )
}

export function PublisherLogo({ publisher, size = 'size-12' }: { publisher: Publisher; size?: string }) {
  return publisher.logoUrl ? (
    <img src={publisher.logoUrl} alt="" className={`${size} rounded-lg bg-raised-2 object-contain`} />
  ) : (
    <span className={`${size} flex items-center justify-center rounded-lg bg-raised-2 font-display text-lg font-bold text-ink-2`}>
      {publisher.name
        .split(/\s+/)
        .filter((w) => /\w/.test(w))
        .slice(0, 2)
        .map((w) => w[0])
        .join('')
        .toUpperCase()}
    </span>
  )
}

function PublisherCard({ publisher, count }: { publisher: Publisher; count?: number }) {
  return (
    <Link
      to={`/publishers/${publisher.id}`}
      className="flex h-full flex-col gap-4 rounded-[var(--radius-card)] border border-line p-5 transition-[border-color,translate] duration-300 ease-[var(--ease-out)] hover:-translate-y-0.5 hover:border-line-strong"
    >
      <div className="flex items-center gap-4">
        <PublisherLogo publisher={publisher} />
        <div className="min-w-0">
          <h2 className="truncate font-sans text-lg font-semibold tracking-normal">{publisher.name}</h2>
          <p className="tabular text-sm text-ink-3">{count === undefined ? ' ' : plural(count, 'game')}</p>
        </div>
      </div>
      {publisher.description && <p className="line-clamp-3 text-sm text-ink-2">{publisher.description}</p>}
    </Link>
  )
}

import { ExternalLink } from 'lucide-react'
import { useParams } from 'react-router'
import type { GameSort } from '@/api/types'
import { GameGrid, GameGridSkeleton } from '@/components/GameCard'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { plural } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useOwnedGameIds } from '@/queries/account'
import { usePublisher, usePublisherGames } from '@/queries/catalog'
import { PublisherLogo } from './Publishers'

const LIMIT = 20

export default function PublisherDetails() {
  const id = Number(useParams().publisherId)
  const publisher = usePublisher(id)
  const url = useUrlState<'orderBy' | 'order' | 'offset'>({ orderBy: 'releaseDate', order: 'desc' })
  const games = usePublisherGames(id, {
    orderBy: url.get('orderBy') as GameSort,
    order: url.get('order') as 'asc' | 'desc',
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  })
  const owned = useOwnedGameIds()

  if (publisher.isError)
    return (
      <Page>
        <ErrorState error={publisher.error} retry={() => publisher.refetch()} />
      </Page>
    )

  const p = publisher.data
  return (
    <Page>
      <header className="mb-12 flex flex-col gap-5 border-b border-line pb-10">
        {p ? (
          <>
            <div className="flex items-center gap-5">
              <PublisherLogo publisher={p} size="size-16" />
              <h1 className="text-4xl font-bold sm:text-5xl">{p.name}</h1>
            </div>
            {p.description && <p className="max-w-[65ch] text-lg text-ink-2">{p.description}</p>}
            {p.website && (
              <a
                href={p.website}
                target="_blank"
                rel="noreferrer"
                className="inline-flex w-fit items-center gap-1.5 text-sm text-ink-2 underline decoration-line-strong underline-offset-4 hover:text-ink"
              >
                {p.website.replace(/^https?:\/\//, '')} <ExternalLink className="size-3.5" />
              </a>
            )}
          </>
        ) : (
          <>
            <Skeleton className="h-16 w-72" />
            <Skeleton className="h-6 w-full max-w-xl" />
          </>
        )}
      </header>

      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <h2 className="text-2xl font-semibold">{games.data ? plural(games.data.total, 'game') : 'Games'}</h2>
        <label>
          <span className="sr-only">Sort</span>
          <select
            className="field w-52"
            value={`${url.get('orderBy')}:${url.get('order')}`}
            onChange={(e) => {
              const [orderBy, order] = e.target.value.split(':')
              url.set({ orderBy, order })
            }}
          >
            <option value="releaseDate:desc">Newest first</option>
            <option value="rating:desc">Highest rated</option>
            <option value="sentiment:desc">Best sentiment</option>
            <option value="title:asc">Title, A to Z</option>
            <option value="price:asc">Price, low to high</option>
            <option value="price:desc">Price, high to low</option>
          </select>
        </label>
      </div>

      {games.isError ? (
        <ErrorState error={games.error} retry={() => games.refetch()} />
      ) : !games.data ? (
        <GameGridSkeleton count={5} />
      ) : games.data.items.length === 0 ? (
        <EmptyState title="This publisher has no games in the store yet." />
      ) : (
        <>
          <GameGrid games={games.data.items} owned={owned.data} />
          <div className="mt-12 flex justify-center">
            <Pagination {...games.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}
    </Page>
  )
}

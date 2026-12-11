import { Search, X } from 'lucide-react'
import { useRef, useState, type ReactNode } from 'react'
import type { GameSort } from '@/api/types'
import { GameGrid, GameGridSkeleton } from '@/components/GameCard'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState } from '@/components/States'
import { useUrlState } from '@/lib/useUrlState'
import { useOwnedGameIds } from '@/queries/account'
import { useGames, useGenres, usePublishers } from '@/queries/catalog'

const LIMIT = 20

const sorts: { value: string; label: string }[] = [
  { value: 'title:asc', label: 'Title, A to Z' },
  { value: 'releaseDate:desc', label: 'Newest first' },
  { value: 'releaseDate:asc', label: 'Oldest first' },
  { value: 'price:asc', label: 'Price, low to high' },
  { value: 'price:desc', label: 'Price, high to low' },
]

type Key = 'search' | 'genreId' | 'publisherId' | 'minPrice' | 'maxPrice' | 'orderBy' | 'order' | 'offset'

export default function Games() {
  const url = useUrlState<Key>({ orderBy: 'title', order: 'asc' })
  const genres = useGenres()
  const publishers = usePublishers({ limit: 100 })
  const owned = useOwnedGameIds()

  // Prices are typed in whole units and sent in cents.
  const toCents = (v?: number) => (v === undefined ? undefined : Math.round(v * 100))
  const filters = {
    search: url.get('search') || undefined,
    genreId: url.num('genreId'),
    publisherId: url.num('publisherId'),
    minPrice: toCents(url.num('minPrice')),
    maxPrice: toCents(url.num('maxPrice')),
    orderBy: url.get('orderBy') as GameSort,
    order: url.get('order') as 'asc' | 'desc',
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  }
  const games = useGames(filters)

  const [query, setQuery] = useState(url.get('search'))
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)
  const onSearch = (value: string) => {
    setQuery(value)
    clearTimeout(timer.current)
    timer.current = setTimeout(() => url.set({ search: value.trim() }), 300)
  }

  const activeGenre = filters.genreId
  const hasFilters = !!(filters.search || filters.genreId || filters.publisherId || filters.minPrice !== undefined || filters.maxPrice !== undefined)

  return (
    <Page>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Games</h1>
        {games.data && (
          <p className="tabular text-sm text-ink-3" aria-live="polite">
            {games.data.total} {games.data.total === 1 ? 'game' : 'games'}
          </p>
        )}
      </div>

      <div className="mb-6 flex flex-col gap-4">
        <div className="flex flex-col gap-3 sm:flex-row">
          <label className="relative flex-1">
            <span className="sr-only">Search games</span>
            <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-3" />
            <input
              type="search"
              value={query}
              onChange={(e) => onSearch(e.target.value)}
              placeholder="Search by title"
              className="field pl-9"
            />
          </label>
          <label className="sm:w-56">
            <span className="sr-only">Sort</span>
            <select
              className="field"
              value={`${filters.orderBy}:${filters.order}`}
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

        <div className="flex flex-wrap items-center gap-3">
          <label className="w-full sm:w-52">
            <span className="sr-only">Publisher</span>
            <select className="field" value={url.get('publisherId')} onChange={(e) => url.set({ publisherId: e.target.value })}>
              <option value="">All publishers</option>
              {publishers.data?.items.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
          <fieldset className="flex items-center gap-2">
            <legend className="sr-only">Price</legend>
            <input
              type="number"
              min={0}
              inputMode="decimal"
              placeholder="Min"
              aria-label="Minimum price"
              defaultValue={url.get('minPrice')}
              onBlur={(e) => url.set({ minPrice: e.target.value })}
              onKeyDown={(e) => e.key === 'Enter' && url.set({ minPrice: e.currentTarget.value })}
              className="field w-24"
            />
            <span className="text-ink-3">to</span>
            <input
              type="number"
              min={0}
              inputMode="decimal"
              placeholder="Max"
              aria-label="Maximum price"
              defaultValue={url.get('maxPrice')}
              onBlur={(e) => url.set({ maxPrice: e.target.value })}
              onKeyDown={(e) => e.key === 'Enter' && url.set({ maxPrice: e.currentTarget.value })}
              className="field w-24"
            />
          </fieldset>
          {hasFilters && (
            <button
              className="press inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm text-ink-2 hover:text-ink"
              onClick={() => {
                setQuery('')
                url.set({ search: '', genreId: '', publisherId: '', minPrice: '', maxPrice: '' })
              }}
            >
              <X className="size-3.5" /> Clear filters
            </button>
          )}
        </div>

        <div className="-mx-1 flex gap-2 overflow-x-auto px-1 pb-1" role="group" aria-label="Genre">
          <GenreChip active={!activeGenre} onClick={() => url.set({ genreId: '' })}>
            All genres
          </GenreChip>
          {genres.data?.items.map((g) => (
            <GenreChip key={g.id} active={activeGenre === g.id} onClick={() => url.set({ genreId: g.id })}>
              {g.name}
            </GenreChip>
          ))}
        </div>
      </div>

      {games.isError ? (
        <ErrorState error={games.error} retry={() => games.refetch()} />
      ) : !games.data ? (
        <GameGridSkeleton />
      ) : games.data.items.length === 0 ? (
        <EmptyState title="No games match these filters.">Try another genre or widen the price range.</EmptyState>
      ) : (
        <div className={`transition-opacity duration-200 ${games.isPlaceholderData ? 'opacity-60' : ''}`}>
          <GameGrid games={games.data.items} owned={owned.data} />
          <div className="mt-12 flex justify-center">
            <Pagination {...games.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </div>
      )}
    </Page>
  )
}

function GenreChip({ active, onClick, children }: { active: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button
      onClick={onClick}
      aria-pressed={active}
      className={`press h-8 shrink-0 rounded-full border px-3.5 text-sm ${
        active ? 'border-ink bg-ink text-ground' : 'border-line text-ink-2 hover:border-line-strong hover:text-ink'
      }`}
    >
      {children}
    </button>
  )
}

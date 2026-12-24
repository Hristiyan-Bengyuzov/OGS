import { ArrowRight } from 'lucide-react'
import { Link } from 'react-router'
import { ButtonLink } from '@/components/Button'
import { Cover } from '@/components/Cover'
import { GameGrid, GameGridSkeleton } from '@/components/GameCard'
import { ErrorState } from '@/components/States'
import { useOwnedGameIds } from '@/queries/account'
import { useGames, usePublishers } from '@/queries/catalog'
import { useAuth } from '@/lib/auth'
import { money, plural } from '@/lib/format'

export default function Home() {
  const { user } = useAuth()
  const newest = useGames({ orderBy: 'releaseDate', order: 'desc', limit: 8 })
  const topRated = useGames({ orderBy: 'rating', order: 'desc', limit: 4 })
  const publishers = usePublishers({ limit: 1 })
  const owned = useOwnedGameIds()

  const heroGames = newest.data?.items.slice(0, 3) ?? []
  const total = newest.data?.total
  // Games without reviews sort last, but a small catalog can still reach them.
  const rated = topRated.data?.items.filter((g) => g.reviewCount > 0)

  return (
    <>
      {/* Hero: what is sold, to whom, one hard fact, one action. */}
      <section className="relative overflow-hidden border-b border-line">
        <div className="mx-auto grid min-h-[calc(100dvh-4rem)] max-w-7xl items-center gap-12 px-5 py-16 sm:px-8 lg:grid-cols-[1.1fr_1fr] lg:py-10">
          <div className="flex max-w-xl flex-col items-start gap-7 animate-enter">
            <h1 className="text-[clamp(2.75rem,5.2vw,4.5rem)] leading-[0.98] font-bold">
              PC games from independent studios. Buy once, keep the file.
            </h1>
            <p className="max-w-[46ch] text-lg text-ink-2">
              {total !== undefined && publishers.data ? (
                <>
                  <span className="tabular text-ink">{plural(total, 'game')}</span> from{' '}
                  <span className="tabular text-ink">{plural(publishers.data.total, 'publisher')}</span>, downloadable
                  from your library as often as you like. Player guides for every game, refunds within 14 days.
                </>
              ) : (
                <>Downloadable from your library as often as you like. Player guides for every game, refunds within 14 days.</>
              )}
            </p>
            <div className="flex flex-wrap gap-3">
              <ButtonLink to="/games" size="lg">
                Browse games <ArrowRight className="size-4" />
              </ButtonLink>
              {!user && (
                <ButtonLink to="/register" size="lg" variant="secondary">
                  Create a free account
                </ButtonLink>
              )}
            </div>
          </div>

          {/* The art is the hero picture: the store's real stock, newest first, newest largest. */}
          <div className="grid grid-cols-2 gap-4 sm:gap-5" aria-label="Newest games">
            {heroGames.length === 0 && newest.isPending
              ? Array.from({ length: 3 }, (_, i) => (
                  <div key={i} className={`aspect-video animate-pulse rounded-[var(--radius-card)] bg-raised ${i === 0 ? 'col-span-2' : ''}`} />
                ))
              : heroGames.slice(0, 3).map((g, i) => (
                  <Link
                    key={g.id}
                    to={`/games/${g.id}`}
                    className={`group block animate-enter ${i === 0 ? 'col-span-2' : ''}`}
                    style={{ animationDelay: `${120 + i * 70}ms` }}
                  >
                    <div className="transition-transform duration-300 ease-[var(--ease-out)] group-hover:-translate-y-0.5">
                      <Cover
                        src={g.coverUrl}
                        title={g.title}
                        className="rounded-[var(--radius-card)] shadow-[0_20px_40px_-20px_rgb(0_0_0/0.55)] ring-1 ring-line"
                      />
                      <div className="mt-3 flex items-baseline justify-between gap-3">
                        <p className={`truncate font-medium ${i === 0 ? 'text-base' : 'text-sm'}`}>{g.title}</p>
                        <p className="tabular shrink-0 text-sm text-ink-3">{money(g.price, g.currency)}</p>
                      </div>
                    </div>
                  </Link>
                ))}
          </div>
        </div>
      </section>

      <section className="mx-auto max-w-7xl px-5 py-16 sm:px-8 sm:py-20">
        <div className="mb-8 flex flex-wrap items-baseline justify-between gap-x-6 gap-y-2">
          <h2 className="text-3xl font-semibold sm:text-4xl">New releases</h2>
          <Link to="/games?orderBy=releaseDate&order=desc" className="text-sm text-ink-2 underline-offset-4 hover:text-ink hover:underline">
            All games by release date
          </Link>
        </div>
        {newest.isError ? (
          <ErrorState error={newest.error} retry={() => newest.refetch()} />
        ) : newest.data ? (
          <GameGrid games={newest.data.items} owned={owned.data} />
        ) : (
          <GameGridSkeleton />
        )}
      </section>

      {/* Nothing to show until the first review is written. */}
      {(!rated || rated.length > 0) && !topRated.isError && (
        <section className="bg-tone-soft">
          <div className="mx-auto max-w-7xl px-5 py-16 sm:px-8 sm:py-20">
            <div className="mb-8 flex flex-wrap items-baseline justify-between gap-x-6 gap-y-2">
              <h2 className="text-3xl font-semibold sm:text-4xl">Top rated</h2>
              <Link to="/games?orderBy=rating&order=desc" className="text-sm text-ink-2 underline-offset-4 hover:text-ink hover:underline">
                All games by rating
              </Link>
            </div>
            {rated ? <GameGrid games={rated} owned={owned.data} /> : <GameGridSkeleton count={4} />}
          </div>
        </section>
      )}

      {!user && (
        <section className="mx-auto max-w-7xl px-5 py-20 sm:px-8 sm:py-28">
          <div className="flex flex-col items-start gap-6 lg:flex-row lg:items-end lg:justify-between">
            <h2 className="max-w-2xl text-[clamp(2.25rem,5vw,4rem)] leading-[1] font-bold">
              One account for your games, receipts and guides.
            </h2>
            <ButtonLink to="/register" size="lg">
              Create a free account <ArrowRight className="size-4" />
            </ButtonLink>
          </div>
        </section>
      )}
    </>
  )
}

import { Link } from 'react-router'
import type { Game } from '@/api/types'
import { money, year } from '@/lib/format'
import { Cover } from './Cover'

export function GameCard({ game, owned }: { game: Game; owned?: boolean }) {
  return (
    <Link
      to={`/games/${game.id}`}
      className="group flex flex-col gap-3 rounded-[var(--radius-card)] transition-transform duration-300 ease-[var(--ease-out)] hover:-translate-y-0.5"
    >
      <Cover src={game.coverUrl} title={game.title} className="rounded-[var(--radius-card)] ring-1 ring-line" />
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className="truncate font-sans text-[0.9375rem] font-semibold tracking-normal">{game.title}</h3>
          <p className="truncate text-sm text-ink-3">
            {game.publisher.name} · {year(game.releaseDate)}
          </p>
        </div>
        <p className="tabular shrink-0 text-[0.9375rem] font-medium">
          {owned ? <span className="text-tone-ink">Owned</span> : money(game.price, game.currency)}
        </p>
      </div>
    </Link>
  )
}

export function GameGrid({ games, owned }: { games: Game[]; owned?: Set<number> }) {
  return (
    <div className="grid gap-x-5 gap-y-8 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
      {games.map((g) => (
        <GameCard key={g.id} game={g} owned={owned?.has(g.id)} />
      ))}
    </div>
  )
}

export function GameGridSkeleton({ count = 8 }: { count?: number }) {
  return (
    <div className="grid gap-x-5 gap-y-8 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4" aria-hidden>
      {Array.from({ length: count }, (_, i) => (
        <div key={i} className="flex flex-col gap-3">
          <div className="aspect-video animate-pulse rounded-[var(--radius-card)] bg-raised" />
          <div className="h-4 w-3/4 animate-pulse rounded bg-raised" />
          <div className="h-3 w-1/2 animate-pulse rounded bg-raised" />
        </div>
      ))}
    </div>
  )
}

import { Plus } from 'lucide-react'
import { Link } from 'react-router'
import type { Game } from '@/api/types'
import { Badge } from '@/components/Badge'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Cover } from '@/components/Cover'
import { Dialog } from '@/components/Dialog'
import { Pagination } from '@/components/Pagination'
import { SearchInput } from '@/components/SearchInput'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { money, year } from '@/lib/format'
import { discardDraft, getDraft, isUnsaved, useGameDrafts, type DraftKey } from '@/lib/gameDrafts'
import { useUrlState } from '@/lib/useUrlState'
import { useRemoveGame, useSuggestGenres } from '@/queries/admin'
import { useGame, useGames } from '@/queries/catalog'
import { GameForm } from './GameForm'

const LIMIT = 20

export function GamesTab() {
  // The open editor is in the URL ("new" or a game id), because game pages link straight to it.
  const url = useUrlState<'search' | 'game' | 'offset'>()
  const offset = url.num('offset') ?? 0
  const games = useGames({ search: url.get('search') || undefined, orderBy: 'title', order: 'asc', limit: LIMIT, offset })
  const suggest = useSuggestGenres()
  const drafts = useGameDrafts()

  const open = (game: number | 'new' | '') => url.set({ game, offset: offset || '' })
  const editing = url.get('game')
  // Unsaved changes stay for the next time; a finished editor starts clean.
  const close = (key: DraftKey) => {
    const draft = getDraft(key)
    if (!draft.saving && !isUnsaved(draft)) discardDraft(key)
    open('')
  }

  return (
    <>
      <div className="mb-6 flex flex-wrap gap-3">
        <SearchInput label="Search by title" value={url.get('search')} onSearch={(search) => url.set({ search })} />
        <Button onClick={() => open('new')}>
          <Plus className="size-4" /> {isUnsaved(drafts.get('new')) ? 'Continue the new game' : 'Add game'}
        </Button>
      </div>

      {games.isError ? (
        <ErrorState error={games.error} retry={() => games.refetch()} />
      ) : !games.data ? (
        <Skeleton className="h-96" />
      ) : games.data.items.length === 0 ? (
        <EmptyState title={url.get('search') ? 'No games match this title.' : 'No games yet.'}>
          A game needs a publisher; genres, cover and file can follow later.
        </EmptyState>
      ) : (
        <>
          <ul className={`divide-y divide-line border-y border-line transition-opacity ${games.isPlaceholderData ? 'opacity-60' : ''}`}>
            {games.data.items.map((g) => (
              <GameRow key={g.id} game={g} unsaved={isUnsaved(drafts.get(g.id))} onEdit={() => open(g.id)} />
            ))}
          </ul>
          <div className="mt-10 flex justify-center">
            <Pagination {...games.data} onChange={(next) => url.set({ offset: next })} />
          </div>
        </>
      )}

      {editing === 'new' ? (
        <Dialog title="Add game" onClose={() => close('new')}>
          <GameForm
            suggest={suggest}
            onClose={() => close('new')}
            onCreated={(game) => {
              if (game.description) suggest.mutate(game.id)
              open(game.id)
            }}
          />
        </Dialog>
      ) : (
        Number(editing) > 0 && <EditGame key={editing} id={Number(editing)} suggest={suggest} onClose={() => close(Number(editing))} />
      )}
    </>
  )
}

function EditGame({ id, suggest, onClose }: { id: number; suggest: ReturnType<typeof useSuggestGenres>; onClose: () => void }) {
  const game = useGame(id)
  return (
    <Dialog title={game.data?.title ?? 'Game'} onClose={onClose}>
      {game.isError ? (
        <ErrorState error={game.error} retry={() => game.refetch()} />
      ) : !game.data ? (
        <Skeleton className="h-96" />
      ) : (
        <GameForm game={game.data} suggest={suggest} onClose={onClose} />
      )}
    </Dialog>
  )
}

function GameRow({ game, unsaved, onEdit }: { game: Game; unsaved: boolean; onEdit: () => void }) {
  const remove = useRemoveGame()
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3 sm:px-3">
      <div className="w-24 shrink-0">
        {game.coverUrl ? (
          <Cover src={game.coverUrl} title={game.title} className="rounded-md ring-1 ring-line" />
        ) : (
          <div className="flex aspect-video items-center justify-center rounded-md border border-dashed border-line text-xs text-ink-3">No cover</div>
        )}
      </div>
      <div className="min-w-0 flex-1 basis-56">
        <Link to={`/games/${game.id}`} className="block truncate font-medium hover:underline">
          {game.title}
        </Link>
        <p className="truncate text-sm text-ink-3">
          {game.publisher.name} · {year(game.releaseDate)}
          {game.genres.length > 0 && ` · ${game.genres.map((g) => g.name).join(', ')}`}
        </p>
      </div>
      {unsaved && <Badge tone="tone">Unsaved changes</Badge>}
      {!game.file && <Badge tone="warn">No game file</Badge>}
      <span className="tabular w-20 text-right font-medium">{money(game.price, game.currency)}</span>
      <div className="flex flex-wrap items-center gap-2">
        <Button size="sm" variant="secondary" onClick={onEdit}>
          Edit
        </Button>
        <ConfirmButton label="Delete" confirm="Remove from the store" loading={remove.isPending} onConfirm={() => remove.mutate(game.id)} />
      </div>
      {remove.isError && (
        <p role="alert" className="basis-full text-sm text-danger">
          {remove.error.message}
        </p>
      )}
    </li>
  )
}

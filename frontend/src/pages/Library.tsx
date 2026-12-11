import { Download } from 'lucide-react'
import { Link } from 'react-router'
import type { LibraryEntry } from '@/api/types'
import { Button } from '@/components/Button'
import { Cover } from '@/components/Cover'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState } from '@/components/States'
import { bytes, date, plural } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useLibrary } from '@/queries/account'
import { useDownload } from '@/queries/commerce'

const LIMIT = 24

export default function Library() {
  const url = useUrlState<'offset'>()
  const library = useLibrary({ orderBy: 'acquiredAt', order: 'desc', limit: LIMIT, offset: url.num('offset') ?? 0 })

  return (
    <Page>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Library</h1>
        {library.data && <p className="tabular text-sm text-ink-3">{plural(library.data.total, 'game')}</p>}
      </div>

      {library.isError ? (
        <ErrorState error={library.error} retry={() => library.refetch()} />
      ) : !library.data ? (
        <div className="grid gap-x-5 gap-y-8 sm:grid-cols-2 lg:grid-cols-3" aria-hidden>
          {Array.from({ length: 3 }, (_, i) => (
            <div key={i} className="aspect-video animate-pulse rounded-[var(--radius-card)] bg-raised" />
          ))}
        </div>
      ) : library.data.items.length === 0 ? (
        <div className="max-w-3xl">
          <EmptyState title="No games yet.">
            Games you buy land here, ready to download.{' '}
            <Link to="/games" className="underline underline-offset-4 hover:text-ink">
              Browse games
            </Link>
          </EmptyState>
        </div>
      ) : (
        <>
          <ul className="grid gap-x-5 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
            {library.data.items.map((entry) => (
              <LibraryItem key={entry.id} entry={entry} />
            ))}
          </ul>
          <div className="mt-12 flex justify-center">
            <Pagination {...library.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}
    </Page>
  )
}

function LibraryItem({ entry }: { entry: LibraryEntry }) {
  const download = useDownload()
  const { game } = entry
  const title = game.inCatalog ? (
    <Link to={`/games/${game.id}`} className="hover:underline">
      {game.title}
    </Link>
  ) : (
    game.title
  )

  return (
    <li className="flex flex-col gap-3">
      <Cover src={game.coverUrl} title={game.title} className="rounded-[var(--radius-card)] ring-1 ring-line" />
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="truncate font-sans text-[0.9375rem] font-semibold tracking-normal">{title}</h2>
          <p className="truncate text-sm text-ink-3">
            {game.publisher.name} · Bought {date(entry.acquiredAt)}
          </p>
        </div>
        {!game.inCatalog && (
          <span className="shrink-0 rounded-full bg-tone-soft px-2.5 py-0.5 text-xs text-tone-ink">No longer sold</span>
        )}
      </div>
      <div className="flex items-center justify-between gap-3">
        <p className="tabular text-sm text-ink-3">
          {game.file ? `${bytes(game.file.size)} · ` : ''}
          {entry.downloadCount === 0 ? 'Not downloaded yet' : `Downloaded ${plural(entry.downloadCount, 'time')}`}
        </p>
        {game.file ? (
          <Button
            size="sm"
            variant="secondary"
            loading={download.isPending}
            onClick={() => download.mutate({ gameId: game.id, name: game.file!.fileName })}
          >
            <Download className="size-3.5" /> Download
          </Button>
        ) : (
          <span className="text-sm text-ink-3">File coming soon</span>
        )}
      </div>
      {download.isError && <p className="text-sm text-danger">{download.error.message}</p>}
    </li>
  )
}

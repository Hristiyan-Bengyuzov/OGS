import { ArrowLeft, Eye, ThumbsDown, ThumbsUp } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { guideCategories, type GuideCategory, type GuideFilters } from '@/api/types'
import { Button } from '@/components/Button'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date, plural } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useOwnedGameIds } from '@/queries/account'
import { useGame, useGuides } from '@/queries/catalog'
import { useCreateGuide } from '@/queries/guides'

const LIMIT = 20
const sorts = [
  { value: 'helpfulness:desc', label: 'Most helpful' },
  { value: 'viewCount:desc', label: 'Most viewed' },
  { value: 'createdAt:desc', label: 'Newest' },
  { value: 'title:asc', label: 'Title, A to Z' },
]

export default function GameGuides() {
  const gameId = Number(useParams().gameId)
  const game = useGame(gameId)
  const url = useUrlState<'category' | 'orderBy' | 'order' | 'offset'>({ orderBy: 'helpfulness', order: 'desc' })
  const { user } = useAuth()
  const owned = useOwnedGameIds()
  const canWrite = user?.role === 'customer' && owned.data?.has(gameId)

  const guides = useGuides(gameId, {
    category: (url.get('category') || undefined) as GuideCategory | undefined,
    orderBy: url.get('orderBy') as GuideFilters['orderBy'],
    order: url.get('order') as 'asc' | 'desc',
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  })

  return (
    <Page narrow>
      <Link to={`/games/${gameId}`} className="mb-4 inline-flex items-center gap-1.5 text-sm text-ink-2 hover:text-ink">
        <ArrowLeft className="size-4" /> {game.data?.title ?? 'Game'}
      </Link>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Guides</h1>
        {guides.data && <p className="tabular text-sm text-ink-3">{plural(guides.data.total, 'guide')}</p>}
      </div>

      {canWrite && <NewGuide gameId={gameId} />}

      <div className="mb-6 grid grid-cols-2 gap-3 sm:flex">
        <label className="sm:w-52">
          <span className="sr-only">Category</span>
          <select className="field capitalize" value={url.get('category')} onChange={(e) => url.set({ category: e.target.value })}>
            <option value="">All categories</option>
            {guideCategories.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
        </label>
        <label className="sm:w-52">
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

      {guides.isError ? (
        <ErrorState error={guides.error} retry={() => guides.refetch()} />
      ) : !guides.data ? (
        <Skeleton className="h-64" />
      ) : guides.data.items.length === 0 ? (
        <EmptyState title="No guides here yet.">
          {canWrite ? 'You own this game, so you can write the first one above.' : 'Owners of the game can write one.'}
        </EmptyState>
      ) : (
        <>
          <ul className="divide-y divide-line border-y border-line">
            {guides.data.items.map((g) => (
              <li key={g.id}>
                <Link to={`/guides/${g.id}`} className="flex flex-col gap-1.5 py-4 transition-colors hover:bg-raised sm:px-3">
                  <span className="flex items-center gap-2">
                    <span className="rounded-full bg-tone-soft px-2.5 py-0.5 text-xs text-tone-ink capitalize">{g.category}</span>
                    <span className="font-medium">{g.title}</span>
                  </span>
                  <span className="tabular flex flex-wrap gap-x-4 gap-y-1 text-sm text-ink-3">
                    <span>
                      {g.author.name} · {date(g.createdAt)}
                    </span>
                    <span className="flex items-center gap-1">
                      <ThumbsUp className="size-3.5" /> {g.helpfulVotes}
                    </span>
                    <span className="flex items-center gap-1">
                      <ThumbsDown className="size-3.5" /> {g.notHelpfulVotes}
                    </span>
                    <span className="flex items-center gap-1">
                      <Eye className="size-3.5" /> {g.viewCount}
                    </span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
          <div className="mt-10 flex justify-center">
            <Pagination {...guides.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}
    </Page>
  )
}

function NewGuide({ gameId }: { gameId: number }) {
  const create = useCreateGuide(gameId)
  const navigate = useNavigate()
  const [title, setTitle] = useState('')
  const [category, setCategory] = useState<GuideCategory>('walkthrough')

  const submit = (e: FormEvent) => {
    e.preventDefault()
    create.mutate({ title: title.trim(), category }, { onSuccess: (g) => navigate(`/guides/${g.id}?edit=1`) })
  }

  return (
    <form onSubmit={submit} className="mb-8 flex flex-col gap-3 rounded-[var(--radius-card)] border border-line bg-raised p-5">
      <p className="font-medium">Write a guide</p>
      <div className="grid gap-3 sm:grid-cols-[1fr_12rem_auto]">
        <input
          className="field"
          required
          maxLength={150}
          placeholder="Title, for example: All twelve hidden shrines"
          aria-label="Guide title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        <select
          className="field capitalize"
          aria-label="Category"
          value={category}
          onChange={(e) => setCategory(e.target.value as GuideCategory)}
        >
          {guideCategories.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </select>
        <Button type="submit" loading={create.isPending}>
          Start writing
        </Button>
      </div>
      {create.isError && <p className="text-sm text-danger">{create.error.message}</p>}
    </form>
  )
}

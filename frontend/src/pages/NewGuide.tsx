import { ArrowLeft } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { guideCategories, type GuideCategory } from '@/api/types'
import { Button } from '@/components/Button'
import { Page } from '@/components/Layout'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useOwnedGameIds } from '@/queries/account'
import { useGame } from '@/queries/catalog'
import { useCreateGuide } from '@/queries/guides'

export default function NewGuide() {
  const gameId = Number(useParams().gameId)
  const game = useGame(gameId)
  const owned = useOwnedGameIds()
  const error = game.error ?? owned.error

  return (
    <Page narrow>
      <Link to={`/games/${gameId}/guides`} className="mb-4 inline-flex items-center gap-1.5 text-sm text-ink-2 hover:text-ink">
        <ArrowLeft className="size-4" /> {game.data ? `${game.data.title} guides` : 'Guides'}
      </Link>
      <h1 className="mb-8 text-4xl font-bold sm:text-5xl">Write a guide</h1>

      {owned.data?.has(gameId) ? (
        <NewGuideForm gameId={gameId} />
      ) : error ? (
        <ErrorState error={error} retry={() => void (game.isError ? game : owned).refetch()} />
      ) : !owned.data || owned.isFetching ? (
        // A game bought just now is missing until the list is loaded again.
        <Skeleton className="h-32" />
      ) : (
        <EmptyState title="You do not own this game.">
          Only customers who own a game can write guides for it.{' '}
          <Link to={`/games/${gameId}`} className="underline underline-offset-4 hover:text-ink">
            Go to {game.data?.title ?? 'the game'}
          </Link>
        </EmptyState>
      )}
    </Page>
  )
}

function NewGuideForm({ gameId }: { gameId: number }) {
  const create = useCreateGuide(gameId)
  const navigate = useNavigate()
  const [title, setTitle] = useState('')
  const [category, setCategory] = useState<GuideCategory>('walkthrough')

  const submit = (e: FormEvent) => {
    e.preventDefault()
    // The guide exists now, so Back must not return to this form.
    create.mutate({ title: title.trim(), category }, { onSuccess: (g) => navigate(`/guides/${g.id}/edit`, { replace: true }) })
  }

  return (
    <form onSubmit={submit} className="flex flex-col gap-3 rounded-[var(--radius-card)] border border-line bg-raised p-5">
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

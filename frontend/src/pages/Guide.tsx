import { ArrowLeft, Eye, Pencil, ThumbsDown, ThumbsUp, Trash2 } from 'lucide-react'
import { lazy, Suspense, useMemo, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import type { Guide as GuideData } from '@/api/types'
import { Button } from '@/components/Button'
import { Page } from '@/components/Layout'
import { ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date } from '@/lib/format'
import { contentOf, guideDrafts } from '@/lib/guideDrafts'
import { useGame } from '@/queries/catalog'
import { useImageUrls } from '@/queries/guideEditor'
import { useGuide, useGuideVote, useRemoveGuide } from '@/queries/guides'
import { GuideHeading, GuideSections } from './guide/GuideView'

// Readers do not need the editor, which is the largest part of this page.
const GuideEditor = lazy(() => import('./guide/GuideEditor'))

export default function Guide() {
  const guide = useGuide(Number(useParams().guideId))
  const [search, setSearch] = useSearchParams()
  const { user, isAdmin } = useAuth()

  if (guide.isError)
    return (
      <Page narrow>
        <ErrorState error={guide.error} retry={() => guide.refetch()} />
      </Page>
    )
  if (!guide.data)
    return (
      <Page narrow>
        <div className="flex flex-col gap-4" aria-hidden>
          <Skeleton className="h-5 w-32" />
          <Skeleton className="h-12 w-3/4" />
          <Skeleton className="h-64" />
        </div>
      </Page>
    )

  const g = guide.data
  const isAuthor = user?.id === g.author.id
  const editing = isAuthor && search.get('edit') === '1'
  const setEditing = (on: boolean) => setSearch(on ? { edit: '1' } : {}, { replace: true })

  if (editing)
    return (
      <Page>
        <GameLink gameId={g.gameId} />
        <Suspense fallback={<Skeleton className="h-96 max-w-3xl" />}>
          <GuideEditor guide={g} onClose={() => setEditing(false)} />
        </Suspense>
      </Page>
    )

  return (
    <Page narrow>
      <GameLink gameId={g.gameId} />
      <GuideHeading category={g.category} title={g.title}>
        <p className="tabular flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-ink-3">
          <span>
            By {g.author.name} · {date(g.createdAt)}
            {g.updatedAt !== g.createdAt && `, updated ${date(g.updatedAt)}`}
          </span>
          <span className="flex items-center gap-1">
            <Eye className="size-3.5" /> {g.viewCount.toLocaleString()} views
          </span>
        </p>
        {(isAuthor || isAdmin) && (
          <div className="flex flex-wrap items-center gap-2">
            {isAuthor && <EditButton guideId={g.id} onClick={() => setEditing(true)} />}
            <DeleteGuide guide={g} />
          </div>
        )}
      </GuideHeading>
      <Sections guide={g} />
      <Votes guide={g} canVote={!!user && !isAuthor} note={isAuthor ? 'You wrote this guide, so others vote on it.' : 'Log in to vote.'} />
    </Page>
  )
}

function Sections({ guide }: { guide: GuideData }) {
  const sections = useMemo(() => contentOf(guide).sections.map((s) => ({ id: s.key, title: s.title, body: s.body })), [guide])
  return <GuideSections sections={sections} urls={useImageUrls(guide)} />
}

function EditButton({ guideId, onClick }: { guideId: number; onClick: () => void }) {
  const unsaved = !!guideDrafts.useAll().get(guideId)?.content
  return (
    <>
      <Button size="sm" variant="secondary" onClick={onClick}>
        <Pencil className="size-3.5" /> {unsaved ? 'Continue editing' : 'Edit'}
      </Button>
      {unsaved && <span className="text-sm text-warn">You have changes that are not saved yet.</span>}
    </>
  )
}

function GameLink({ gameId }: { gameId: number }) {
  const game = useGame(gameId)
  return (
    <Link to={`/games/${gameId}/guides`} className="mb-6 inline-flex items-center gap-1.5 text-sm text-ink-2 hover:text-ink">
      <ArrowLeft className="size-4" /> {game.data ? `${game.data.title} guides` : 'Guides'}
    </Link>
  )
}

function Votes({ guide, canVote, note }: { guide: GuideData; canVote: boolean; note: string }) {
  const vote = useGuideVote(guide.id)
  const button = (helpful: boolean) => {
    const active = guide.myVote === helpful
    const Icon = helpful ? ThumbsUp : ThumbsDown
    return (
      <button
        disabled={!canVote || vote.isPending}
        aria-pressed={active}
        onClick={() => vote.mutate(active ? null : helpful)}
        className={`press tabular inline-flex h-10 items-center gap-2 rounded-full border px-4 text-sm disabled:cursor-default ${
          active ? 'border-ink bg-ink text-ground' : 'border-line-strong text-ink-2 enabled:hover:border-ink enabled:hover:text-ink'
        }`}
      >
        <Icon className="size-4" /> {helpful ? 'Helpful' : 'Not helpful'} · {helpful ? guide.helpfulVotes : guide.notHelpfulVotes}
      </button>
    )
  }
  return (
    <div className="mt-14 flex flex-col gap-3 border-t border-line pt-8">
      <p className="font-medium">Was this guide helpful?</p>
      <div className="flex flex-wrap gap-2">
        {button(true)}
        {button(false)}
      </div>
      {!canVote && <p className="text-sm text-ink-3">{note}</p>}
      {vote.isError && <p className="text-sm text-danger">{vote.error.message}</p>}
    </div>
  )
}

function DeleteGuide({ guide }: { guide: GuideData }) {
  const remove = useRemoveGuide(guide)
  const navigate = useNavigate()
  const [confirm, setConfirm] = useState(false)
  if (!confirm)
    return (
      <Button size="sm" variant="ghost" onClick={() => setConfirm(true)}>
        <Trash2 className="size-3.5" /> Delete
      </Button>
    )
  return (
    <span className="flex items-center gap-2">
      <Button
        size="sm"
        variant="danger"
        loading={remove.isPending}
        onClick={() => remove.mutate(undefined, { onSuccess: () => navigate(`/games/${guide.gameId}/guides`, { replace: true }) })}
      >
        Delete guide and its images
      </Button>
      <Button size="sm" variant="ghost" onClick={() => setConfirm(false)}>
        Keep
      </Button>
    </span>
  )
}

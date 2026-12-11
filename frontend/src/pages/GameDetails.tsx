import { BookOpen, Check, Eye, ShoppingBag, ThumbsUp } from 'lucide-react'
import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { ApiError } from '@/api/client'
import type { Game, Review } from '@/api/types'
import { Button, ButtonLink } from '@/components/Button'
import { Cover } from '@/components/Cover'
import { Page } from '@/components/Layout'
import { Pagination } from '@/components/Pagination'
import { StarInput, Stars } from '@/components/Stars'
import { ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { useCart } from '@/lib/cart'
import { date, money, plural } from '@/lib/format'
import { useOwnedGameIds } from '@/queries/account'
import { useGame, useGuides, useReviews } from '@/queries/catalog'
import { useReviewMutations } from '@/queries/reviews'

const REVIEWS = 10

// Sentiment is scored 0 to 4 by Jev.
function sentimentLabel(score: number) {
  if (score < 0.8) return 'Very negative'
  if (score < 1.6) return 'Negative'
  if (score < 2.4) return 'Mixed'
  if (score < 3.2) return 'Positive'
  return 'Very positive'
}

export default function GameDetails() {
  const id = Number(useParams().gameId)
  const game = useGame(id)

  if (game.isError)
    return (
      <Page>
        <ErrorState error={game.error} retry={() => game.refetch()} />
      </Page>
    )
  if (!game.data) return <DetailsSkeleton />

  const g = game.data
  return (
    <Page>
      <header className="mb-8 flex animate-enter flex-col gap-4">
        <div className="flex flex-wrap gap-2">
          {g.genres.map((genre) => (
            <Link
              key={genre.id}
              to={`/games?genreId=${genre.id}`}
              className="rounded-full bg-tone-soft px-3 py-1 text-xs font-medium text-tone-ink transition-colors hover:bg-tone/40"
            >
              {genre.name}
            </Link>
          ))}
        </div>
        <h1 className="text-[clamp(2.25rem,5vw,4rem)] leading-[1] font-bold">{g.title}</h1>
        <p className="text-ink-2">
          <Link to={`/publishers/${g.publisher.id}`} className="text-ink underline decoration-line-strong hover:decoration-ink">
            {g.publisher.name}
          </Link>
          <span className="mx-2 text-ink-3">·</span>
          Released {date(g.releaseDate)}
          {g.ageRating && (
            <>
              <span className="mx-2 text-ink-3">·</span>
              {g.ageRating}
            </>
          )}
        </p>
      </header>

      <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_20rem] lg:gap-10">
        <Cover
          src={g.coverUrl}
          title={g.title}
          className="animate-enter rounded-[var(--radius-card)] shadow-[0_20px_40px_-24px_rgb(0_0_0/0.55)] ring-1 ring-line"
        />
        <div className="self-start lg:sticky lg:top-24">
          <BuyPanel game={g} />
        </div>
      </div>

      <div className="mt-12 flex max-w-3xl flex-col gap-10">
        {g.description && <p className="max-w-[68ch] text-lg leading-relaxed text-ink-2">{g.description}</p>}
        <ReviewsSection game={g} />
        <GuidesPreview gameId={g.id} />
      </div>
    </Page>
  )
}

function BuyPanel({ game }: { game: Game }) {
  const { user, isAdmin } = useAuth()
  const cart = useCart()
  const owned = useOwnedGameIds()
  const navigate = useNavigate()
  const inCart = cart.has(game.id)
  const isOwned = owned.data?.has(game.id)

  return (
    <div className="flex flex-col gap-4 rounded-[var(--radius-card)] border border-line bg-raised p-5">
      <p className="tabular font-display text-3xl font-semibold">{money(game.price, game.currency)}</p>
      <div className="grid gap-2">
        {isAdmin ? (
          <ButtonLink to={`/admin/catalog?game=${game.id}`} variant="secondary">
            Edit in catalog
          </ButtonLink>
        ) : isOwned ? (
          <ButtonLink to="/library" variant="secondary">
            <Check className="size-4 text-tone-ink" /> In your library
          </ButtonLink>
        ) : inCart ? (
          <ButtonLink to="/checkout">
            <ShoppingBag className="size-4" /> Go to checkout
          </ButtonLink>
        ) : (
          <>
            <Button
              onClick={() => {
                cart.add(game)
                if (!user) navigate('/login', { state: { from: '/checkout' } })
                else navigate('/checkout')
              }}
            >
              Buy now
            </Button>
            <Button variant="secondary" onClick={() => cart.add(game)}>
              Add to cart
            </Button>
          </>
        )}
      </div>
      {!isAdmin && !isOwned && (
        <p className="w-full text-sm text-ink-3">Refundable within 14 days. Downloads from your library, no launcher.</p>
      )}
    </div>
  )
}

function ReviewsSection({ game }: { game: Game }) {
  const [offset, setOffset] = useState(0)
  const reviews = useReviews(game.id, { limit: REVIEWS, offset, orderBy: 'createdAt', order: 'desc' })
  const { user } = useAuth()
  const owned = useOwnedGameIds()
  const mine = reviews.data?.items.find((r) => r.author.id === user?.id)
  const canWrite = user?.role === 'customer' && owned.data?.has(game.id) && !mine

  return (
    <section aria-labelledby="reviews" className="flex flex-col gap-6 border-t border-line pt-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h2 id="reviews" className="text-2xl font-semibold">
          Reviews
        </h2>
        {reviews.data && reviews.data.total > 0 && (
          <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-ink-2">
            {reviews.data.averageRating !== null && (
              <span className="flex items-center gap-2">
                <Stars value={reviews.data.averageRating} />
                <span className="tabular text-ink">{reviews.data.averageRating.toFixed(1)}</span>
              </span>
            )}
            {reviews.data.averageSentiment !== null && (
              <span title="Average sentiment of the review texts, scored by Jev from 0 to 4">
                {sentimentLabel(reviews.data.averageSentiment)} sentiment
              </span>
            )}
            <span className="tabular">{plural(reviews.data.total, 'review')}</span>
          </div>
        )}
      </div>

      {canWrite && <ReviewForm gameId={game.id} />}

      {reviews.isError ? (
        <ErrorState error={reviews.error} retry={() => reviews.refetch()} />
      ) : !reviews.data ? (
        <Skeleton className="h-24" />
      ) : reviews.data.items.length === 0 ? (
        <p className="text-ink-3">No reviews yet. Owners of the game can write the first one.</p>
      ) : (
        <ul className="flex flex-col divide-y divide-line">
          {reviews.data.items.map((r) => (
            <ReviewItem key={r.id} review={r} mine={r.author.id === user?.id} />
          ))}
        </ul>
      )}
      {reviews.data && <Pagination {...reviews.data} onChange={setOffset} />}
    </section>
  )
}

function ReviewItem({ review, mine }: { review: Review; mine: boolean }) {
  const [editing, setEditing] = useState(false)
  const { remove } = useReviewMutations(review.gameId)

  if (editing) return <ReviewForm gameId={review.gameId} review={review} onDone={() => setEditing(false)} />

  return (
    <li className="flex flex-col gap-2 py-5">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <Stars value={review.rating} size="size-3.5" />
        <span className="text-sm font-medium">{review.author.name}</span>
        <span className="text-sm text-ink-3">{date(review.createdAt)}</span>
        {review.status === 'flagged' && (
          <span className="rounded-full border border-warn/40 px-2 py-0.5 text-xs text-warn">Waiting for a moderator</span>
        )}
      </div>
      <p className="max-w-[68ch] whitespace-pre-line text-ink-2">{review.text}</p>
      {mine && (
        <div className="flex gap-3 text-sm">
          <button className="text-ink-2 underline-offset-4 hover:text-ink hover:underline" onClick={() => setEditing(true)}>
            Edit
          </button>
          <button
            className="text-danger underline-offset-4 hover:underline"
            disabled={remove.isPending}
            onClick={() => confirm('Delete your review?') && remove.mutate(review.id)}
          >
            Delete
          </button>
        </div>
      )}
    </li>
  )
}

function ReviewForm({ gameId, review, onDone }: { gameId: number; review?: Review; onDone?: () => void }) {
  const [rating, setRating] = useState(review?.rating ?? 0)
  const [text, setText] = useState(review?.text ?? '')
  const [notice, setNotice] = useState('')
  const { create, update } = useReviewMutations(gameId)
  const mutation = review ? update : create
  const error = mutation.error instanceof ApiError ? mutation.error : null

  return (
    <form
      className="flex flex-col gap-4 rounded-[var(--radius-card)] border border-line p-5"
      onSubmit={(e) => {
        e.preventDefault()
        const body = { rating, text: text.trim() }
        const done = (r: Review) => {
          setNotice(r.status === 'published' ? '' : 'Thanks. A moderator will look at your review before it counts.')
          onDone?.()
        }
        if (review) update.mutate({ id: review.id, ...body }, { onSuccess: done })
        else create.mutate(body, { onSuccess: done })
      }}
    >
      <h3 className="font-sans text-base font-semibold tracking-normal">{review ? 'Edit your review' : 'Write a review'}</h3>
      <StarInput value={rating} onChange={setRating} />
      <label className="flex flex-col gap-1.5">
        <span className="sr-only">Review</span>
        <textarea
          className="field min-h-28 resize-y"
          maxLength={5000}
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="What worked, what did not?"
          aria-invalid={!!error?.fields.text}
          required
        />
        {error?.fields.text && <span className="text-sm text-danger">{error.fields.text}</span>}
      </label>
      {error && !error.fields.text && <p className="text-sm text-danger">{error.message}</p>}
      {notice && <p className="text-sm text-warn">{notice}</p>}
      <div className="flex gap-3">
        <Button type="submit" loading={mutation.isPending} disabled={rating === 0 || !text.trim()}>
          {review ? 'Save review' : 'Post review'}
        </Button>
        {onDone && (
          <Button type="button" variant="ghost" onClick={onDone}>
            Cancel
          </Button>
        )}
      </div>
    </form>
  )
}

function GuidesPreview({ gameId }: { gameId: number }) {
  const guides = useGuides(gameId, { orderBy: 'helpfulness', order: 'desc', limit: 3 })
  if (!guides.data) return null

  return (
    <section aria-labelledby="guides" className="flex flex-col gap-5 border-t border-line pt-8">
      <div className="flex items-end justify-between gap-4">
        <h2 id="guides" className="text-2xl font-semibold">
          Guides
        </h2>
        <Link to={`/games/${gameId}/guides`} className="text-sm text-ink-2 underline-offset-4 hover:text-ink hover:underline">
          All {plural(guides.data.total, 'guide')}
        </Link>
      </div>
      {guides.data.items.length === 0 ? (
        <p className="text-ink-3">No guides yet. Owners can write one from the guides page.</p>
      ) : (
        <ul className="grid gap-3 sm:grid-cols-3">
          {guides.data.items.map((guide) => (
            <li key={guide.id}>
              <Link
                to={`/guides/${guide.id}`}
                className="flex h-full flex-col gap-3 rounded-[var(--radius-card)] border border-line p-4 transition-[border-color,translate] duration-300 ease-[var(--ease-out)] hover:-translate-y-0.5 hover:border-line-strong"
              >
                <span className="flex items-center gap-1.5 text-xs text-ink-3 capitalize">
                  <BookOpen className="size-3.5" /> {guide.category}
                </span>
                <span className="font-medium">{guide.title}</span>
                <span className="mt-auto flex gap-4 text-xs text-ink-3">
                  <span className="tabular flex items-center gap-1">
                    <ThumbsUp className="size-3" /> {guide.helpfulVotes}
                  </span>
                  <span className="tabular flex items-center gap-1">
                    <Eye className="size-3" /> {guide.viewCount}
                  </span>
                  <span className="truncate">{guide.author.name}</span>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function DetailsSkeleton() {
  return (
    <Page>
      <div className="flex flex-col gap-4" aria-hidden>
        <Skeleton className="h-6 w-40" />
        <Skeleton className="h-14 w-2/3" />
        <Skeleton className="h-5 w-1/3" />
        <div className="mt-4 grid gap-8 lg:grid-cols-[minmax(0,1fr)_20rem] lg:gap-10">
          <Skeleton className="aspect-video" />
          <Skeleton className="h-40" />
        </div>
      </div>
    </Page>
  )
}

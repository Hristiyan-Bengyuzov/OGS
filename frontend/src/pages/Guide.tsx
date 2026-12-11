import { ArrowDown, ArrowLeft, ArrowUp, Eye, ImagePlus, Pencil, ThumbsDown, ThumbsUp, Trash2, X } from 'lucide-react'
import { useState, type FormEvent, type ReactNode } from 'react'
import Markdown from 'react-markdown'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { guideCategories, type Guide as GuideData, type GuideCategory, type GuideSection } from '@/api/types'
import { Button } from '@/components/Button'
import { Page } from '@/components/Layout'
import { ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date } from '@/lib/format'
import { useGame } from '@/queries/catalog'
import { useGuide, useGuideEditor, useGuideVote } from '@/queries/guides'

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

  return (
    <Page narrow>
      <GameLink gameId={g.gameId} />
      {editing ? (
        <Editor guide={g} onDone={() => setEditing(false)} />
      ) : (
        <>
          <header className="mb-10 flex flex-col gap-4 border-b border-line pb-8">
            <span className="self-start rounded-full bg-tone-soft px-2.5 py-0.5 text-xs text-tone-ink capitalize">{g.category}</span>
            <h1 className="text-[clamp(2rem,4.5vw,3.25rem)] leading-[1.05] font-bold">{g.title}</h1>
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
              <div className="flex gap-2">
                {isAuthor && (
                  <Button size="sm" variant="secondary" onClick={() => setEditing(true)}>
                    <Pencil className="size-3.5" /> Edit
                  </Button>
                )}
                <DeleteGuide guide={g} />
              </div>
            )}
          </header>

          {g.sections.length === 0 ? (
            <p className="text-ink-3">{isAuthor ? 'This guide has no sections yet. Choose Edit to add the first one.' : 'This guide has no sections yet.'}</p>
          ) : (
            <div className="flex flex-col gap-12">
              {g.sections.map((s) => (
                <section key={s.id} aria-labelledby={`s${s.id}`} className="flex flex-col gap-4">
                  <h2 id={`s${s.id}`} className="text-2xl font-semibold">
                    {s.title}
                  </h2>
                  {s.body && <Prose>{s.body}</Prose>}
                  {s.images.map((img) => (
                    <img
                      key={img.id}
                      src={img.url}
                      alt=""
                      loading="lazy"
                      className="w-full rounded-[var(--radius-card)] ring-1 ring-line"
                    />
                  ))}
                </section>
              ))}
            </div>
          )}

          <Votes guide={g} canVote={!!user && !isAuthor} note={isAuthor ? 'You wrote this guide, so others vote on it.' : 'Log in to vote.'} />
        </>
      )}
    </Page>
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

// Markdown from guide authors; react-markdown renders no raw HTML.
function Prose({ children }: { children: string }) {
  return (
    <div className="flex flex-col gap-4 leading-relaxed text-ink-2 [&_a]:text-ink [&_a]:underline [&_code]:rounded [&_code]:bg-raised-2 [&_code]:px-1 [&_h3]:text-lg [&_h3]:font-semibold [&_h3]:text-ink [&_li]:my-1 [&_ol]:list-decimal [&_ol]:pl-6 [&_strong]:text-ink [&_ul]:list-disc [&_ul]:pl-6 [&_blockquote]:border-l-2 [&_blockquote]:border-tone [&_blockquote]:pl-4">
      <Markdown>{children}</Markdown>
    </div>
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
  const { remove } = useGuideEditor(guide)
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

function Editor({ guide, onDone }: { guide: GuideData; onDone: () => void }) {
  const editor = useGuideEditor(guide)
  const [title, setTitle] = useState(guide.title)
  const [category, setCategory] = useState<GuideCategory>(guide.category)
  const dirty = title !== guide.title || category !== guide.category

  const saveMeta = (e: FormEvent) => {
    e.preventDefault()
    editor.update.mutate({ title: title.trim(), category })
  }

  return (
    <div className="flex flex-col gap-8">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-3xl font-bold">Edit guide</h1>
        <Button variant="secondary" onClick={onDone} disabled={dirty}>
          Done
        </Button>
      </div>

      <form onSubmit={saveMeta} className="grid gap-3 rounded-[var(--radius-card)] border border-line bg-raised p-5 sm:grid-cols-[1fr_12rem_auto]">
        <input className="field" required maxLength={150} aria-label="Guide title" value={title} onChange={(e) => setTitle(e.target.value)} />
        <select className="field capitalize" aria-label="Category" value={category} onChange={(e) => setCategory(e.target.value as GuideCategory)}>
          {guideCategories.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </select>
        <Button type="submit" variant="secondary" disabled={!dirty} loading={editor.update.isPending}>
          Save
        </Button>
        {editor.update.isError && <p className="text-sm text-danger sm:col-span-3">{editor.update.error.message}</p>}
      </form>

      {guide.sections.map((s, i) => (
        <SectionEditor
          key={`${s.id}:${s.updatedAt}`}
          guide={guide}
          section={s}
          up={guide.sections[i - 1]}
          down={guide.sections[i + 1]}
        />
      ))}

      <NewSection guide={guide} />
    </div>
  )
}

function SectionEditor({ guide, section, up, down }: { guide: GuideData; section: GuideSection; up?: GuideSection; down?: GuideSection }) {
  const editor = useGuideEditor(guide)
  const [title, setTitle] = useState(section.title)
  const [body, setBody] = useState(section.body)
  const dirty = title !== section.title || body !== section.body
  const busy = editor.updateSection.isPending || editor.removeSection.isPending || editor.uploadImage.isPending

  const save = (position = section.position) =>
    editor.updateSection.mutateAsync({ sectionId: section.id, title: title.trim(), body, position })

  // Reordering renumbers the sections 0..n in their new order and sends only the ones whose position changed.
  const move = async (dir: -1 | 1) => {
    const order = [...guide.sections]
    const i = order.findIndex((s) => s.id === section.id)
    ;[order[i], order[i + dir]] = [order[i + dir], order[i]]
    for (const [position, s] of order.entries()) {
      if (s.position === position) continue
      if (s.id === section.id) await save(position)
      else await editor.updateSection.mutateAsync({ sectionId: s.id, title: s.title, body: s.body, position })
    }
  }

  const error = editor.updateSection.error ?? editor.removeSection.error ?? editor.uploadImage.error ?? editor.removeImage.error

  return (
    <section className="flex flex-col gap-3 rounded-[var(--radius-card)] border border-line bg-raised p-5">
      <div className="flex gap-2">
        <input className="field font-semibold" required maxLength={150} aria-label="Section title" value={title} onChange={(e) => setTitle(e.target.value)} />
        <IconButton label="Move up" disabled={!up || busy || dirty} onClick={() => move(-1)}>
          <ArrowUp className="size-4" />
        </IconButton>
        <IconButton label="Move down" disabled={!down || busy || dirty} onClick={() => move(1)}>
          <ArrowDown className="size-4" />
        </IconButton>
      </div>
      <textarea
        className="field min-h-40 font-mono text-sm"
        maxLength={50000}
        aria-label="Section text in Markdown"
        placeholder="Markdown: **bold**, lists with -, links with [text](url)"
        value={body}
        onChange={(e) => setBody(e.target.value)}
      />
      {section.images.length > 0 && (
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {section.images.map((img) => (
            <li key={img.id} className="relative">
              <img src={img.url} alt="" className="aspect-video w-full rounded-[var(--radius-control)] object-cover ring-1 ring-line" />
              <button
                onClick={() => editor.removeImage.mutate({ sectionId: section.id, imageId: img.id })}
                className="press absolute top-1.5 right-1.5 flex size-7 items-center justify-center rounded-full bg-ink/80 text-ground hover:bg-ink"
                aria-label="Remove image"
              >
                <X className="size-3.5" />
              </button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <Button size="sm" variant="secondary" disabled={!dirty || !title.trim()} loading={editor.updateSection.isPending} onClick={() => save()}>
          Save section
        </Button>
        <label className="press inline-flex h-8 cursor-pointer items-center gap-2 rounded-[var(--radius-control)] px-3 text-sm text-ink-2 hover:bg-raised-2 hover:text-ink">
          <ImagePlus className="size-3.5" /> {editor.uploadImage.isPending ? 'Uploading…' : 'Add image'}
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp,image/gif"
            className="sr-only"
            onChange={(e) => {
              const file = e.target.files?.[0]
              if (file) editor.uploadImage.mutate({ sectionId: section.id, file })
              e.target.value = ''
            }}
          />
        </label>
        <Button size="sm" variant="ghost" className="ml-auto" loading={editor.removeSection.isPending} onClick={() => editor.removeSection.mutate(section.id)}>
          <Trash2 className="size-3.5" /> Remove section
        </Button>
      </div>
      {error && <p className="text-sm text-danger">{error.message}</p>}
    </section>
  )
}

function NewSection({ guide }: { guide: GuideData }) {
  const { addSection } = useGuideEditor(guide)
  const [title, setTitle] = useState('')
  const submit = (e: FormEvent) => {
    e.preventDefault()
    addSection.mutate({ title: title.trim(), body: '' }, { onSuccess: () => setTitle('') })
  }
  return (
    <form onSubmit={submit} className="flex flex-col gap-2 rounded-[var(--radius-card)] border border-dashed border-line-strong p-5">
      <div className="flex gap-2">
        <input
          className="field"
          required
          maxLength={150}
          placeholder="New section title"
          aria-label="New section title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        <Button type="submit" loading={addSection.isPending}>
          Add section
        </Button>
      </div>
      {addSection.isError && <p className="text-sm text-danger">{addSection.error.message}</p>}
    </form>
  )
}

function IconButton({ label, disabled, onClick, children }: { label: string; disabled?: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      aria-label={label}
      disabled={disabled}
      onClick={onClick}
      className="press flex size-[2.625rem] shrink-0 items-center justify-center rounded-[var(--radius-control)] border border-line text-ink-2 enabled:hover:border-line-strong enabled:hover:text-ink disabled:opacity-40"
    >
      {children}
    </button>
  )
}

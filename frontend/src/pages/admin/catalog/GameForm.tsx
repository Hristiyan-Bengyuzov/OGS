import { Sparkles, Upload } from 'lucide-react'
import { useState, type FormEvent, type ReactNode } from 'react'
import { ApiError } from '@/api/client'
import type { Game, GameRequest, ID } from '@/api/types'
import { Button } from '@/components/Button'
import { Cover } from '@/components/Cover'
import { Field } from '@/components/Field'
import { bytes, percent } from '@/lib/format'
import { useGameMutations, type useSuggestGenres } from '@/queries/admin'
import { useGenres, usePublishers } from '@/queries/catalog'

interface Props {
  game?: Game
  suggest: ReturnType<typeof useSuggestGenres>
  onCancel: () => void
  onCreated?: (game: Game) => void
}

export function GameForm({ game, suggest, onCancel, onCreated }: Props) {
  const genres = useGenres()
  const publishers = usePublishers({ limit: 100, orderBy: 'name', order: 'asc' })
  const { create, update } = useGameMutations()
  const [genreIds, setGenreIds] = useState<ID[]>(game?.genres.map((g) => g.id) ?? [])
  const [saved, setSaved] = useState(false)

  const mutation = game ? update : create
  const error = mutation.error instanceof ApiError ? mutation.error : null
  const f = error?.fields ?? {}
  // The answer of another game must not show up here.
  const suggestions = game && suggest.data?.gameId === game.id ? suggest.data : undefined
  const suggesting = !!game && suggest.isPending && suggest.variables === game.id
  const probability = new Map(suggestions?.suggestions.map((s) => [s.genreId, s]))

  const toggle = (id: ID) => {
    setSaved(false)
    setGenreIds((prev) => (prev.includes(id) ? prev.filter((g) => g !== id) : [...prev, id]))
  }

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    const v = (k: string) => String(form.get(k)).trim()
    const body: GameRequest = {
      title: v('title'),
      description: v('description'),
      // Prices are typed in whole units and sent in cents.
      price: Math.round(Number(v('price')) * 100),
      currency: v('currency').toUpperCase(),
      releaseDate: v('releaseDate'),
      ageRating: v('ageRating'),
      publisherId: Number(v('publisherId')),
      genreIds,
    }
    if (game) update.mutate({ id: game.id, body }, { onSuccess: () => setSaved(true) })
    else create.mutate(body, { onSuccess: onCreated })
  }

  if (publishers.data?.total === 0)
    return <p className="text-ink-2">There are no publishers yet. Add one in the Publishers section first, then come back.</p>

  return (
    <div className="flex flex-col gap-8">
      <form className="flex flex-col gap-5" onSubmit={submit} onChange={() => setSaved(false)}>
        <Field label="Title" name="title" defaultValue={game?.title} required maxLength={200} error={f.title} />
        <label className="flex flex-col gap-1.5">
          <span className="text-sm font-medium text-ink-2">Description</span>
          <textarea className="field min-h-32 resize-y" name="description" defaultValue={game?.description} />
          <span className="text-sm text-ink-3">Jev reads it to suggest genres.</span>
        </label>
        <div className="grid gap-5 sm:grid-cols-2">
          <div className="grid grid-cols-[minmax(0,1fr)_6rem] gap-3">
            <Field
              label="Price"
              name="price"
              type="number"
              min={0}
              step="0.01"
              inputMode="decimal"
              defaultValue={game ? (game.price / 100).toFixed(2) : undefined}
              required
              error={f.price}
              hint="0 is free."
            />
            <Field label="Currency" name="currency" defaultValue={game?.currency ?? 'USD'} required minLength={3} maxLength={3} error={f.currency} />
          </div>
          <Field label="Release date" name="releaseDate" type="date" defaultValue={game?.releaseDate} required error={f.releaseDate} />
          <label className="flex flex-col gap-1.5">
            <span className="text-sm font-medium text-ink-2">Publisher</span>
            {/* Remounted once the list is here, so the default value finds its option. */}
            <select key={publishers.data ? 'ready' : 'loading'} className="field" name="publisherId" defaultValue={game?.publisher.id ?? ''} required>
              <option value="" disabled>
                Choose a publisher
              </option>
              {game && !publishers.data?.items.some((p) => p.id === game.publisher.id) && (
                <option value={game.publisher.id}>{game.publisher.name}</option>
              )}
              {publishers.data?.items.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
            {f.publisherId && <span className="text-sm text-danger">{f.publisherId}</span>}
          </label>
          <Field label="Age rating" name="ageRating" defaultValue={game?.ageRating} maxLength={10} placeholder="PEGI 12" error={f.ageRating} />
        </div>

        <fieldset className="flex flex-col gap-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <legend className="float-left text-sm font-medium text-ink-2">Genres</legend>
            {game && (
              <Button type="button" size="sm" variant="ghost" loading={suggesting} onClick={() => suggest.mutate(game.id)}>
                <Sparkles className="size-3.5" /> Suggest from the description
              </Button>
            )}
          </div>
          <div className="flex flex-wrap gap-2">
            {genres.data?.items.map((g) => {
              const s = probability.get(g.id)
              const checked = genreIds.includes(g.id)
              return (
                <label
                  key={g.id}
                  className={`press cursor-pointer rounded-full border px-3 py-1.5 text-sm has-focus-visible:outline-2 has-focus-visible:outline-ink ${
                    checked ? 'border-tone bg-tone-soft text-tone-ink' : s?.suggested ? 'border-accent text-ink' : 'border-line text-ink-2 hover:border-line-strong'
                  }`}
                >
                  <input type="checkbox" className="sr-only" checked={checked} onChange={() => toggle(g.id)} />
                  {g.name}
                  {s && <span className="tabular ml-1.5 text-ink-3">{percent(s.probability)}</span>}
                </label>
              )
            })}
            {genres.data?.items.length === 0 && <p className="text-sm text-ink-3">No genres yet. Add them in the Genres section.</p>}
          </div>
          {suggestions && (
            <p role="status" className="text-sm text-ink-3">
              {!suggestions.available
                ? 'Jev is not available right now, so choose the genres yourself.'
                : 'Jev suggests the outlined genres. Choose the ones that fit, then save.'}
            </p>
          )}
          {game && suggest.isError && suggest.variables === game.id && (
            <p role="alert" className="text-sm text-danger">
              {suggest.error.message}
            </p>
          )}
          {f.genreIds && <p className="text-sm text-danger">{f.genreIds}</p>}
        </fieldset>

        {error && !Object.keys(f).length && (
          <p role="alert" className="text-sm text-danger">
            {error.message}
          </p>
        )}
        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" loading={mutation.isPending}>
            {game ? 'Save changes' : 'Add game'}
          </Button>
          <Button type="button" variant="ghost" onClick={onCancel}>
            {game ? 'Close' : 'Cancel'}
          </Button>
          {saved && (
            <p role="status" className="animate-enter text-sm text-tone-ink">
              Saved.
            </p>
          )}
          {!game && <p className="text-sm text-ink-3">The cover and the game file come next.</p>}
        </div>
      </form>

      {game && <Files game={game} />}
    </div>
  )
}

// Uploads are saved at once, apart from the form above.
function Files({ game }: { game: Game }) {
  const { uploadCover, uploadFile } = useGameMutations()
  const [progress, setProgress] = useState(0)

  return (
    <section className="grid gap-6 border-t border-line pt-6 sm:grid-cols-2">
      <div className="flex flex-col gap-3">
        <h3 className="font-sans text-sm font-medium tracking-normal text-ink-2">Cover</h3>
        <Cover key={game.coverUrl} src={game.coverUrl} title={game.title} className="rounded-[var(--radius-control)] ring-1 ring-line" />
        <FileButton
          accept="image/jpeg,image/png,image/webp"
          loading={uploadCover.isPending}
          onFile={(file) => uploadCover.mutate({ id: game.id, file })}
        >
          {game.coverUrl ? 'Replace the cover' : 'Upload a cover'}
        </FileButton>
        <UploadNote error={uploadCover.error} field="cover">
          JPEG, PNG or WebP, 5 MB at most. Shown at 16:9.
        </UploadNote>
      </div>
      <div className="flex flex-col gap-3">
        <h3 className="font-sans text-sm font-medium tracking-normal text-ink-2">Game file</h3>
        {game.file ? (
          <div className="rounded-[var(--radius-control)] border border-line p-3 text-sm">
            <p className="font-medium break-all">{game.file.fileName}</p>
            <p className="tabular text-ink-3">{bytes(game.file.size)}</p>
          </div>
        ) : (
          <p className="text-sm text-warn">Customers cannot download this game until it has a file.</p>
        )}
        <FileButton
          loading={uploadFile.isPending}
          onFile={(file) => {
            setProgress(0)
            uploadFile.mutate({ id: game.id, file, onProgress: setProgress })
          }}
        >
          {uploadFile.isPending ? `Uploading ${percent(progress)}` : game.file ? 'Replace the file' : 'Upload the file'}
        </FileButton>
        <UploadNote error={uploadFile.error} field="file">
          Any type, 4 GB at most. Keep this window open while it uploads.
        </UploadNote>
      </div>
    </section>
  )
}

function FileButton({
  accept,
  loading,
  onFile,
  children,
}: {
  accept?: string
  loading: boolean
  onFile: (file: File) => void
  children: ReactNode
}) {
  return (
    <label
      className={`press inline-flex h-8 w-fit items-center gap-2 rounded-[var(--radius-control)] border border-line-strong bg-raised px-3 text-sm font-medium has-focus-visible:outline-2 has-focus-visible:outline-ink ${
        loading ? 'opacity-50' : 'cursor-pointer hover:border-ink-3 hover:bg-raised-2'
      }`}
    >
      <Upload className="size-3.5" />
      <span className="tabular">{children}</span>
      <input
        type="file"
        accept={accept}
        disabled={loading}
        className="sr-only"
        onChange={(e) => {
          const file = e.target.files?.[0]
          // Cleared so that choosing the same file again still counts as a change.
          e.target.value = ''
          if (file) onFile(file)
        }}
      />
    </label>
  )
}

function UploadNote({ error, field, children }: { error: Error | null; field: string; children: ReactNode }) {
  if (!error) return <p className="text-sm text-ink-3">{children}</p>
  return (
    <p role="alert" className="text-sm text-danger">
      {(error instanceof ApiError && error.fields[field]) || error.message}
    </p>
  )
}

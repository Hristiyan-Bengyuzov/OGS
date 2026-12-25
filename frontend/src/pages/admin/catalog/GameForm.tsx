import { Crop as CropIcon, Sparkles, Undo2, Upload } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { ApiError } from '@/api/client'
import type { Game, ID } from '@/api/types'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Cover } from '@/components/Cover'
import { ImageEditor } from '@/components/ImageEditor'
import { Edited, Field } from '@/components/Field'
import type { Crop } from '@/lib/crop'
import { bytes, percent } from '@/lib/format'
import type { GameDraft, GameFields } from '@/lib/gameDrafts'
import type { useSuggestGenres } from '@/queries/admin'
import { useGenres, usePublishers } from '@/queries/catalog'
import { useGameEditor } from '@/queries/gameEditor'

const MAX_FILE_BYTES = 4 * 1024 ** 3

interface Props {
  game?: Game
  suggest: ReturnType<typeof useSuggestGenres>
  onClose: () => void
  onCreated?: (game: Game) => void
}

// Nothing here reaches the store before Save. Closing keeps the changes, so they are still there next time.
export function GameForm({ game, suggest, onClose, onCreated }: Props) {
  const genres = useGenres()
  const publishers = usePublishers({ limit: 100, orderBy: 'name', order: 'asc' })
  const { draft, fields, unsaved, setField, setCover, setFile, discard, save } = useGameEditor(game)
  const [cropping, setCropping] = useState<{ source: File; crop?: Crop }>()
  const [fileProblem, setFileProblem] = useState('')

  // A new game that finishes saving after its editor was closed must not open it again.
  const open = useRef(false)
  useEffect(() => {
    open.current = true
    return () => {
      open.current = false
    }
  }, [])

  const saving = !!draft.saving
  const error = draft.errors.details
  const f = error instanceof ApiError ? error.fields : {}
  // The answer of another game must not show up here.
  const suggestions = game && suggest.data?.gameId === game.id ? suggest.data : undefined
  const suggesting = !!game && suggest.isPending && suggest.variables === game.id
  const probability = new Map(suggestions?.suggestions.map((s) => [s.genreId, s]))

  // In a new game everything is new, so only changes to an existing one are marked.
  const edited = (name: keyof GameFields) => !!game && draft.fields[name] !== undefined
  const text = (name: Exclude<keyof GameFields, 'genreIds'>) => ({
    name,
    value: fields[name],
    onChange: (e: { target: { value: string } }) => setField(name, e.target.value),
  })
  const field = (name: Exclude<keyof GameFields, 'genreIds'>) => ({ ...text(name), edited: edited(name), error: f[name] })
  const marked = (name: Exclude<keyof GameFields, 'genreIds'>) => ({
    ...text(name),
    'data-edited': edited(name) || undefined,
    'aria-invalid': !!f[name] || undefined,
  })
  const toggle = (id: ID) =>
    setField('genreIds', fields.genreIds.includes(id) ? fields.genreIds.filter((g) => g !== id) : [...fields.genreIds, id])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    void save((created) => open.current && onCreated?.(created))
  }

  const chooseFile = (file: File) => {
    setFileProblem(file.size === 0 ? 'This file is empty.' : file.size > MAX_FILE_BYTES ? 'This file is larger than 4 GB.' : '')
    if (file.size > 0 && file.size <= MAX_FILE_BYTES) setFile(file)
  }

  if (publishers.data?.total === 0)
    return <p className="text-ink-2">There are no publishers yet. Add one in the Publishers section first, then come back.</p>

  return (
    <>
      <form onSubmit={submit}>
        <fieldset disabled={saving} className="flex min-w-0 flex-col gap-5">
          <Field label="Title" {...field('title')} required maxLength={200} />
          <label className="flex flex-col gap-1.5">
            <span className="text-sm font-medium text-ink-2">
              Description
              {edited('description') && <Edited />}
            </span>
            <textarea className="field min-h-32 resize-y" {...marked('description')} />
          </label>
          <div className="grid gap-5 sm:grid-cols-2">
            <div className="grid grid-cols-[minmax(0,1fr)_8rem] gap-3">
              <Field label="Price" {...field('price')} type="number" min={0} step="0.01" inputMode="decimal" required />
              <Field label="Currency" {...field('currency')} required minLength={3} maxLength={3} />
            </div>
            <Field label="Release date" {...field('releaseDate')} type="date" required />
            <label className="flex flex-col gap-1.5">
              <span className="text-sm font-medium text-ink-2">
                Publisher
                {edited('publisherId') && <Edited />}
              </span>
              <select className="field" {...marked('publisherId')} required>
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
            <Field label="Age rating" {...field('ageRating')} maxLength={10} placeholder="PEGI 12" />
          </div>

          <fieldset className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <legend className="float-left text-sm font-medium text-ink-2">
                Genres
                {edited('genreIds') && <Edited />}
              </legend>
              {game && (
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  loading={suggesting}
                  // Jev reads the saved description.
                  disabled={edited('description')}
                  title={edited('description') ? 'Save the new description first' : undefined}
                  onClick={() => suggest.mutate(game.id)}
                >
                  <Sparkles className="size-3.5" /> Suggest from the description
                </Button>
              )}
            </div>
            <div className="flex flex-wrap gap-2">
              {genres.data?.items.map((g) => {
                const s = probability.get(g.id)
                const checked = fields.genreIds.includes(g.id)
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

          <section className="grid gap-6 border-t border-line pt-6 sm:grid-cols-2">
            <div className="flex min-w-0 flex-col gap-3">
              <PartTitle edited={!!game && !!draft.cover}>Cover</PartTitle>
              <Cover
                key={draft.cover?.url ?? game?.coverUrl}
                src={draft.cover?.url ?? game?.coverUrl}
                title={fields.title || 'New game'}
                className={`rounded-[var(--radius-control)] ring-1 ${game && draft.cover ? 'ring-warn' : 'ring-line'}`}
              />
              <div className="flex flex-wrap gap-2">
                <FileButton accept="image/jpeg,image/png,image/webp" disabled={saving} onFile={(source) => setCropping({ source })}>
                  {draft.cover || game?.coverUrl ? 'Choose another' : 'Choose a cover'}
                </FileButton>
                {draft.cover && (
                  <>
                    <Button type="button" size="sm" variant="secondary" onClick={() => setCropping(draft.cover)}>
                      <CropIcon className="size-3.5" /> Adjust
                    </Button>
                    <Button type="button" size="sm" variant="ghost" onClick={() => setCover(undefined)}>
                      <Undo2 className="size-3.5" /> Undo
                    </Button>
                  </>
                )}
              </div>
              <UploadError error={draft.errors.cover} field="cover" />
            </div>
            <div className="flex min-w-0 flex-col gap-3">
              <PartTitle edited={!!game && !!draft.file}>Game file</PartTitle>
              {draft.file || game?.file ? (
                <div className={`rounded-[var(--radius-control)] border p-3 text-sm ${game && draft.file ? 'border-warn' : 'border-line'}`}>
                  <p className="font-medium break-all">{draft.file?.name ?? game?.file?.fileName}</p>
                  <p className="tabular text-ink-3">{bytes(draft.file?.size ?? game?.file?.size ?? 0)}</p>
                </div>
              ) : (
                <p className="text-sm text-warn">Customers cannot download this game until it has a file.</p>
              )}
              <div className="flex flex-wrap gap-2">
                <FileButton disabled={saving} onFile={chooseFile}>
                  {draft.file || game?.file ? 'Choose another' : 'Choose the file'}
                </FileButton>
                {draft.file && (
                  <Button type="button" size="sm" variant="ghost" onClick={() => setFile(undefined)}>
                    <Undo2 className="size-3.5" /> Undo
                  </Button>
                )}
              </div>
              <UploadError error={fileProblem ? new Error(fileProblem) : draft.errors.file} field="file" />
            </div>
          </section>
        </fieldset>

        {/* Always in sight, below everything it saves. */}
        <footer className="sticky -bottom-px -mx-5 mt-6 -mb-6 flex flex-wrap items-center gap-3 border-t border-line bg-ground px-5 py-4 sm:-mx-6 sm:px-6">
          <Button type="submit" loading={saving} disabled={!!game && !unsaved}>
            {game ? 'Save changes' : 'Add game'}
          </Button>
          <Button type="button" variant="ghost" onClick={onClose}>
            Close
          </Button>
          <SaveStatus draft={draft} unsaved={unsaved} />
          {unsaved && !saving && (
            <span className="ml-auto">
              <ConfirmButton label="Discard changes" confirm="Discard them" variant="ghost" onConfirm={discard} />
            </span>
          )}
          {error && (
            <p role="alert" className="basis-full text-sm text-danger">
              {Object.keys(f).length ? 'Not saved. Check the marked fields above.' : error.message}
            </p>
          )}
        </footer>
      </form>

      {/* Outside the form, so nothing in it can submit the game. */}
      {cropping && (
        <ImageEditor
          kind="cover"
          source={cropping.source}
          crop={cropping.crop}
          onCancel={() => setCropping(undefined)}
          onDone={(crop, file) => {
            setCover({ source: cropping.source, crop, file, url: URL.createObjectURL(file) })
            setCropping(undefined)
          }}
        />
      )}
    </>
  )
}

function SaveStatus({ draft, unsaved }: { draft: GameDraft; unsaved: boolean }) {
  const { saving, saved, errors } = draft
  if (saving)
    return (
      <p role="status" className="tabular text-sm text-ink-2">
        {saving.part === 'file'
          ? `Uploading the game file, ${percent(saving.progress ?? 0)}. Keep this page open.`
          : saving.part === 'cover'
            ? 'Uploading the cover'
            : 'Saving'}
      </p>
    )
  if (errors.cover || errors.file)
    return (
      <p role="alert" className="text-sm text-danger">
        The {[errors.cover && 'cover', errors.file && 'game file'].filter(Boolean).join(' and the ')} could not be uploaded. Save to try again.
      </p>
    )
  if (unsaved)
    return (
      <p role="status" className="text-sm text-warn">
        Not saved yet
      </p>
    )
  if (!saved) return null
  return (
    <p role="status" className="animate-enter text-sm text-tone-ink">
      Saved.
    </p>
  )
}

function PartTitle({ edited, children }: { edited: boolean; children: ReactNode }) {
  return (
    <h3 className="font-sans text-sm font-medium tracking-normal text-ink-2">
      {children}
      {edited && <Edited />}
    </h3>
  )
}

function FileButton({
  accept,
  disabled,
  onFile,
  children,
}: {
  accept?: string
  disabled: boolean
  onFile: (file: File) => void
  children: ReactNode
}) {
  return (
    <label
      className={`press inline-flex h-8 w-fit items-center gap-2 rounded-[var(--radius-control)] border border-line-strong bg-raised px-3 text-sm font-medium has-focus-visible:outline-2 has-focus-visible:outline-ink ${
        disabled ? 'opacity-50' : 'cursor-pointer hover:border-ink-3 hover:bg-raised-2'
      }`}
    >
      <Upload className="size-3.5" />
      <span>{children}</span>
      <input
        type="file"
        accept={accept}
        disabled={disabled}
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

function UploadError({ error, field }: { error?: Error; field: string }) {
  if (!error) return null
  return (
    <p role="alert" className="text-sm text-danger">
      {(error instanceof ApiError && error.fields[field]) || error.message}
    </p>
  )
}

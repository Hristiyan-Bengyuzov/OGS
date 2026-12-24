import { useState, type FormEvent } from 'react'
import { ApiError } from '@/api/client'
import type { Genre } from '@/api/types'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useGenreMutations } from '@/queries/admin'
import { useGenres } from '@/queries/catalog'

const message = (error: Error | null) => (error instanceof ApiError && error.fields.name) || error?.message

export function GenresTab() {
  const genres = useGenres()
  const { create } = useGenreMutations()

  const add = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const form = e.currentTarget
    create.mutate(String(new FormData(form).get('name')).trim(), { onSuccess: () => form.reset() })
  }

  return (
    <div className="max-w-2xl">
      <form onSubmit={add} className="mb-6 flex flex-col gap-2">
        <div className="flex gap-3">
          <label className="flex-1">
            <span className="sr-only">New genre</span>
            <input className="field" name="name" placeholder="New genre, for example Puzzle" required maxLength={100} />
          </label>
          <Button type="submit" loading={create.isPending}>
            Add genre
          </Button>
        </div>
        {create.isError && (
          <p role="alert" className="text-sm text-danger">
            {message(create.error)}
          </p>
        )}
      </form>

      {genres.isError ? (
        <ErrorState error={genres.error} retry={() => genres.refetch()} />
      ) : !genres.data ? (
        <Skeleton className="h-64" />
      ) : genres.data.items.length === 0 ? (
        <EmptyState title="No genres yet.">Add the first one above. Games can have several.</EmptyState>
      ) : (
        <ul className="divide-y divide-line border-y border-line">
          {genres.data.items.map((g) => (
            <GenreRow key={g.id} genre={g} />
          ))}
        </ul>
      )}
    </div>
  )
}

function GenreRow({ genre }: { genre: Genre }) {
  const [editing, setEditing] = useState(false)
  const { update, remove } = useGenreMutations()
  const error = editing ? update.error : remove.error

  return (
    <li className="flex flex-col gap-2 py-3 sm:px-3">
      {editing ? (
        <form
          className="flex flex-wrap items-center gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            const name = String(new FormData(e.currentTarget).get('name')).trim()
            update.mutate({ id: genre.id, name }, { onSuccess: () => setEditing(false) })
          }}
        >
          <label className="min-w-40 flex-1">
            <span className="sr-only">Genre name</span>
            <input className="field" name="name" defaultValue={genre.name} required maxLength={100} autoFocus />
          </label>
          <Button size="sm" type="submit" loading={update.isPending}>
            Save
          </Button>
          <Button size="sm" type="button" variant="ghost" onClick={() => setEditing(false)}>
            Cancel
          </Button>
        </form>
      ) : (
        <div className="flex flex-wrap items-center gap-2">
          <span className="flex-1 font-medium">{genre.name}</span>
          <Button size="sm" variant="secondary" onClick={() => setEditing(true)}>
            Rename
          </Button>
          <ConfirmButton label="Delete" confirm={`Delete ${genre.name}`} loading={remove.isPending} onConfirm={() => remove.mutate(genre.id)} />
        </div>
      )}
      {error && (
        <p role="alert" className="text-sm text-danger">
          {message(error)}
        </p>
      )}
    </li>
  )
}

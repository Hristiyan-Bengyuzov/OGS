import { Plus } from 'lucide-react'
import { useState } from 'react'
import { ApiError } from '@/api/client'
import type { Publisher } from '@/api/types'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Dialog } from '@/components/Dialog'
import { Field } from '@/components/Field'
import { Pagination } from '@/components/Pagination'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useUrlState } from '@/lib/useUrlState'
import { PublisherLogo } from '@/pages/Publishers'
import { usePublisherMutations } from '@/queries/admin'
import { usePublishers } from '@/queries/catalog'

const LIMIT = 20

export function PublishersTab() {
  const url = useUrlState<'offset'>()
  const [editing, setEditing] = useState<Publisher | 'new'>()
  const publishers = usePublishers({ limit: LIMIT, offset: url.num('offset') ?? 0, orderBy: 'name', order: 'asc' })

  return (
    <>
      <div className="mb-6">
        <Button onClick={() => setEditing('new')}>
          <Plus className="size-4" /> Add publisher
        </Button>
      </div>

      {publishers.isError ? (
        <ErrorState error={publishers.error} retry={() => publishers.refetch()} />
      ) : !publishers.data ? (
        <Skeleton className="h-64" />
      ) : publishers.data.items.length === 0 ? (
        <EmptyState title="No publishers yet.">Every game needs one, so add a publisher before the first game.</EmptyState>
      ) : (
        <>
          <ul className="divide-y divide-line border-y border-line">
            {publishers.data.items.map((p) => (
              <PublisherRow key={p.id} publisher={p} onEdit={() => setEditing(p)} />
            ))}
          </ul>
          <div className="mt-10 flex justify-center">
            <Pagination {...publishers.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}

      {editing && <PublisherDialog publisher={editing === 'new' ? undefined : editing} onClose={() => setEditing(undefined)} />}
    </>
  )
}

function PublisherRow({ publisher, onEdit }: { publisher: Publisher; onEdit: () => void }) {
  const { remove } = usePublisherMutations()
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3 sm:px-3">
      <PublisherLogo publisher={publisher} size="size-10" />
      <div className="min-w-0 flex-1 basis-56">
        <p className="truncate font-medium">{publisher.name}</p>
        <p className="truncate text-sm text-ink-3">{publisher.description || 'No description'}</p>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <Button size="sm" variant="secondary" onClick={onEdit}>
          Edit
        </Button>
        <ConfirmButton
          label="Delete"
          confirm={`Delete ${publisher.name}`}
          loading={remove.isPending}
          onConfirm={() => remove.mutate(publisher.id)}
        />
      </div>
      {remove.isError && (
        <p role="alert" className="basis-full text-sm text-danger">
          {remove.error.message}
        </p>
      )}
    </li>
  )
}

function PublisherDialog({ publisher, onClose }: { publisher?: Publisher; onClose: () => void }) {
  const { create, update } = usePublisherMutations()
  const mutation = publisher ? update : create
  const error = mutation.error instanceof ApiError ? mutation.error : null
  const f = error?.fields ?? {}

  return (
    <Dialog title={publisher ? publisher.name : 'Add publisher'} onClose={onClose}>
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          const form = new FormData(e.currentTarget)
          const v = (k: string) => String(form.get(k)).trim()
          const body = { name: v('name'), description: v('description'), website: v('website'), logoUrl: v('logoUrl') }
          if (publisher) update.mutate({ id: publisher.id, body }, { onSuccess: onClose })
          else create.mutate(body, { onSuccess: onClose })
        }}
      >
        <Field label="Name" name="name" defaultValue={publisher?.name} required maxLength={150} error={f.name} />
        <label className="flex flex-col gap-1.5">
          <span className="text-sm font-medium text-ink-2">Description</span>
          <textarea className="field min-h-24 resize-y" name="description" defaultValue={publisher?.description} />
        </label>
        <Field label="Website" name="website" type="url" defaultValue={publisher?.website} maxLength={255} placeholder="https://" error={f.website} />
        <Field
          label="Logo address"
          name="logoUrl"
          type="url"
          defaultValue={publisher?.logoUrl}
          maxLength={255}
          placeholder="https://"
          hint="A link to an image. Without one, the initials are shown."
          error={f.logoUrl}
        />
        {error && !Object.keys(f).length && (
          <p role="alert" className="text-sm text-danger">
            {error.message}
          </p>
        )}
        <div className="flex gap-3">
          <Button type="submit" loading={mutation.isPending}>
            {publisher ? 'Save changes' : 'Add publisher'}
          </Button>
          <Button type="button" variant="ghost" onClick={onClose}>
            Cancel
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

import { Plus } from 'lucide-react'
import { useState } from 'react'
import { ApiError } from '@/api/client'
import type { Role, User } from '@/api/types'
import { Badge } from '@/components/Badge'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Dialog } from '@/components/Dialog'
import { Field } from '@/components/Field'
import { Pagination } from '@/components/Pagination'
import { SearchInput } from '@/components/SearchInput'
import { EmptyState, ErrorState, Skeleton } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { date } from '@/lib/format'
import { useUrlState } from '@/lib/useUrlState'
import { useUserMutations, useUsers } from '@/queries/admin'

const LIMIT = 20

export default function Users() {
  const url = useUrlState<'email' | 'firstName' | 'lastName' | 'role' | 'offset'>()
  const [editing, setEditing] = useState<User | 'new'>()
  const users = useUsers({
    email: url.get('email') || undefined,
    firstName: url.get('firstName') || undefined,
    lastName: url.get('lastName') || undefined,
    role: (url.get('role') || undefined) as Role | undefined,
    limit: LIMIT,
    offset: url.num('offset') ?? 0,
  })

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Users</h1>
        <Button onClick={() => setEditing('new')}>
          <Plus className="size-4" /> Add user
        </Button>
      </div>

      <div className="mb-6 flex flex-wrap gap-3">
        <SearchInput label="E-mail" value={url.get('email')} onSearch={(email) => url.set({ email })} />
        <SearchInput label="First name" value={url.get('firstName')} onSearch={(firstName) => url.set({ firstName })} />
        <SearchInput label="Last name" value={url.get('lastName')} onSearch={(lastName) => url.set({ lastName })} />
        <label>
          <span className="sr-only">Role</span>
          <select className="field" value={url.get('role')} onChange={(e) => url.set({ role: e.target.value })}>
            <option value="">Every role</option>
            <option value="customer">Customers</option>
            <option value="administrator">Administrators</option>
          </select>
        </label>
      </div>

      {users.isError ? (
        <ErrorState error={users.error} retry={() => users.refetch()} />
      ) : !users.data ? (
        <Skeleton className="h-80" />
      ) : users.data.items.length === 0 ? (
        <EmptyState title="No users match these filters." />
      ) : (
        <>
          <ul className={`divide-y divide-line border-y border-line transition-opacity ${users.isPlaceholderData ? 'opacity-60' : ''}`}>
            {users.data.items.map((u) => (
              <UserRow key={u.id} user={u} onEdit={() => setEditing(u)} />
            ))}
          </ul>
          <div className="mt-10 flex justify-center">
            <Pagination {...users.data} onChange={(offset) => url.set({ offset })} />
          </div>
        </>
      )}

      {editing && <UserDialog user={editing === 'new' ? undefined : editing} onClose={() => setEditing(undefined)} />}
    </>
  )
}

function UserRow({ user, onEdit }: { user: User; onEdit: () => void }) {
  const { user: me } = useAuth()
  const { remove } = useUserMutations()
  const self = user.id === me?.id

  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3.5 sm:px-3">
      <div className="min-w-0 flex-1 basis-56">
        <p className="truncate font-medium">
          {user.firstName} {user.lastName}
          {self && <span className="font-normal text-ink-3"> (you)</span>}
        </p>
        <p className="truncate text-sm text-ink-3">{user.email}</p>
      </div>
      <span className="w-28">{user.role === 'administrator' ? <Badge tone="tone">Administrator</Badge> : <Badge>Customer</Badge>}</span>
      <span className="w-28 text-sm text-ink-3">{date(user.createdAt)}</span>
      <div className="flex flex-wrap items-center gap-2 sm:min-w-38">
        <Button size="sm" variant="secondary" onClick={onEdit}>
          Edit
        </Button>
        {/* Your own account is deleted from the Account page, so it cannot happen by a slip here. */}
        {!self && (
          <ConfirmButton label="Delete" confirm={`Delete ${user.firstName}`} loading={remove.isPending} onConfirm={() => remove.mutate(user.id)} />
        )}
      </div>
      {remove.isError && (
        <p role="alert" className="basis-full text-sm text-danger">
          {remove.error.message}
        </p>
      )}
    </li>
  )
}

function UserDialog({ user, onClose }: { user?: User; onClose: () => void }) {
  const { create, update } = useUserMutations()
  const mutation = user ? update : create
  const error = mutation.error instanceof ApiError ? mutation.error : null
  const f = error?.fields ?? {}

  return (
    <Dialog title={user ? `${user.firstName} ${user.lastName}` : 'Add user'} onClose={onClose}>
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          const form = new FormData(e.currentTarget)
          const v = (k: string) => String(form.get(k)).trim()
          const password = String(form.get('password'))
          const body = { firstName: v('firstName'), lastName: v('lastName'), email: v('email'), role: v('role') as Role }
          if (user) update.mutate({ id: user.id, body: { ...body, ...(password ? { password } : {}) } }, { onSuccess: onClose })
          else create.mutate({ ...body, password }, { onSuccess: onClose })
        }}
      >
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="First name" name="firstName" defaultValue={user?.firstName} required maxLength={100} error={f.firstName} />
          <Field label="Last name" name="lastName" defaultValue={user?.lastName} required maxLength={100} error={f.lastName} />
        </div>
        <Field label="E-mail" name="email" type="email" defaultValue={user?.email} required maxLength={255} autoComplete="off" error={f.email} />
        <Field
          label={user ? 'New password' : 'Password'}
          name="password"
          type="password"
          autoComplete="new-password"
          required={!user}
          minLength={8}
          maxLength={72}
          hint={user ? 'Leave empty to keep the current password.' : 'At least 8 characters.'}
          error={f.password}
        />
        <label className="flex flex-col gap-1.5">
          <span className="text-sm font-medium text-ink-2">Role</span>
          <select className="field" name="role" defaultValue={user?.role ?? 'customer'}>
            <option value="customer">Customer</option>
            <option value="administrator">Administrator</option>
          </select>
        </label>
        {error && !Object.keys(f).length && (
          <p role="alert" className="text-sm text-danger">
            {error.message}
          </p>
        )}
        <div className="flex gap-3">
          <Button type="submit" loading={mutation.isPending}>
            {user ? 'Save changes' : 'Add user'}
          </Button>
          <Button type="button" variant="ghost" onClick={onClose}>
            Cancel
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

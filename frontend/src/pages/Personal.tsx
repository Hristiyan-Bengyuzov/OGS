import { useState } from 'react'
import { useNavigate } from 'react-router'
import { ApiError } from '@/api/client'
import type { User } from '@/api/types'
import { Button } from '@/components/Button'
import { Field } from '@/components/Field'
import { Page } from '@/components/Layout'
import { ErrorState, Skeleton } from '@/components/States'
import { date } from '@/lib/format'
import { useDeleteMe, useMe, useUpdateMe } from '@/queries/account'

export default function Personal() {
  const me = useMe()
  return (
    <Page narrow>
      <h1 className="mb-2 text-4xl font-bold sm:text-5xl">Your account</h1>
      {me.data && (
        <p className="mb-10 text-ink-3">
          {me.data.role === 'administrator' ? 'Administrator' : 'Customer'} since {date(me.data.createdAt)}
        </p>
      )}
      {me.isError ? (
        <ErrorState error={me.error} retry={() => me.refetch()} />
      ) : !me.data ? (
        <Skeleton className="h-80" />
      ) : (
        <>
          <DetailsForm user={me.data} />
          <DeleteAccount user={me.data} />
        </>
      )}
    </Page>
  )
}

function DetailsForm({ user }: { user: User }) {
  const update = useUpdateMe()
  const [saved, setSaved] = useState(false)
  const error = update.error instanceof ApiError ? update.error : null
  const f = error?.fields ?? {}

  return (
    <form
      className="flex flex-col gap-5 border-t border-line pt-8"
      onChange={() => setSaved(false)}
      onSubmit={(e) => {
        e.preventDefault()
        const form = new FormData(e.currentTarget)
        const v = (k: string) => String(form.get(k)).trim()
        const password = String(form.get('password'))
        update.mutate(
          { firstName: v('firstName'), lastName: v('lastName'), email: v('email'), ...(password ? { password } : {}) },
          {
            onSuccess: () => {
              setSaved(true)
              ;(e.target as HTMLFormElement).querySelector<HTMLInputElement>('[name=password]')!.value = ''
            },
          },
        )
      }}
    >
      <h2 className="text-xl font-semibold">Personal details</h2>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="First name" name="firstName" defaultValue={user.firstName} autoComplete="given-name" required error={f.firstName} />
        <Field label="Last name" name="lastName" defaultValue={user.lastName} autoComplete="family-name" required error={f.lastName} />
      </div>
      <Field label="E-mail" name="email" type="email" defaultValue={user.email} autoComplete="email" required error={f.email} />
      <Field
        label="New password"
        name="password"
        type="password"
        autoComplete="new-password"
        minLength={8}
        hint="Leave empty to keep your current password."
        error={f.password}
      />
      {error && !Object.keys(f).length && (
        <p role="alert" className="text-sm text-danger">
          {error.status === 409 ? 'Another account already uses this e-mail.' : error.message}
        </p>
      )}
      <div className="flex items-center gap-4">
        <Button type="submit" loading={update.isPending}>
          Save changes
        </Button>
        {saved && (
          <p role="status" className="animate-enter text-sm text-tone-ink">
            Saved.
          </p>
        )}
      </div>
    </form>
  )
}

function DeleteAccount({ user }: { user: User }) {
  const remove = useDeleteMe()
  const navigate = useNavigate()
  const [confirming, setConfirming] = useState(false)

  return (
    <section className="mt-14 flex flex-col items-start gap-4 border-t border-line pt-8">
      <h2 className="text-xl font-semibold">Delete account</h2>
      <p className="max-w-[60ch] text-ink-2">
        You lose access to your library and downloads. Receipts already issued stay on record unchanged.
      </p>
      {!confirming ? (
        <Button variant="danger" onClick={() => setConfirming(true)}>
          Delete my account
        </Button>
      ) : (
        <div className="flex flex-wrap items-center gap-3 rounded-[var(--radius-card)] border border-danger/40 p-4">
          <p className="text-sm">
            Delete <span className="font-medium">{user.email}</span>? This cannot be undone.
          </p>
          <Button variant="danger" size="sm" loading={remove.isPending} onClick={() => remove.mutate(undefined, { onSuccess: () => navigate('/') })}>
            Yes, delete it
          </Button>
          <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>
            Keep my account
          </Button>
        </div>
      )}
      {remove.error && <p className="text-sm text-danger">{remove.error.message}</p>}
    </section>
  )
}

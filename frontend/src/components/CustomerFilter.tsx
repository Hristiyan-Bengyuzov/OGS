import { X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import type { ID, User } from '@/api/types'
import { SearchInput } from '@/components/SearchInput'
import { useUser, useUsers } from '@/queries/admin'

const LIMIT = 6

// Finds a customer by e-mail and reports the id. Only for administrators: the API refuses user searches by others.
export function CustomerFilter({ userId, onChange }: { userId?: ID; onChange: (userId?: ID) => void }) {
  const [email, setEmail] = useState('')
  const [open, setOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)
  const refocus = useRef(false)

  const change = (id?: ID) => {
    refocus.current = true
    setEmail('')
    onChange(id)
  }

  // Picking and clearing replace the focused element, so the keyboard would lose its place.
  useEffect(() => {
    if (!refocus.current) return
    refocus.current = false
    box.current?.querySelector<HTMLElement>('input, button')?.focus()
  }, [userId])

  return (
    <div
      ref={box}
      role="group"
      aria-label="Customer"
      className="relative flex min-w-64 flex-1"
      onFocus={() => setOpen(true)}
      onBlur={(e) => !e.currentTarget.contains(e.relatedTarget) && setOpen(false)}
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return
        box.current?.querySelector('input')?.focus()
        setOpen(false)
      }}
    >
      {userId ? (
        <Picked userId={userId} onClear={() => change()} />
      ) : (
        <>
          <SearchInput
            label="Customer e-mail"
            value=""
            onSearch={(value) => {
              setEmail(value)
              setOpen(true)
            }}
          />
          {open && email && <Matches email={email} onPick={(user) => change(user.id)} />}
        </>
      )}
    </div>
  )
}

function Picked({ userId, onClear }: { userId: ID; onClear: () => void }) {
  const user = useUser(userId)
  const name = user.data ? `${user.data.firstName} ${user.data.lastName} (${user.data.email})` : `Customer ${userId}`
  return (
    <div className="field flex items-center gap-2">
      <span className="min-w-0 flex-1 truncate" title={name}>
        {name}
      </span>
      <button type="button" className="press shrink-0 text-ink-3 hover:text-ink" aria-label="Clear customer" onClick={onClear}>
        <X className="size-4" />
      </button>
    </div>
  )
}

function Matches({ email, onPick }: { email: string; onPick: (user: User) => void }) {
  const users = useUsers({ email, orderBy: 'email', limit: LIMIT })
  const found = users.data?.items ?? []
  const more = (users.data?.total ?? 0) - found.length

  return (
    // Keeps the focus in the field on a click, so the list does not close before the click counts.
    <div
      onMouseDown={(e) => e.preventDefault()}
      className="absolute inset-x-0 top-[calc(100%+8px)] z-30 rounded-[var(--radius-card)] border border-line bg-raised p-1.5 shadow-[0_12px_32px_-8px_rgb(0_0_0/0.55)]"
    >
      <ul>
        {found.map((u) => (
          <li key={u.id}>
            <button
              type="button"
              className="block w-full rounded-md px-2.5 py-1.5 text-left hover:bg-raised-2 focus-visible:bg-raised-2"
              onClick={() => onPick(u)}
            >
              <span className="block truncate text-sm font-medium">{u.email}</span>
              <span className="block truncate text-xs text-ink-3">
                {u.firstName} {u.lastName}
              </span>
            </button>
          </li>
        ))}
      </ul>
      <p role="status" className={found.length > 0 && more <= 0 ? 'sr-only' : 'px-2.5 py-1.5 text-sm text-ink-3'}>
        {users.isError
          ? users.error.message
          : !users.data
            ? 'Searching...'
            : found.length === 0
              ? 'No customer has this e-mail.'
              : more > 0
                ? `${more} more. Type more of the e-mail to find them.`
                : `${found.length} found`}
      </p>
    </div>
  )
}

import { useState } from 'react'
import { Button } from './Button'

interface Props {
  label: string
  // What the second click does, in full: "Delete Portal 2".
  confirm: string
  onConfirm: () => void
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
  loading?: boolean
}

// Asks once more in place before an action that cannot be undone.
export function ConfirmButton({ label, confirm, onConfirm, variant = 'danger', loading }: Props) {
  const [asking, setAsking] = useState(false)

  if (!asking && !loading)
    return (
      <Button type="button" size="sm" variant={variant} onClick={() => setAsking(true)}>
        {label}
      </Button>
    )

  return (
    <span className="inline-flex flex-wrap items-center gap-2">
      <Button
        type="button"
        size="sm"
        variant={variant}
        loading={loading}
        autoFocus
        onClick={() => {
          setAsking(false)
          onConfirm()
        }}
      >
        {confirm}
      </Button>
      {!loading && (
        <Button type="button" size="sm" variant="ghost" onClick={() => setAsking(false)}>
          Cancel
        </Button>
      )}
    </span>
  )
}

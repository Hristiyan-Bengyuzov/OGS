import type { InputHTMLAttributes } from 'react'

interface Props extends InputHTMLAttributes<HTMLInputElement> {
  label: string
  error?: string
  hint?: string
  // Changed, but not saved yet.
  edited?: boolean
}

export function Edited() {
  return (
    <span className="ml-2 font-normal text-warn">
      <span aria-hidden className="mr-1.5 inline-block size-1.5 rounded-full bg-current align-middle" />
      Edited
    </span>
  )
}

export function Field({ label, error, hint, edited, id, name, ...rest }: Props) {
  const fieldId = id ?? name
  return (
    <label htmlFor={fieldId} className="flex flex-col gap-1.5">
      <span className="text-sm font-medium text-ink-2">
        {label}
        {edited && <Edited />}
      </span>
      <input
        id={fieldId}
        name={name}
        className="field"
        aria-invalid={!!error || undefined}
        data-edited={edited || undefined}
        aria-describedby={error || hint ? `${fieldId}-note` : undefined}
        {...rest}
      />
      {(error || hint) && (
        <span id={`${fieldId}-note`} className={`text-sm ${error ? 'text-danger' : 'text-ink-3'}`}>
          {error ?? hint}
        </span>
      )}
    </label>
  )
}

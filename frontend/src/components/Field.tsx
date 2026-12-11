import type { InputHTMLAttributes } from 'react'

interface Props extends InputHTMLAttributes<HTMLInputElement> {
  label: string
  error?: string
  hint?: string
}

export function Field({ label, error, hint, id, name, ...rest }: Props) {
  const fieldId = id ?? name
  return (
    <label htmlFor={fieldId} className="flex flex-col gap-1.5">
      <span className="text-sm font-medium text-ink-2">{label}</span>
      <input
        id={fieldId}
        name={name}
        className="field"
        aria-invalid={!!error || undefined}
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

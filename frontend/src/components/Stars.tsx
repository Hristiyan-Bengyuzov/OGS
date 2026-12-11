import { Star } from 'lucide-react'

export function Stars({ value, size = 'size-4' }: { value: number; size?: string }) {
  return (
    <span className="inline-flex gap-0.5" role="img" aria-label={`${value.toFixed(1)} out of 5`}>
      {[1, 2, 3, 4, 5].map((n) => (
        <Star
          key={n}
          className={`${size} ${value >= n - 0.25 ? 'fill-accent text-accent' : value >= n - 0.75 ? 'fill-accent/40 text-accent' : 'text-line-strong'}`}
          aria-hidden
        />
      ))}
    </span>
  )
}

export function StarInput({ value, onChange }: { value: number; onChange: (v: number) => void }) {
  return (
    <div className="flex gap-1" role="radiogroup" aria-label="Rating">
      {[1, 2, 3, 4, 5].map((n) => (
        <button
          key={n}
          type="button"
          role="radio"
          aria-checked={value === n}
          aria-label={`${n} ${n === 1 ? 'star' : 'stars'}`}
          onClick={() => onChange(n)}
          className="press rounded p-0.5"
        >
          <Star className={`size-6 ${value >= n ? 'fill-accent text-accent' : 'text-line-strong hover:text-ink-3'}`} />
        </button>
      ))}
    </div>
  )
}

import { ChevronLeft, ChevronRight } from 'lucide-react'

interface Props {
  total: number
  limit: number
  offset: number
  onChange: (offset: number) => void
}

export function Pagination({ total, limit, offset, onChange }: Props) {
  if (total <= limit) return null
  const page = Math.floor(offset / limit) + 1
  const pages = Math.ceil(total / limit)
  return (
    <nav aria-label="Pages" className="flex items-center gap-3 text-sm">
      <button
        className="press inline-flex size-9 items-center justify-center rounded-[var(--radius-control)] border border-line hover:border-line-strong disabled:opacity-40"
        disabled={page === 1}
        onClick={() => onChange(offset - limit)}
        aria-label="Previous page"
      >
        <ChevronLeft className="size-4" />
      </button>
      <span className="tabular text-ink-2">
        Page {page} of {pages}
      </span>
      <button
        className="press inline-flex size-9 items-center justify-center rounded-[var(--radius-control)] border border-line hover:border-line-strong disabled:opacity-40"
        disabled={page === pages}
        onClick={() => onChange(offset + limit)}
        aria-label="Next page"
      >
        <ChevronRight className="size-4" />
      </button>
    </nav>
  )
}

import { AlertTriangle, SearchX } from 'lucide-react'
import type { ReactNode } from 'react'
import { ApiError } from '@/api/client'

export function ErrorState({ error, retry }: { error: unknown; retry?: () => void }) {
  const message = error instanceof Error ? error.message : 'Something went wrong.'
  const notFound = error instanceof ApiError && error.status === 404
  return (
    <div role="alert" className="flex flex-col items-start gap-3 rounded-[var(--radius-card)] border border-line p-6">
      <AlertTriangle className="size-5 text-warn" aria-hidden />
      <p className="text-ink">{notFound ? 'This page does not exist, or it was removed.' : message}</p>
      {retry && !notFound && (
        <button onClick={retry} className="press text-sm font-medium text-accent underline">
          Try again
        </button>
      )}
    </div>
  )
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="flex flex-col items-start gap-2 rounded-[var(--radius-card)] border border-dashed border-line p-8">
      <SearchX className="size-5 text-ink-3" aria-hidden />
      <p className="font-medium text-ink">{title}</p>
      {children && <div className="text-sm text-ink-2">{children}</div>}
    </div>
  )
}

export function Skeleton({ className = '' }: { className?: string }) {
  return <div className={`animate-pulse rounded-[var(--radius-control)] bg-raised ${className}`} />
}

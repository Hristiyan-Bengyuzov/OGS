import { X } from 'lucide-react'
import { useEffect, useRef, type ReactNode } from 'react'

// A modal form. It closes only from its own buttons or Escape, so a stray click never throws away typed text.
export function Dialog({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)

  useEffect(() => {
    const dialog = ref.current
    dialog?.showModal()
    // The browser would focus the Close button, and React ignores autoFocus in a dialog that is still closed.
    dialog?.querySelector<HTMLElement>('input:not([type="file"]), select, textarea')?.focus()
    return () => dialog?.close()
  }, [])

  return (
    <dialog
      ref={ref}
      aria-label={title}
      // Left to the browser, one Escape can close this dialog together with another one that is open on top of it.
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return
        e.preventDefault()
        e.stopPropagation()
        onClose()
      }}
      onCancel={(e) => {
        // Closing the file picker of an input inside sends the same event.
        if (e.target !== e.currentTarget) return
        e.preventDefault()
        onClose()
      }}
      className="m-auto w-[min(44rem,calc(100vw-2rem))] rounded-[var(--radius-card)] border border-line bg-ground text-ink backdrop:bg-sunk/80"
    >
      <header className="sticky top-0 z-10 flex items-center justify-between gap-4 border-b border-line bg-ground px-5 py-3.5 sm:px-6">
        <h2 className="truncate text-xl font-semibold">{title}</h2>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close"
          className="press flex size-9 shrink-0 items-center justify-center rounded-full text-ink-3 hover:bg-raised-2 hover:text-ink"
        >
          <X className="size-4" />
        </button>
      </header>
      <div className="px-5 py-6 sm:px-6">{children}</div>
    </dialog>
  )
}

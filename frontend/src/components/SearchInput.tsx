import { Search } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'

// Waits for a pause in typing before it reports the text, so a filter does not send a request per key.
export function SearchInput({ label, value, onSearch }: { label: string; value: string; onSearch: (value: string) => void }) {
  const [text, setText] = useState(value)
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)
  useEffect(() => () => clearTimeout(timer.current), [])

  return (
    <label className="relative min-w-44 flex-1">
      <span className="sr-only">{label}</span>
      <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-3" />
      <input
        type="search"
        value={text}
        placeholder={label}
        className="field pl-9"
        onChange={(e) => {
          const next = e.target.value
          setText(next)
          clearTimeout(timer.current)
          timer.current = setTimeout(() => onSearch(next.trim()), 300)
        }}
      />
    </label>
  )
}

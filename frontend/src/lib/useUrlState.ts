import { useSearchParams } from 'react-router'

// Filters, sorting and paging live in the URL, so a filtered list can be shared and the back button works.
export function useUrlState<K extends string>(defaults: Partial<Record<K, string>> = {}) {
  const [search, setSearch] = useSearchParams()

  const get = (key: K) => search.get(key) ?? defaults[key] ?? ''
  const num = (key: K) => {
    const v = get(key)
    return v === '' || Number.isNaN(Number(v)) ? undefined : Number(v)
  }

  // Any filter change returns to the first page unless the change is the page itself.
  const set = (changes: Partial<Record<K | 'offset', string | number | undefined>>) =>
    setSearch(
      (prev) => {
        const next = new URLSearchParams(prev)
        for (const [key, value] of Object.entries(changes)) {
          if (value === undefined || value === '' || value === defaults[key as K]) next.delete(key)
          else next.set(key, String(value))
        }
        if (!('offset' in changes)) next.delete('offset')
        return next
      },
      { replace: true },
    )

  return { get, num, set }
}

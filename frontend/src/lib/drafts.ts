import { useSyncExternalStore } from 'react'

// Changes that are not saved yet. They live outside the editors, so closing one or opening another page keeps them.
// Pictures and files cannot be stored in the browser for long, so a reload loses them; the browser asks first.

interface Options<Draft> {
  empty: Draft
  // Whether leaving the page would lose something.
  isPending: (draft: Draft) => boolean
  // Frees what a draft no longer needs. Without a next one, the draft is gone.
  release?: (draft: Draft, next?: Draft) => void
}

function warn(e: BeforeUnloadEvent) {
  e.preventDefault()
}

// Every kind of draft warns on its own, so saving one does not silence another.
const pendingStores = new Set<object>()

export function createDrafts<Key, Draft extends object>({ empty, isPending, release }: Options<Draft>) {
  const listeners = new Set<() => void>()
  let drafts: ReadonlyMap<Key, Draft> = new Map()

  function store(next: Map<Key, Draft>) {
    drafts = next
    if ([...next.values()].some(isPending)) pendingStores.add(listeners)
    else pendingStores.delete(listeners)
    if (pendingStores.size) window.addEventListener('beforeunload', warn)
    else window.removeEventListener('beforeunload', warn)
    for (const listener of listeners) listener()
  }

  const get = (key: Key) => drafts.get(key) ?? empty

  function subscribe(listener: () => void) {
    listeners.add(listener)
    return () => listeners.delete(listener)
  }

  return {
    get,
    update(key: Key, changes: Partial<Draft>) {
      const next = { ...get(key), ...changes }
      release?.(get(key), next)
      store(new Map(drafts).set(key, next))
    },
    discard(key: Key) {
      release?.(get(key))
      const next = new Map(drafts)
      next.delete(key)
      store(next)
    },
    move(from: Key, to: Key) {
      const next = new Map(drafts).set(to, get(from))
      next.delete(from)
      store(next)
    },
    useAll: () => useSyncExternalStore(subscribe, () => drafts),
  }
}

import { useSyncExternalStore } from 'react'
import type { ID } from '@/api/types'
import type { Crop } from './crop'

// Changes to games that are not saved yet. They live outside the editor, so closing it or opening another page keeps them.
// Pictures and game files cannot be stored in the browser for long, so a reload loses them; the browser asks first.

export interface GameFields {
  title: string
  description: string
  price: string
  currency: string
  releaseDate: string
  ageRating: string
  publisherId: string
  genreIds: ID[]
}

export interface CoverDraft {
  // The picture as it was chosen, so the crop can be changed again.
  source: File
  crop: Crop
  file: File
  url: string
}

export type SavePart = 'details' | 'cover' | 'file'

export interface GameDraft {
  fields: Partial<GameFields>
  cover?: CoverDraft
  file?: File
  saving?: { part: SavePart; progress?: number }
  errors: Partial<Record<SavePart, Error>>
  saved?: boolean
}

export type DraftKey = ID | 'new'

const empty: GameDraft = { fields: {}, errors: {} }
const listeners = new Set<() => void>()
let drafts: ReadonlyMap<DraftKey, GameDraft> = new Map()

export const isUnsaved = (draft: GameDraft = empty) => !!draft.cover || !!draft.file || Object.keys(draft.fields).length > 0

function warn(e: BeforeUnloadEvent) {
  e.preventDefault()
}

function store(next: Map<DraftKey, GameDraft>) {
  drafts = next
  if ([...next.values()].some((d) => d.saving || isUnsaved(d))) window.addEventListener('beforeunload', warn)
  else window.removeEventListener('beforeunload', warn)
  for (const listener of listeners) listener()
}

export const getDraft = (key: DraftKey) => drafts.get(key) ?? empty

export function updateDraft(key: DraftKey, changes: Partial<GameDraft>) {
  const before = getDraft(key)
  if ('cover' in changes && before.cover && before.cover !== changes.cover) URL.revokeObjectURL(before.cover.url)
  store(new Map(drafts).set(key, { ...before, ...changes }))
}

export function discardDraft(key: DraftKey) {
  const cover = drafts.get(key)?.cover
  if (cover) URL.revokeObjectURL(cover.url)
  const next = new Map(drafts)
  next.delete(key)
  store(next)
}

// A new game gets its id when it is created; what is still waiting to be uploaded moves along.
export function moveDraft(from: DraftKey, to: DraftKey) {
  const next = new Map(drafts).set(to, getDraft(from))
  next.delete(from)
  store(next)
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export const useGameDrafts = () => useSyncExternalStore(subscribe, () => drafts)

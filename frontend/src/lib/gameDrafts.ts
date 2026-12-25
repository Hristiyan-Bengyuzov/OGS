import type { ID } from '@/api/types'
import type { Crop } from './crop'
import { createDrafts } from './drafts'

// Changes to games that are not saved yet.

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

export const isUnsaved = (draft: GameDraft = empty) => !!draft.cover || !!draft.file || Object.keys(draft.fields).length > 0

// A new game gets its id when it is created; what is still waiting to be uploaded moves along.
export const {
  get: getDraft,
  update: updateDraft,
  discard: discardDraft,
  move: moveDraft,
  useAll: useGameDrafts,
} = createDrafts<DraftKey, GameDraft>({
  empty,
  isPending: (draft) => !!draft.saving || isUnsaved(draft),
  release: (draft, next) => {
    if (draft.cover && draft.cover !== next?.cover) URL.revokeObjectURL(draft.cover.url)
  },
})

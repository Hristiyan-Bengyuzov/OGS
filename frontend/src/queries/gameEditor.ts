import { useQueryClient } from '@tanstack/react-query'
import type { Game, GameRequest } from '@/api/types'
import {
  discardDraft,
  getDraft,
  isUnsaved,
  moveDraft,
  updateDraft,
  useGameDrafts,
  type CoverDraft,
  type DraftKey,
  type GameDraft,
  type GameFields,
} from '@/lib/gameDrafts'
import { gameService } from '@/services/gameService'
import { keys } from './keys'

const fieldsOf = (game?: Game): GameFields => ({
  title: game?.title ?? '',
  description: game?.description ?? '',
  price: game ? (game.price / 100).toFixed(2) : '',
  currency: game?.currency ?? 'USD',
  releaseDate: game?.releaseDate ?? '',
  ageRating: game?.ageRating ?? '',
  publisherId: game ? String(game.publisher.id) : '',
  genreIds: game?.genres.map((g) => g.id) ?? [],
})

const same = (a: unknown, b: unknown) =>
  Array.isArray(a) && Array.isArray(b) ? a.length === b.length && a.every((v) => b.includes(v)) : a === b

const requestOf = (f: GameFields): GameRequest => ({
  title: f.title.trim(),
  description: f.description.trim(),
  // Prices are typed in whole units and sent in cents.
  price: Math.round(Number(f.price) * 100),
  currency: f.currency.trim().toUpperCase(),
  releaseDate: f.releaseDate,
  ageRating: f.ageRating.trim(),
  publisherId: Number(f.publisherId),
  genreIds: f.genreIds,
})

const asError = (e: unknown) => (e instanceof Error ? e : new Error('Something went wrong. Try again.'))

// The editor of one game. Nothing reaches the server before save(): changes, the cover and the file wait in a draft.
export function useGameEditor(game?: Game) {
  const queryClient = useQueryClient()
  const key: DraftKey = game?.id ?? 'new'
  const draft: GameDraft = useGameDrafts().get(key) ?? getDraft(key)
  const original = fieldsOf(game)
  const fields: GameFields = { ...original, ...draft.fields }

  const update = (changes: Partial<GameDraft>) => updateDraft(key, { saved: false, ...changes })

  const setField = <K extends keyof GameFields>(name: K, value: GameFields[K]) => {
    const changed = { ...getDraft(key).fields, [name]: value }
    if (same(value, original[name])) delete changed[name]
    update({ fields: changed })
  }

  // Every answer is the whole game, so the open editor is patched instead of re-read.
  const store = (saved: Game) => {
    queryClient.setQueryData(keys.game(saved.id), saved)
    void queryClient.invalidateQueries({ queryKey: ['games'] })
    void queryClient.invalidateQueries({ queryKey: ['publisher'] })
  }

  // The parts are saved one after another. One that fails stays in the draft, so saving again only sends what is left.
  const save = async (onCreated?: (game: Game) => void) => {
    if (getDraft(key).saving) return
    let target = key
    if (!game || Object.keys(draft.fields).length > 0) {
      update({ saving: { part: 'details' }, errors: {} })
      try {
        const saved = game ? await gameService.update(game.id, requestOf(fields)) : await gameService.create(requestOf(fields))
        store(saved)
        updateDraft(key, { fields: {} })
        if (!game) {
          target = saved.id
          moveDraft(key, target)
          onCreated?.(saved)
        }
      } catch (e) {
        updateDraft(key, { saving: undefined, errors: { details: asError(e) } })
        return
      }
    } else update({ errors: {} })

    const id = Number(target)
    const { cover, file } = getDraft(target)
    if (cover) {
      updateDraft(target, { saving: { part: 'cover' } })
      try {
        store(await gameService.uploadCover(id, cover.file))
        updateDraft(target, { cover: undefined })
      } catch (e) {
        updateDraft(target, { errors: { ...getDraft(target).errors, cover: asError(e) } })
      }
    }
    if (file) {
      updateDraft(target, { saving: { part: 'file', progress: 0 } })
      try {
        store(
          await gameService.uploadFile(id, file, (e) => updateDraft(target, { saving: { part: 'file', progress: e.progress ?? 0 } })),
        )
        updateDraft(target, { file: undefined })
      } catch (e) {
        updateDraft(target, { errors: { ...getDraft(target).errors, file: asError(e) } })
      }
    }
    updateDraft(target, { saving: undefined, saved: !isUnsaved(getDraft(target)) })
  }

  return {
    draft,
    fields,
    unsaved: isUnsaved(draft),
    setField,
    setCover: (cover?: CoverDraft) => update({ cover, errors: { ...draft.errors, cover: undefined } }),
    setFile: (file?: File) => update({ file, errors: { ...draft.errors, file: undefined } }),
    discard: () => discardDraft(key),
    save,
  }
}

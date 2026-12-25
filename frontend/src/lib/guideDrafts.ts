import type { Guide, GuideCategory, ID } from '@/api/types'
import type { Crop } from './crop'
import { createDrafts } from './drafts'
import { formatImage, mentionsImage } from './markdown'

// Changes to guides that are not saved yet.

export interface DraftSection {
  // Stays the same when the section is saved for the first time.
  key: string
  id?: ID
  title: string
  body: string
}

export interface GuideContent {
  title: string
  category: GuideCategory
  sections: DraftSection[]
}

export interface ImageDraft {
  // The picture as it was chosen, so the crop can be changed again. An animation has no crop, because cutting it would stop it.
  source: File
  crop?: Crop
  file: File
  url: string
}

export interface GuideDraft {
  // Missing while nothing was changed.
  content?: GuideContent
  // Images that are not uploaded yet, by the id they have in the text.
  images: Record<string, ImageDraft>
  // The editors stay open while saving, so they go on using the ids that new images and sections had before.
  savedImages: Record<string, string>
  sectionKeys: Record<ID, string>
  // Goes up when changes are thrown away, so the editors begin again. After saving they go on, with their undo steps.
  revision: number
  saving?: boolean
  // The section is missing when the title or category was refused.
  error?: { section?: string; error: Error }
  saved?: boolean
}

export const guideDrafts = createDrafts<ID, GuideDraft>({
  empty: { images: {}, savedImages: {}, sectionKeys: {}, revision: 0 },
  isPending: (draft) => !!draft.saving || !!draft.content,
  release: (draft, next) => {
    for (const [id, image] of Object.entries(draft.images)) if (next?.images[id] !== image) URL.revokeObjectURL(image.url)
  },
})

// Older guides have images that their text does not mention. They belong at the end of the section.
export function contentOf(guide: Guide, sectionKeys: Record<ID, string> = {}): GuideContent {
  const mentioned = (id: ID) => guide.sections.some((s) => mentionsImage(s.body, String(id)))
  return {
    title: guide.title,
    category: guide.category,
    sections: guide.sections.map((s) => {
      const images = s.images
        .filter((img) => !mentioned(img.id))
        .map((img) => formatImage({ id: String(img.id), width: 100, x: 50, caption: '' }))
      return { key: sectionKeys[s.id] ?? `s${s.id}`, id: s.id, title: s.title, body: [s.body, ...images].filter(Boolean).join('\n\n') }
    }),
  }
}

export const sameContent = (a: GuideContent, b: GuideContent) =>
  a.title === b.title &&
  a.category === b.category &&
  a.sections.length === b.sections.length &&
  a.sections.every((s, i) => s.key === b.sections[i].key && s.title === b.sections[i].title && s.body === b.sections[i].body)

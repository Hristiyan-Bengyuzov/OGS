import { useMemo } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import type { Guide, GuideSection, ID } from '@/api/types'
import { contentOf, guideDrafts, sameContent, type DraftSection, type GuideContent, type GuideDraft, type ImageDraft } from '@/lib/guideDrafts'
import { formatVideo, mentionsImage, parseVideoUrl, renameImage } from '@/lib/markdown'
import { shareLinkOn } from '@/lib/videos'
import { guideService } from '@/services/guideService'
import { followShareLink } from './guides'
import { keys } from './keys'

const asError = (e: unknown) => (e instanceof Error ? e : new Error('Something went wrong. Try again.'))

let lastNew = 0
const newId = () => `new-${++lastNew}`

// The editor of one guide. Nothing reaches the server before save(): text, order and images wait in a draft.
export function useGuideEditor(guide: Guide) {
  const queryClient = useQueryClient()
  const { id } = guide
  const draft = guideDrafts.useAll().get(id) ?? guideDrafts.get(id)
  const original = useMemo(() => contentOf(guide, draft.sectionKeys), [guide, draft.sectionKeys])
  const content = draft.content ?? original

  // Reads the latest draft, because a picture can be ready long after the last render.
  const change = (update: (content: GuideContent) => GuideContent) => {
    const before = guideDrafts.get(id).content
    const next = update(before ?? original)
    const same = sameContent(next, original)
    if (same && !before) return
    guideDrafts.update(id, { content: same ? undefined : next, saved: false, error: undefined })
  }

  const changeSection = (key: string, changes: Partial<Pick<DraftSection, 'title' | 'body'>>) =>
    change((c) => ({ ...c, sections: c.sections.map((s) => (s.key === key ? { ...s, ...changes } : s)) }))

  const moveSection = (key: string, by: -1 | 1) =>
    change((c) => {
      const sections = [...c.sections]
      const i = sections.findIndex((s) => s.key === key)
      if (!sections[i + by]) return c
      ;[sections[i], sections[i + by]] = [sections[i + by], sections[i]]
      return { ...c, sections }
    })

  const reset = (changes: Partial<GuideDraft>) => {
    guideDrafts.discard(id)
    guideDrafts.update(id, changes)
  }

  const addImage = (image: ImageDraft) => {
    const imageId = newId()
    guideDrafts.update(id, { images: { ...guideDrafts.get(id).images, [imageId]: image } })
    return imageId
  }

  // Sends only what differs. Every step is noted in the cached guide and in the draft, so saving again after an error goes on
  // where it stopped. The guide is not read again, because that would count as a view.
  const save = async () => {
    const start = guideDrafts.get(id)
    if (start.saving || !start.content) return
    const saved = () => queryClient.getQueryData<Guide>(keys.guide(id)) ?? guide
    const patch = (changes: Partial<Guide>) => queryClient.setQueryData<Guide>(keys.guide(id), { ...saved(), ...changes })
    const patchSection = (section: GuideSection) =>
      patch({
        sections: [...saved().sections.filter((s) => s.id !== section.id), section].sort((a, b) => a.position - b.position || a.id - b.id),
      })
    const current = () => guideDrafts.get(id).content ?? start.content!
    const setSections = (update: (section: DraftSection) => DraftSection) =>
      guideDrafts.update(id, { content: { ...current(), sections: current().sections.map(update) } })

    guideDrafts.update(id, { saving: true, saved: false, error: undefined })
    let at: string | undefined
    try {
      const title = current().title.trim()
      const { category } = current()
      if (title !== saved().title || category !== saved().category) {
        const answer = await guideService.update(id, { title, category })
        patch({ title: answer.title, category: answer.category, updatedAt: answer.updatedAt })
      }

      for (const [position, { key }] of current().sections.entries()) {
        at = key
        const section = () => current().sections.find((s) => s.key === key)!
        // Someone can save before the editor knows which video a share link is for.
        for (const line of section().body.split('\n')) {
          const link = shareLinkOn(line)
          const video = link && parseVideoUrl(await followShareLink(queryClient, link).catch(() => undefined))
          if (!video) continue
          // The same way the editor writes it.
          const written = formatVideo({ video: video.url, width: video.width, x: video.x, caption: '' })
          setSections((s) => (s.key === key ? { ...s, body: s.body.split('\n').map((l) => (l === line ? written : l)).join('\n') } : s))
        }
        if (!section().id) {
          const created = await guideService.addSection(id, { title: section().title.trim(), body: section().body, position })
          patchSection({ ...created, images: created.images ?? [] })
          setSections((s) => (s.key === key ? { ...s, id: created.id } : s))
          guideDrafts.update(id, { sectionKeys: { ...guideDrafts.get(id).sectionKeys, [created.id]: key } })
        }
        const sectionId = section().id!
        for (const [imageId, image] of Object.entries(guideDrafts.get(id).images)) {
          if (!mentionsImage(section().body, imageId)) continue
          const uploaded = await guideService.uploadImage(id, sectionId, image.file)
          const before = saved().sections.find((s) => s.id === sectionId)!
          patchSection({ ...before, images: [...before.images, uploaded] })
          setSections((s) => ({ ...s, body: renameImage(s.body, imageId, String(uploaded.id)) }))
          const images = { ...guideDrafts.get(id).images }
          delete images[imageId]
          guideDrafts.update(id, { images, savedImages: { ...guideDrafts.get(id).savedImages, [imageId]: String(uploaded.id) } })
        }
        const before = saved().sections.find((s) => s.id === sectionId)!
        const next = { title: section().title.trim(), body: section().body, position }
        if (before.title !== next.title || before.body !== next.body || before.position !== position) {
          const answer = await guideService.updateSection(id, sectionId, next)
          patchSection({ ...before, ...next, updatedAt: answer.updatedAt })
        }
      }

      at = undefined
      const kept = new Set<ID | undefined>(current().sections.map((s) => s.id))
      for (const { id: sectionId } of saved().sections.filter((s) => !kept.has(s.id))) {
        await guideService.removeSection(id, sectionId)
        patch({ sections: saved().sections.filter((s) => s.id !== sectionId) })
      }
      // An image that no text mentions any more was taken out.
      const mentioned = (imageId: ID) => current().sections.some((s) => mentionsImage(s.body, String(imageId)))
      for (const section of saved().sections)
        for (const image of section.images.filter((img) => !mentioned(img.id))) {
          await guideService.removeImage(id, section.id, image.id)
          const before = saved().sections.find((s) => s.id === section.id)!
          patchSection({ ...before, images: before.images.filter((img) => img.id !== image.id) })
        }
      const { savedImages, sectionKeys, revision } = guideDrafts.get(id)
      reset({ saved: true, savedImages, sectionKeys, revision })
    } catch (e) {
      guideDrafts.update(id, { saving: false, error: { section: at, error: asError(e) } })
    }
    void queryClient.invalidateQueries({ queryKey: ['guides', guide.gameId] })
  }

  return {
    draft,
    content,
    original,
    unsaved: !!draft.content,
    // The text with the ids that its images have on the server.
    withSavedImages: (body: string) =>
      Object.entries(guideDrafts.get(id).savedImages).reduce((text, [from, to]) => renameImage(text, from, to), body),
    change,
    changeSection,
    moveSection,
    addSection: () => change((c) => ({ ...c, sections: [...c.sections, { key: newId(), title: '', body: '' }] })),
    removeSection: (key: string) => change((c) => ({ ...c, sections: c.sections.filter((s) => s.key !== key) })),
    addImage,
    discard: () => reset({ revision: draft.revision + 1 }),
    save,
  }
}

export type GuideEditor = ReturnType<typeof useGuideEditor>

// Where every image of the guide is loaded from. Images of removed sections are gone after saving, so they are missing here too.
export function useImageUrls(guide: Guide, content?: GuideContent, draft?: GuideDraft) {
  return useMemo(() => {
    const kept = content && new Set(content.sections.map((s) => s.id))
    const urls = new Map<string, string>()
    for (const s of guide.sections) if (!kept || kept.has(s.id)) for (const img of s.images) urls.set(String(img.id), img.url)
    for (const [before, id] of Object.entries(draft?.savedImages ?? {})) if (urls.has(id)) urls.set(before, urls.get(id)!)
    for (const [id, image] of Object.entries(draft?.images ?? {})) urls.set(id, image.url)
    return urls
  }, [guide, content, draft])
}

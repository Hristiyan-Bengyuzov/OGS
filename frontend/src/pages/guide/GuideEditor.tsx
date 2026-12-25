import { Plus } from 'lucide-react'
import { useRef, useState, type FormEvent } from 'react'
import { guideCategories, type Guide, type GuideCategory } from '@/api/types'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Edited, Field } from '@/components/Field'
import { useGuideEditor, useImageUrls } from '@/queries/guideEditor'
import { SectionEditor } from './SectionEditor'

export default function GuideEditor({ guide, onClose }: { guide: Guide; onClose: () => void }) {
  const editor = useGuideEditor(guide)
  const { draft, content, original, unsaved } = editor
  const urls = useImageUrls(guide, content, draft)
  const [checked, setChecked] = useState(false)
  const form = useRef<HTMLFormElement>(null)
  const [imageBar, setImageBar] = useState<HTMLElement | null>(null)
  const saving = !!draft.saving

  const focusLater = (selector: string) =>
    requestAnimationFrame(() => {
      const found = form.current?.querySelectorAll<HTMLElement>(selector)
      found?.[found.length - 1]?.focus()
    })

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (!content.title.trim() || content.sections.some((s) => !s.title.trim())) {
      setChecked(true)
      requestAnimationFrame(() => form.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus())
      return
    }
    setChecked(false)
    void editor.save()
  }

  const addSection = () => {
    editor.addSection()
    focusLater('[data-title]')
  }

  return (
    <form
      ref={form}
      noValidate
      // The text is as wide as on the page of the guide, so lines and images look the same: 48rem and the frames around it.
      className="max-w-[calc(52.5rem+4px)]"
      onSubmit={submit}
      onKeyDown={(e) => {
        if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== 's') return
        e.preventDefault()
        if (unsaved && !saving) form.current?.requestSubmit()
      }}
    >
      <h1 className="mb-6 text-3xl font-bold">Edit guide</h1>

      <fieldset disabled={saving} className="min-w-0">
        <div className="flex flex-col gap-6">
          <div className="grid gap-4 sm:grid-cols-[1fr_14rem]">
            <Field
              label="Title"
              maxLength={150}
              value={content.title}
              edited={content.title !== original.title}
              error={checked && !content.title.trim() ? 'Give the guide a title.' : undefined}
              onChange={(e) => editor.change((c) => ({ ...c, title: e.target.value }))}
            />
            <label className="flex flex-col gap-1.5">
              <span className="text-sm font-medium text-ink-2">
                Category
                {content.category !== original.category && <Edited />}
              </span>
              <select
                className="field capitalize"
                data-edited={content.category !== original.category || undefined}
                value={content.category}
                onChange={(e) => editor.change((c) => ({ ...c, category: e.target.value as GuideCategory }))}
              >
                {guideCategories.map((c) => (
                  <option key={c} value={c}>
                    {c}
                  </option>
                ))}
              </select>
            </label>
          </div>

          {content.sections.map((s, i) => (
            <SectionEditor key={`${s.key} ${draft.revision}`} editor={editor} section={s} index={i} count={content.sections.length} urls={urls} untitled={checked} imageBar={imageBar} />
          ))}

          <button
            type="button"
            onClick={addSection}
            className="press flex items-center justify-center gap-2 rounded-[var(--radius-card)] border border-dashed border-line-strong p-5 font-medium text-ink-2 hover:border-ink-3 hover:text-ink"
          >
            <Plus className="size-4" /> {content.sections.length ? 'Add a section' : 'Add the first section'}
          </button>
        </div>
      </fieldset>

      <footer className="sticky -bottom-px z-10 mt-8 flex flex-wrap items-center gap-3 border-t border-line bg-ground py-4">
        <div ref={setImageBar} className="-mb-3 basis-full" />
        <Button type="submit" loading={saving} disabled={!unsaved}>
          Save changes
        </Button>
        <Button type="button" variant="ghost" onClick={onClose}>
          Close
        </Button>
        {saving ? (
          <p role="status" className="text-sm text-ink-2">
            Saving
          </p>
        ) : draft.error ? (
          <p role="alert" className="text-sm text-danger">
            {draft.error.section ? 'Not everything was saved. Check the marked section.' : draft.error.error.message}
          </p>
        ) : unsaved ? (
          <p role="status" className="text-sm text-warn">
            Not saved yet
          </p>
        ) : (
          draft.saved && (
            <p role="status" className="animate-enter text-sm text-tone-ink">
              Saved.
            </p>
          )
        )}
        {unsaved && !saving && (
          <span className="ml-auto">
            <ConfirmButton label="Discard changes" confirm="Discard them" variant="ghost" onConfirm={editor.discard} />
          </span>
        )}
      </footer>
    </form>
  )
}

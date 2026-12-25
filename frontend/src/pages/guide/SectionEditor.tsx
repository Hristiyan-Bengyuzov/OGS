import { ArrowDown, ArrowUp, Crop as CropIcon, Trash2 } from 'lucide-react'
import { NodeSelection } from '@tiptap/pm/state'
import { EditorContent, useEditor, useEditorState, type Editor } from '@tiptap/react'
import { useEffect, useLayoutEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import { Button } from '@/components/Button'
import { ConfirmButton } from '@/components/ConfirmButton'
import { Edited } from '@/components/Field'
import { ImageEditor } from '@/components/ImageEditor'
import { MAX_IMAGE_BYTES } from '@/lib/crop'
import { toDocument, toGuideMarkdown, videoAttrs, type ImageAttrs } from '@/lib/guideDocument'
import type { DraftSection, ImageDraft } from '@/lib/guideDrafts'
import { MIN_IMAGE_WIDTH, MIN_VIDEO_WIDTH } from '@/lib/markdown'
import { isShareLink } from '@/lib/videos'
import type { GuideEditor } from '@/queries/guideEditor'
import { useFollowShareLink } from '@/queries/guides'
import { guideExtensions, writeAfter } from './extensions'
import { changeImage } from './imageView'
import { aligns, Tool, Toolbar } from './Toolbar'

// The width of the text on the page of a guide. A picture that is smaller starts at its own size.
const TEXT_WIDTH = 768

const startWidth = (width: number) => Math.min(100, Math.max(MIN_IMAGE_WIDTH, Math.round((width / TEXT_WIDTH) * 20) * 5))

async function widthOf(file: File) {
  const picture = await createImageBitmap(file)
  const { width } = picture
  picture.close()
  return width
}

// Puts an image or a video below the line with the cursor, or in its place when the line is empty, and selects it.
// Or the cursor goes to the line after it, to go on writing.
function insertImage(editor: Editor, attrs: ImageAttrs, goOn = false) {
  const { state, view } = editor
  const { $from, to } = state.selection
  const image = state.schema.nodes.guideImage.create(attrs)
  const { tr } = state
  const line = $from.parent
  let at = $from.depth ? $from.after() : to
  if (line.isTextblock && !line.content.size && $from.depth === 1) {
    at = $from.before()
    tr.replaceWith(at, $from.after(), image)
  } else tr.insert(at, image)
  if (goOn) {
    writeAfter(tr, at)
    view.dispatch(tr.scrollIntoView())
    return
  }
  tr.setSelection(NodeSelection.create(tr.doc, at))
  view.dispatch(tr)
  view.focus()
  const shown = view.nodeDOM(at)
  if (shown instanceof Element) shown.scrollIntoView({ block: 'center' })
}

// Writes a link in the empty line with the cursor, and goes on in the next line.
function insertLink({ state, view }: Editor, link: string) {
  const { $from } = state.selection
  const { tr, schema } = state
  tr.insert($from.pos, schema.text(link, [schema.marks.link.create({ href: link })]))
  writeAfter(tr, $from.before())
  view.dispatch(tr.scrollIntoView())
}

// The bars at the top and the bottom would cover the line that is written.
const bars = { top: 130, bottom: 110, left: 0, right: 0 }

interface Props {
  editor: GuideEditor
  section: DraftSection
  index: number
  count: number
  urls: ReadonlyMap<string, string>
  // Set after trying to save without a title.
  untitled: boolean
  // The place for the settings of a selected image. It is in the bar at the bottom, so they are always in sight and move nothing.
  imageBar: HTMLElement | null
}

export function SectionEditor({ editor: guide, section, index, count, urls, untitled, imageBar }: Props) {
  const { key } = section
  const saving = !!guide.draft.saving
  const [linking, setLinking] = useState(false)
  // New pictures wait here, one after another. One that is adjusted again is already in the text.
  const [queue, setQueue] = useState<{ source: File; crop?: ImageDraft['crop']; again?: boolean }[]>([])
  const [problem, setProblem] = useState('')
  // A share link that did not become a video.
  const [lost, setLost] = useState<{ link: string; problem: string }>()
  const follow = useFollowShareLink()

  // The images of the editor are drawn outside React, so they look up their address here.
  const [addresses] = useState(() => new Map(urls))
  useLayoutEffect(() => {
    addresses.clear()
    for (const [id, url] of urls) addresses.set(id, url)
  }, [addresses, urls])
  const [start] = useState(() => {
    const document = toDocument(section.body)
    return { document, body: section.body, markdown: toGuideMarkdown(document) }
  })
  const [extensions] = useState(() =>
    guideExtensions(
      (id) => addresses.get(id),
      async (link) => {
        try {
          const video = await follow(link)
          if (!video) setLost({ link, problem: `No video was found behind ${link}. Open it, and copy the address of the page with the video.` })
          return video
        } catch {
          setLost({ link, problem: `${link} could not be looked up right now. Saving the guide tries it again.` })
        }
      },
    ),
  )

  const addImages = async (files: File[]) => {
    setProblem('')
    const pictures = files.filter((f) => /^image\/(jpeg|png|webp|gif)$/.test(f.type))
    if (pictures.length < files.length) setProblem('Only JPEG, PNG, WebP and GIF images can be added.')
    setQueue((q) => [...q, ...pictures.filter((f) => f.type !== 'image/gif').map((source) => ({ source }))])
    // Cutting an animation would stop it, so it goes in as it is.
    for (const file of pictures.filter((f) => f.type === 'image/gif')) {
      if (file.size > MAX_IMAGE_BYTES) setProblem('A GIF can be 5 MB at most.')
      else
        try {
          add({ source: file, file }, await widthOf(file))
        } catch {
          setProblem(`${file.name} is not a picture that can be read.`)
        }
    }
  }

  const editor = useEditor({
    extensions,
    content: start.document,
    editorProps: {
      scrollThreshold: bars,
      scrollMargin: bars,
      attributes: {
        class: 'guide-text guide-editor',
        role: 'textbox',
        'aria-multiline': 'true',
        'aria-label': `Text of section ${index + 1}`,
      },
      handlePaste: ({ state }, e) => {
        const files = [...(e.clipboardData?.files ?? [])]
        const { $from, empty: nothing } = state.selection
        const link = e.clipboardData?.getData('text/plain').trim() ?? ''
        // In the middle of a text it stays a link.
        if (editor && nothing && $from.depth === 1 && $from.parent.type.name === 'paragraph' && !$from.parent.content.size) {
          const video = videoAttrs(link)
          if (video) insertImage(editor, video, true)
          else if (isShareLink(link)) insertLink(editor, link)
          if (video || isShareLink(link)) return true
        }
        // Text copied from an office program comes with a picture of itself.
        if (!files.length || e.clipboardData?.types.includes('text/plain')) return false
        void addImages(files)
        return true
      },
      handleDrop: (view, e) => {
        const files = [...(e.dataTransfer?.files ?? [])]
        if (!files.length) return false
        e.preventDefault()
        const at = view.posAtCoords({ left: e.clientX, top: e.clientY })
        if (at) editor?.commands.setTextSelection(at.pos)
        void addImages(files)
        return true
      },
    },
    // An image at the start would be selected before anyone clicked it.
    onCreate: ({ editor: e }) => e.commands.setTextSelection(e.state.doc.content.size),
    onUpdate: ({ editor: e }) => {
      const markdown = toGuideMarkdown(e.getJSON())
      // Older guides can be written in another way that means the same. Opening one is not a change.
      guide.changeSection(key, { body: guide.withSavedImages(markdown === start.markdown ? start.body : markdown) })
    },
  })

  useEffect(() => {
    editor.setEditable(!saving, false)
    // Saving can have found a video that the editor does not show yet.
    if (!saving) editor.view.dispatch(editor.state.tr.setMeta('saved', true))
  }, [editor, saving])

  const image = useEditorState({
    editor,
    selector: ({ editor: e }) => (e.isActive('guideImage') ? (e.getAttributes('guideImage') as Required<ImageAttrs>) : undefined),
  })
  const empty = useEditorState({ editor, selector: ({ editor: e }) => e.isEmpty })

  // A click anywhere else on the page takes the frame of an image away.
  useEffect(() => {
    if (!image) return
    const onPointerDown = ({ target }: PointerEvent) => {
      if (!(target instanceof Element) || target.closest('dialog, form footer') || target.closest('[data-section]')?.getAttribute('data-section') === key) return
      editor.commands.setTextSelection(editor.state.selection.to)
    }
    document.addEventListener('pointerdown', onPointerDown)
    return () => document.removeEventListener('pointerdown', onPointerDown)
  }, [editor, image, key])

  // Keeps a picture until the guide is saved, and answers with the id it has in the text.
  const keep = (picture: Omit<ImageDraft, 'url'>) => {
    const url = URL.createObjectURL(picture.file)
    const id = guide.addImage({ ...picture, url })
    // It is drawn before the next render.
    addresses.set(id, url)
    return id
  }

  const add = (picture: Omit<ImageDraft, 'url'>, width: number) => {
    insertImage(editor, { id: keep(picture), width: startWidth(width), x: 50, caption: '' })
  }

  const waiting = image ? guide.draft.images[image.id] : undefined
  const original = guide.original.sections.find((s) => s.key === key)
  const edited = !original || original.title !== section.title || original.body !== section.body
  const failed = guide.draft.error?.section === key ? guide.draft.error.error : undefined
  const cropping = queue[0]

  return (
    <section
      aria-label={`Section ${index + 1}`}
      data-section={key}
      className={`flex flex-col gap-4 rounded-[var(--radius-card)] border bg-raised p-4 sm:p-5 ${failed ? 'border-danger' : edited ? 'border-warn/60' : 'border-line'}`}
      onKeyDown={(e) => {
        if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== 'k' || image) return
        e.preventDefault()
        setLinking(true)
      }}
    >
      <div className="flex flex-wrap items-center gap-2">
        <p className="mr-auto text-sm font-medium text-ink-2">
          Section {index + 1}
          {edited && <Edited />}
        </p>
        <Tool label="Move up" icon={ArrowUp} disabled={index === 0} onClick={() => guide.moveSection(key, -1)} />
        <Tool label="Move down" icon={ArrowDown} disabled={index === count - 1} onClick={() => guide.moveSection(key, 1)} />
        {section.title || section.body ? (
          <ConfirmButton label="Remove" confirm="Remove this section" variant="ghost" onConfirm={() => guide.removeSection(key)} />
        ) : (
          <Button type="button" size="sm" variant="ghost" onClick={() => guide.removeSection(key)}>
            Remove
          </Button>
        )}
      </div>

      {/* Always in sight while writing. A phone has no room for that. */}
      <div className="z-6 -mx-1 bg-raised px-1 py-1 sm:sticky sm:top-16">
        <Toolbar editor={editor} linking={linking && !image} onLinking={setLinking} onImages={addImages} onVideo={(link) => insertImage(editor, videoAttrs(link) ?? {})} />
      </div>

      <div className="rounded-[var(--radius-control)] border border-line bg-ground p-4 focus-within:border-line-strong">
        <input
          className="w-full bg-transparent font-display text-2xl font-semibold tracking-tight outline-none placeholder:text-ink-3 aria-invalid:border-b aria-invalid:border-danger"
          maxLength={150}
          placeholder="Section title"
          aria-label={`Title of section ${index + 1}`}
          aria-invalid={(untitled && !section.title.trim()) || undefined}
          data-title
          value={section.title}
          onChange={(e) => guide.changeSection(key, { title: e.target.value })}
        />
        {untitled && !section.title.trim() && <p className="mt-1.5 text-sm text-danger">Give this section a title.</p>}
        <div className="relative mt-4">
          {empty && (
            <p aria-hidden className="pointer-events-none absolute text-ink-3">
              Write here. You can also paste images and video links.
            </p>
          )}
          <EditorContent editor={editor} />
        </div>
      </div>

      {image && !image.external && imageBar && createPortal(
        <div role="group" aria-label={image.video ? 'Selected video' : 'Selected image'} className="mb-4 flex flex-wrap items-center gap-x-4 gap-y-3 border-b border-line pb-4">
          <label className="flex items-center gap-2 text-sm text-ink-2">
            Size
            <input
              type="range"
              min={image.video ? MIN_VIDEO_WIDTH : MIN_IMAGE_WIDTH}
              max={100}
              step={5}
              value={image.width}
              onChange={(e) => changeImage(editor, { width: Number(e.target.value) })}
              className="w-32"
            />
            <span className="tabular w-10 text-ink">{image.width}%</span>
          </label>
          <div className="flex rounded-[var(--radius-control)] border border-line p-0.5">
            {aligns.map(({ x, label, icon }) => (
              <Tool key={x} label={label} icon={icon} active={image.x === x} onClick={() => changeImage(editor, { x })} />
            ))}
          </div>
          <input
            className="field min-w-40 flex-1 !py-1.5 text-sm"
            placeholder="Caption (optional)"
            aria-label="Caption"
            maxLength={200}
            value={image.caption}
            onChange={(e) => changeImage(editor, { caption: e.target.value })}
          />
          <div className="flex gap-2">
            {waiting?.crop && (
              <Button type="button" size="sm" variant="secondary" onClick={() => setQueue([{ source: waiting.source, crop: waiting.crop, again: true }])}>
                <CropIcon className="size-3.5" /> Adjust
              </Button>
            )}
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => editor.chain().deleteSelection().focus(undefined, { scrollIntoView: false }).run()}
            >
              <Trash2 className="size-3.5" /> Remove
            </Button>
          </div>
        </div>,
        imageBar,
      )}

      {lost && section.body.includes(lost.link) && (
        <p role="alert" className="text-sm text-danger">
          {lost.problem}
        </p>
      )}

      {(problem || failed) && (
        <p role="alert" className="text-sm text-danger">
          {problem || failed?.message}
        </p>
      )}

      {cropping && (
        <ImageEditor
          key={`${cropping.source.name} ${queue.length}`}
          kind="image"
          source={cropping.source}
          crop={cropping.crop}
          onCancel={() => setQueue((q) => q.slice(1))}
          onDone={(crop, file) => {
            const picture = { source: cropping.source, crop, file }
            if (cropping.again) changeImage(editor, { id: keep(picture) })
            else add(picture, crop.width)
            setQueue((q) => q.slice(1))
          }}
        />
      )}
    </section>
  )
}

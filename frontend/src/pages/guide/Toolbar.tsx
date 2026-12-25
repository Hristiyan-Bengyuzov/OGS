import {
  Bold,
  EyeOff,
  ImagePlus,
  Italic,
  Link as LinkIcon,
  List,
  ListOrdered,
  Minus,
  Quote,
  Redo2,
  Strikethrough,
  TextAlignCenter,
  TextAlignEnd,
  TextAlignStart,
  Underline,
  Undo2,
  Video as VideoIcon,
  type LucideIcon,
} from 'lucide-react'
import { useEditorState, type Editor } from '@tiptap/react'
import { useRef, useState, type ReactNode } from 'react'
import { Button } from '@/components/Button'
import type { Align, Size } from '@/lib/markdown'
import { findShareLink, findVideo, platforms } from '@/lib/videos'
import { useFollowShareLink } from '@/queries/guides'
import { changeImage } from './imageView'

export const aligns: { align: Align; x: number; label: string; icon: LucideIcon }[] = [
  { align: 'left', x: 0, label: 'Align left', icon: TextAlignStart },
  { align: 'center', x: 50, label: 'Centre', icon: TextAlignCenter },
  { align: 'right', x: 100, label: 'Align right', icon: TextAlignEnd },
]

interface Props {
  editor: Editor
  linking: boolean
  onLinking: (open: boolean) => void
  onImages: (files: File[]) => void
  onVideo: (link: string) => void
}

export function Toolbar({ editor, linking, onLinking, onImages, onVideo }: Props) {
  const [adding, setAdding] = useState(false)
  const state = useEditorState({
    editor,
    selector: ({ editor: e }) => {
      const block = e.state.selection.$from.node(1)
      return {
        style: e.isActive('heading', { level: 3 }) ? '3' : e.isActive('heading', { level: 4 }) ? '4' : '',
        size: (e.getAttributes('size').size as string | undefined) ?? '',
        bold: e.isActive('bold'),
        italic: e.isActive('italic'),
        underline: e.isActive('underline'),
        strike: e.isActive('strike'),
        spoiler: e.isActive('spoiler'),
        bullets: e.isActive('bulletList'),
        numbers: e.isActive('orderedList'),
        quote: e.isActive('blockquote'),
        link: e.isActive('link'),
        image: e.isActive('guideImage'),
        x: e.getAttributes('guideImage').x as number | undefined,
        align: (block?.attrs.align as Align | undefined) ?? 'left',
        undo: e.can().undo(),
        redo: e.can().redo(),
      }
    },
  })
  const run = () => editor.chain().focus(undefined, { scrollIntoView: false })
  const text = !state.image

  return (
    <div className="flex flex-col gap-2">
      <div role="toolbar" aria-label="Formatting" className="flex flex-wrap items-center gap-1.5">
        <Choice
          label="Text style"
          value={state.style}
          options={[
            ['', 'Normal text'],
            ['3', 'Heading'],
            ['4', 'Small heading'],
          ]}
          onChange={(level) => (level ? run().setHeading({ level: Number(level) as 3 | 4 }).run() : run().setParagraph().run())}
        />
        <Choice
          label="Text size"
          value={state.size}
          options={[
            ['small', 'Small'],
            ['', 'Normal size'],
            ['large', 'Large'],
            ['huge', 'Huge'],
          ]}
          onChange={(size) => run().setTextSize((size || undefined) as Size | undefined).run()}
        />
        <Group>
          <Tool label="Bold (Ctrl+B)" icon={Bold} active={state.bold} disabled={!text} onClick={() => run().toggleBold().run()} />
          <Tool label="Italic (Ctrl+I)" icon={Italic} active={state.italic} disabled={!text} onClick={() => run().toggleItalic().run()} />
          <Tool label="Underline (Ctrl+U)" icon={Underline} active={state.underline} disabled={!text} onClick={() => run().toggleUnderline().run()} />
          <Tool label="Strikethrough" icon={Strikethrough} active={state.strike} disabled={!text} onClick={() => run().toggleStrike().run()} />
          <Tool label="Spoiler, hidden until clicked" icon={EyeOff} active={state.spoiler} disabled={!text} onClick={() => run().toggleSpoiler().run()} />
        </Group>
        <Group>
          <Tool label="Bulleted list" icon={List} active={state.bullets} disabled={!text} onClick={() => run().toggleBulletList().run()} />
          <Tool label="Numbered list" icon={ListOrdered} active={state.numbers} disabled={!text} onClick={() => run().toggleOrderedList().run()} />
          <Tool label="Quote" icon={Quote} active={state.quote} disabled={!text} onClick={() => run().toggleBlockquote().run()} />
        </Group>
        <Group>
          {aligns.map(({ align, x, label, icon }) => (
            <Tool
              key={align}
              label={label}
              icon={icon}
              active={text ? state.align === align : state.x === x}
              onClick={() => (text ? run().alignBlocks(align).run() : changeImage(editor, { x }))}
            />
          ))}
        </Group>
        <Group>
          <Tool label="Link (Ctrl+K)" icon={LinkIcon} active={state.link || linking} disabled={!text} onClick={() => (setAdding(false), onLinking(!linking))} />
          <Tool label="Dividing line" icon={Minus} onClick={() => run().setHorizontalRule().run()} />
        </Group>
        <Group>
          <Tool label="Undo (Ctrl+Z)" icon={Undo2} disabled={!state.undo} onClick={() => run().undo().run()} />
          <Tool label="Redo (Ctrl+Y)" icon={Redo2} disabled={!state.redo} onClick={() => run().redo().run()} />
        </Group>
        <Group>
          <label
            title="Image"
            className="press flex size-7 cursor-pointer items-center justify-center rounded-md text-ink-2 hover:bg-raised-2 hover:text-ink has-focus-visible:outline-2 has-focus-visible:outline-ink"
          >
            <ImagePlus className="size-4" />
            <input
              type="file"
              multiple
              accept="image/jpeg,image/png,image/webp,image/gif"
              aria-label="Image"
              className="sr-only"
              onChange={(e) => {
                const files = [...(e.target.files ?? [])]
                // Cleared so that choosing the same file again still counts as a change.
                e.target.value = ''
                onImages(files)
              }}
            />
          </label>
          <Tool
            label="Video"
            icon={VideoIcon}
            active={adding}
            onClick={() => {
              onLinking(false)
              setAdding(!adding)
            }}
          />
        </Group>
      </div>
      {linking && <LinkForm editor={editor} onClose={() => onLinking(false)} />}
      {adding && !linking && (
        <VideoForm
          onClose={() => {
            setAdding(false)
            run().run()
          }}
          onAdd={(link) => {
            setAdding(false)
            onVideo(link)
          }}
        />
      )}
    </div>
  )
}

function LinkForm({ editor, onClose }: { editor: Editor; onClose: () => void }) {
  const current = (editor.getAttributes('link').href as string | undefined) ?? ''
  const close = () => {
    onClose()
    editor.commands.focus(undefined, { scrollIntoView: false })
  }
  const apply = (value: string) => {
    const typed = value.trim()
    if (!typed) return close()
    const href = /^[a-z][a-z\d+.-]*:/i.test(typed) ? typed : `https://${typed}`
    const chain = editor.chain().focus(undefined, { scrollIntoView: false })
    // Without selected text, the address itself becomes the link.
    if (editor.state.selection.empty && !current) chain.insertContent({ type: 'text', text: typed, marks: [{ type: 'link', attrs: { href } }] }).run()
    else chain.extendMarkRange('link').setLink({ href }).run()
    onClose()
  }
  return (
    // Not a form: it already is inside the one that saves the guide.
    <div role="group" aria-label="Link" className="flex flex-wrap items-center gap-2 rounded-[var(--radius-control)] border border-line-strong bg-sunk p-2">
      <input
        className="field min-w-48 flex-1 !py-1.5 text-sm"
        aria-label="Address of the link"
        placeholder="https://"
        defaultValue={current}
        ref={(input) => input?.focus()}
        onKeyDown={(e) => {
          if (e.key !== 'Enter' && e.key !== 'Escape') return
          e.preventDefault()
          e.stopPropagation()
          if (e.key === 'Enter') apply(e.currentTarget.value)
          else close()
        }}
      />
      <Button type="button" size="sm" variant="secondary" onClick={(e) => apply(e.currentTarget.parentElement?.querySelector('input')?.value ?? '')}>
        {current ? 'Change link' : 'Add link'}
      </Button>
      {current && (
        <Button
          type="button"
          size="sm"
          variant="ghost"
          onClick={() => {
            editor.chain().focus(undefined, { scrollIntoView: false }).extendMarkRange('link').unsetLink().run()
            onClose()
          }}
        >
          Remove link
        </Button>
      )}
    </div>
  )
}

function VideoForm({ onClose, onAdd }: { onClose: () => void; onAdd: (link: string) => void }) {
  const [link, setLink] = useState('')
  const [problem, setProblem] = useState('')
  const [searching, setSearching] = useState(false)
  const follow = useFollowShareLink()
  const field = useRef<HTMLInputElement>(null)
  const add = async () => {
    if (searching) return
    const shared = findShareLink(link)
    setSearching(true)
    let video = findVideo(link)?.url
    let failed = false
    try {
      if (!video && shared) video = await follow(shared)
    } catch {
      failed = true
    }
    // It can be closed in the meantime.
    if (!field.current) return
    setSearching(false)
    if (video) onAdd(video)
    else setProblem(failed ? 'This link could not be looked up right now. Try again.' : `No video was found. It needs the link of a video on ${platforms}.`)
  }
  return (
    <div role="group" aria-label="Video" className="flex flex-wrap items-center gap-2 rounded-[var(--radius-control)] border border-line-strong bg-sunk p-2">
      <input
        className="field min-w-48 flex-1 !py-1.5 text-sm"
        aria-label="Link of the video"
        aria-invalid={!!problem || undefined}
        placeholder="Link from YouTube, Twitch, TikTok..."
        value={link}
        readOnly={searching}
        ref={field}
        autoFocus
        onChange={(e) => {
          setLink(e.target.value)
          setProblem('')
        }}
        onKeyDown={(e) => {
          if (e.key !== 'Enter' && e.key !== 'Escape') return
          e.preventDefault()
          e.stopPropagation()
          if (e.key === 'Enter') void add()
          else onClose()
        }}
      />
      <Button type="button" size="sm" variant="secondary" onClick={add} loading={searching}>
        Add video
      </Button>
      {problem && (
        <p role="alert" className="basis-full px-1 text-sm text-danger">
          {problem}
        </p>
      )}
    </div>
  )
}

function Group({ children }: { children: ReactNode }) {
  return <div className="flex rounded-[var(--radius-control)] border border-line bg-sunk p-0.5">{children}</div>
}

export function Tool({ label, icon: Icon, active, disabled, onClick }: { label: string; icon: LucideIcon; active?: boolean; disabled?: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      aria-pressed={active}
      disabled={disabled}
      // The text keeps its selection.
      onMouseDown={(e) => e.preventDefault()}
      onClick={onClick}
      className={`press flex size-7 items-center justify-center rounded-md disabled:opacity-35 ${
        active ? 'bg-tone-soft text-tone-ink' : 'text-ink-2 enabled:hover:bg-raised-2 enabled:hover:text-ink'
      }`}
    >
      <Icon className="size-4" />
    </button>
  )
}

function Choice({ label, value, options, onChange }: { label: string; value: string; options: [string, string][]; onChange: (value: string) => void }) {
  return (
    <select
      aria-label={label}
      title={label}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="h-8 w-27 rounded-[var(--radius-control)] border border-line bg-sunk px-1.5 text-sm text-ink-2 hover:border-line-strong hover:text-ink"
    >
      {options.map(([option, text]) => (
        <option key={option} value={option}>
          {text}
        </option>
      ))}
    </select>
  )
}

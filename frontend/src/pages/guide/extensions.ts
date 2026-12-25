import { Extension, Mark, Node } from '@tiptap/react'
import type { Node as DocumentNode } from '@tiptap/pm/model'
import { NodeSelection, Plugin, TextSelection, type Transaction } from '@tiptap/pm/state'
import type { EditorView } from '@tiptap/pm/view'
import StarterKit from '@tiptap/starter-kit'
import { videoAttrs } from '@/lib/guideDocument'
import { formatImage, formatVideo, parseImageUrl, sizes, type Align, type Size } from '@/lib/markdown'
import { isShareLink } from '@/lib/videos'
import { imageView } from './imageView'

// What a guide can contain. Everything here has to be known to lib/guideDocument.ts, which writes it as Markdown.

declare module '@tiptap/react' {
  interface Commands<ReturnType> {
    guide: {
      setTextSize: (size?: Size) => ReturnType
      toggleSpoiler: () => ReturnType
      alignBlocks: (align: Align) => ReturnType
    }
  }
}

const TextSize = Mark.create({
  name: 'size',
  addAttributes: () => ({ size: { default: 'large', renderHTML: () => ({}) } }),
  parseHTML: () => sizes.map((size) => ({ tag: `span[data-mark="${size}"]`, attrs: { size } })),
  renderHTML: ({ mark }) => ['span', { 'data-mark': mark.attrs.size }, 0],
  addCommands() {
    return {
      setTextSize:
        (size) =>
        ({ commands }) =>
          size ? commands.setMark(this.name, { size }) : commands.unsetMark(this.name),
    }
  },
})

const Spoiler = Mark.create({
  name: 'spoiler',
  parseHTML: () => [{ tag: 'span[data-mark="spoiler"]' }],
  // Its author sees what is in it.
  renderHTML: () => ['span', { 'data-mark': 'spoiler', 'data-shown': '' }, 0],
  addCommands() {
    return {
      toggleSpoiler:
        () =>
        ({ commands }) =>
          commands.toggleMark(this.name),
    }
  },
})

const alignable = ['paragraph', 'heading', 'bulletList', 'orderedList', 'blockquote']

const Alignment = Extension.create({
  name: 'alignment',
  addGlobalAttributes: () => [
    {
      types: alignable,
      attributes: {
        align: {
          default: null,
          parseHTML: (element) => (/^(center|right)$/.test(element.dataset.align ?? '') ? element.dataset.align : null),
          renderHTML: ({ align }) => (align ? { 'data-align': align } : {}),
        },
      },
    },
  ],
  addCommands: () => ({
    // Whole blocks of the guide: Markdown has no way to align one item of a list.
    alignBlocks:
      (align) =>
      ({ tr, state, dispatch }) => {
        const { from, to } = state.selection
        state.doc.forEach((block, at) => {
          if (at > to || at + block.nodeSize <= from || !alignable.includes(block.type.name)) return
          if (dispatch) tr.setNodeAttribute(at, 'align', align === 'left' ? null : align)
        })
        return true
      },
  }),
  addKeyboardShortcuts: () => ({
    // A heading is one line, so both kinds of Enter end it.
    'Shift-Enter': ({ editor }) => editor.isActive('heading') && editor.commands.splitBlock(),
  }),
  priority: 1000,
})

const GuideImage = (urlOf: (id: string) => string | undefined) =>
  Node.create({
    name: 'guideImage',
    group: 'block',
    atom: true,
    addAttributes: () => ({
      id: { default: '', rendered: false },
      width: { default: 100, rendered: false },
      x: { default: 50, rendered: false },
      caption: { default: '', rendered: false },
      // A picture on another website, which guides written by hand can have.
      external: { default: null, rendered: false },
      video: { default: null, rendered: false },
    }),
    parseHTML: () => [
      {
        tag: 'span[data-guide-image]',
        getAttrs: (element) => {
          const ref = parseImageUrl(element.dataset.guideImage) ?? videoAttrs(element.dataset.guideImage)
          return ref ? { ...ref, caption: element.dataset.caption ?? '' } : false
        },
      },
    ],
    // Only used for copying. The editor shows imageView.
    renderHTML: ({ node }) => {
      const { id, width, x, caption, video } = node.attrs
      const url = (video ? formatVideo({ video, width, x, caption: '' }) : formatImage({ id, width, x, caption: '' })).slice(4, -1)
      return ['span', { 'data-guide-image': url, 'data-caption': caption }]
    },
    addNodeView:
      () =>
      ({ node, editor, getPos }) =>
        imageView(node, editor, getPos, urlOf),
  })

// The link that a line consists of. The same rule as showVideo in lib/markdown.ts, by which readers see a video.
function linkIn(paragraph: DocumentNode) {
  if (paragraph.type.name !== 'paragraph' || !paragraph.childCount) return undefined
  const link = paragraph.textContent.trim()
  let plain = true
  paragraph.forEach((n) => (plain &&= n.isText && n.marks.every((m) => m.type.name === 'link' && m.attrs.href === link)))
  return plain ? link : undefined
}

// Puts the cursor in the line after a block, and makes that line if there is none.
export function writeAfter(tr: Transaction, at: number) {
  const after = at + (tr.doc.nodeAt(at)?.nodeSize ?? 0)
  if (!tr.doc.nodeAt(after)?.isTextblock) tr.insert(after, tr.doc.type.schema.nodes.paragraph.create())
  tr.setSelection(TextSelection.create(tr.doc, after + 1))
}

// A line with only the link of a video becomes the video once the cursor is somewhere else, or when the guide is saved.
// A share link first has to be followed, which takes a moment.
const VideoLinks = (follow: (link: string) => Promise<string | undefined>) =>
  Extension.create({
    name: 'videoLinks',
    addProseMirrorPlugins() {
      const videos = new Map<string, string | undefined>()
      let editorView: EditorView | undefined
      // Opening a guide is not a change.
      let changed = false

      const find = async (link: string) => {
        videos.set(link, undefined)
        const video = await follow(link)
        videos.set(link, video)
        // While the guide is saved its text must not change. SectionEditor asks again after that.
        if (video && editorView && !editorView.isDestroyed && editorView.editable) editorView.dispatch(editorView.state.tr)
      }

      return [
        new Plugin({
          view: (view) => {
            editorView = view
            // The text is not in the page yet when this runs, so the form is looked for at the time.
            const onSubmit = ({ target }: Event) => {
              if (target instanceof Element && target.contains(view.dom)) view.dispatch(view.state.tr.setMeta('saving', true))
            }
            document.addEventListener('submit', onSubmit, true)
            return { destroy: () => document.removeEventListener('submit', onSubmit, true) }
          },
          appendTransaction(transactions, _, { doc, selection, schema, tr }) {
            // Undo has to be able to bring the link back.
            if (transactions.some((t) => t.getMeta('history$'))) return null
            changed ||= transactions.some((t) => t.docChanged)
            const saving = transactions.some((t) => t.getMeta('saving'))
            const saved = transactions.some((t) => t.getMeta('saved'))
            doc.forEach((block, at) => {
              if (!saving && !saved && selection.from <= at + block.nodeSize && selection.to >= at) return
              const link = linkIn(block)
              if (!link) return
              if (changed && isShareLink(link) && (!videos.has(link) || (saved && !videos.get(link)))) void find(link)
              const attrs = videoAttrs(videos.get(link) ?? link)
              if (attrs) tr.replaceWith(tr.mapping.map(at), tr.mapping.map(at + block.nodeSize), schema.nodes.guideImage.create(attrs))
            })
            if (!tr.docChanged) return null
            // The cursor was in the link.
            if (tr.selection instanceof NodeSelection && !(selection instanceof NodeSelection)) writeAfter(tr, tr.selection.from)
            return tr
          },
        }),
      ]
    },
  })

export const guideExtensions = (urlOf: (id: string) => string | undefined, follow: (link: string) => Promise<string | undefined>) => [
  StarterKit.configure({
    heading: { levels: [3, 4] },
    link: { openOnClick: false, defaultProtocol: 'https', HTMLAttributes: { target: null, rel: null } },
    dropcursor: { color: 'var(--color-accent)', width: 2 },
  }),
  TextSize,
  Spoiler,
  Alignment,
  GuideImage(urlOf),
  VideoLinks(follow),
]

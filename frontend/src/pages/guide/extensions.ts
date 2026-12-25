import { Extension, Mark, Node } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import { formatImage, parseImageUrl, sizes, type Align, type Size } from '@/lib/markdown'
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
    }),
    parseHTML: () => [
      {
        tag: 'span[data-guide-image]',
        getAttrs: (element) => {
          const ref = parseImageUrl(element.dataset.guideImage)
          return ref ? { ...ref, caption: element.dataset.caption ?? '' } : false
        },
      },
    ],
    // Only used for copying. The editor shows imageView.
    renderHTML: ({ node }) => {
      const { id, width, x, caption } = node.attrs
      const url = formatImage({ id, width, x, caption: '' }).slice(4, -1)
      return ['span', { 'data-guide-image': url, 'data-caption': caption }]
    },
    addNodeView:
      () =>
      ({ node, editor, getPos }) =>
        imageView(node, editor, getPos, urlOf),
  })

export const guideExtensions = (urlOf: (id: string) => string | undefined) => [
  StarterKit.configure({
    heading: { levels: [3, 4] },
    link: { openOnClick: false, defaultProtocol: 'https', HTMLAttributes: { target: null, rel: null } },
    dropcursor: { color: 'var(--color-accent)', width: 2 },
  }),
  TextSize,
  Spoiler,
  Alignment,
  GuideImage(urlOf),
]

import type { JSONContent } from '@tiptap/react'
import { fromMarkdown } from 'mdast-util-from-markdown'
import { toMarkdown, type Handle, type Options } from 'mdast-util-to-markdown'
import { formatImage, formatVideo, parseImageUrl, parseVideoUrl, protect, readGuide, sizes, type ImageRef, type MarkdownNode, type Size } from './markdown'

// Guides are stored as Markdown and written in a rich text editor. This turns one into the other and back.

type Mark = NonNullable<JSONContent['marks']>[number]

// A line without text. Markdown would drop it, so it holds a space that does not count as empty.
const BLANK = '\u00a0'

const isSize = (name?: string): name is Size => (sizes as readonly string[]).includes(name ?? '')

export function toDocument(markdown: string): JSONContent {
  const root = fromMarkdown(protect(markdown)) as MarkdownNode
  readGuide(root)
  const targets = new Map<string, string>()
  const collect = (node: MarkdownNode) => {
    if (node.type === 'definition' && node.identifier) targets.set(node.identifier, node.url ?? '')
    node.children?.forEach(collect)
  }
  collect(root)

  const withMark = (marks: Mark[], mark: Mark) => [...marks.filter((m) => m.type !== mark.type), mark]

  function inline(nodes: MarkdownNode[] = [], marks: Mark[] = []): JSONContent[] {
    return nodes.flatMap((node): JSONContent[] => {
      const add = (type: string, attrs?: Mark['attrs']) => inline(node.children, withMark(marks, attrs ? { type, attrs } : { type }))
      switch (node.type) {
        case 'strong':
          return add('bold')
        case 'emphasis':
          return add('italic')
        case 'link':
          return add('link', { href: node.url })
        case 'linkReference':
          return add('link', { href: targets.get(node.identifier ?? '') })
        case 'mark': {
          const name = node.data?.hProperties.dataMark
          return isSize(name) ? add('size', { size: name }) : add(name ?? 'underline')
        }
        case 'break':
          return [{ type: 'hardBreak' }]
        case 'inlineCode':
          return node.value ? [{ type: 'text', text: node.value, marks: [{ type: 'code' }] }] : []
        default:
          if (node.children) return inline(node.children, marks)
          return node.value ? [marks.length ? { type: 'text', text: node.value, marks } : { type: 'text', text: node.value }] : []
      }
    })
  }

  function blocks(nodes: MarkdownNode[] = [], align?: string): JSONContent[] {
    return nodes.flatMap((node): JSONContent[] => {
      const aligned = align ? { align } : {}
      switch (node.type) {
        case 'paragraph': {
          const content = inline(node.children)
          const blank = content.length === 1 && content[0].text === BLANK
          return [{ type: 'paragraph', attrs: aligned, content: blank ? [] : content }]
        }
        case 'heading':
          return [
            {
              type: 'heading',
              attrs: { ...aligned, level: (node.depth ?? 3) > 3 ? 4 : 3 },
              // A heading is one line.
              content: inline(node.children).map((n) => (n.type === 'hardBreak' ? { type: 'text', text: ' ' } : n)),
            },
          ]
        case 'image':
          return [{ type: 'guideImage', attrs: { ...(parseImageUrl(node.url) ?? videoAttrs(node.url) ?? { external: node.url }), caption: node.alt ?? '' } }]
        case 'list':
          return [
            {
              type: node.ordered ? 'orderedList' : 'bulletList',
              attrs: { ...aligned, ...(node.ordered && { start: node.start ?? 1 }) },
              content: node.children?.map((item) => {
                const content = blocks(item.children)
                if (content[0]?.type !== 'paragraph') content.unshift({ type: 'paragraph' })
                return { type: 'listItem', content }
              }),
            },
          ]
        case 'blockquote': {
          const content = blocks(node.children)
          return [{ type: 'blockquote', attrs: aligned, content: content.length ? content : [{ type: 'paragraph' }] }]
        }
        case 'aligned':
          return blocks(node.children, node.data?.hProperties.dataAlign)
        case 'thematicBreak':
          return [{ type: 'horizontalRule' }]
        case 'code':
          return [{ type: 'codeBlock', attrs: { language: node.lang ?? null }, content: node.value ? [{ type: 'text', text: node.value }] : [] }]
        case 'definition':
          return []
        default:
          if (node.children) return blocks(node.children, align)
          return node.value ? [{ type: 'paragraph', attrs: aligned, content: [{ type: 'text', text: node.value }] }] : []
      }
    })
  }

  const content = blocks(root.children)
  // There is always a line to go on writing after an image or a list. It is not saved.
  if (content[content.length - 1]?.type !== 'paragraph') content.push({ type: 'paragraph' })
  return { type: 'doc', content }
}

const sameMark = (a: Mark, b: Mark) => a.type === b.type && JSON.stringify(a.attrs ?? null) === JSON.stringify(b.attrs ?? null)

function toInline(nodes: JSONContent[]): MarkdownNode[] {
  const result: MarkdownNode[] = []
  for (let i = 0; i < nodes.length; ) {
    const node = nodes[i]
    const marks = node.marks ?? []
    if (node.type === 'hardBreak' && !marks.length) {
      result.push({ type: 'break' })
      i++
      continue
    }
    // The mark that reaches furthest goes around the others.
    let end = i + 1
    let outer: Mark | undefined
    for (const mark of marks) {
      let to = i + 1
      while (to < nodes.length && nodes[to].marks?.some((m) => sameMark(m, mark))) to++
      if (!outer || to > end) [outer, end] = [mark, to]
    }
    if (!outer) {
      // A browser shows several spaces as one, unless they are of the kind that is kept.
      result.push({ type: 'text', value: (node.text ?? '').replace(/ {2,}/g, (run) => `${BLANK.repeat(run.length - 1)} `) })
      i++
      continue
    }
    const inside = nodes.slice(i, end).map((n) => ({ ...n, marks: n.marks?.filter((m) => !sameMark(m, outer)) }))
    i = end
    if (outer.type === 'code') {
      result.push({ type: 'inlineCode', value: inside.map((n) => n.text ?? ' ').join('') })
      continue
    }
    const children = toInline(inside)
    if (outer.type === 'bold') result.push({ type: 'strong', children })
    else if (outer.type === 'italic') result.push({ type: 'emphasis', children })
    else if (outer.type === 'link') result.push({ type: 'link', url: String(outer.attrs?.href ?? ''), children })
    else result.push({ type: 'guideMark', value: outer.type === 'size' ? String(outer.attrs?.size) : outer.type, children })
  }
  return result
}

// Markdown drops spaces and line breaks at the edges of a paragraph, or takes them for something else.
function trimmed(nodes: JSONContent[] = []): JSONContent[] {
  const result = [...nodes]
  const trim = (at: () => number, edge: RegExp) => {
    while (result.length) {
      const node = result[at()]
      const value = node.text?.replace(edge, '')
      if (value) {
        result[at()] = { ...node, text: value }
        return
      }
      result.splice(at(), 1)
    }
  }
  trim(() => 0, /^[ \t\n]+/)
  trim(() => result.length - 1, /[ \t\n]+$/)
  return result
}

const isEmpty = (node: JSONContent) => node.type === 'paragraph' && !trimmed(node.content).length

function toBlock(node: JSONContent): MarkdownNode {
  const children = () => (node.content ?? []).map(toBlock)
  switch (node.type) {
    case 'heading':
      return { type: 'heading', depth: node.attrs?.level, children: toInline(trimmed(node.content)) }
    case 'guideImage':
      return { type: 'paragraph', children: [{ type: 'guideImage', data: node.attrs as never }] }
    case 'bulletList':
    case 'orderedList':
      return {
        type: 'list',
        ordered: node.type === 'orderedList',
        start: node.attrs?.start ?? 1,
        spread: false,
        children: (node.content ?? []).map((item) => {
          const parts = item.content ?? []
          const children = parts.length === 1 && isEmpty(parts[0]) ? [] : parts.map(toBlock)
          return { type: 'listItem', spread: parts.slice(1).some((n) => !n.type?.endsWith('List')), children }
        }),
      }
    case 'blockquote':
      return { type: 'blockquote', children: children() }
    case 'horizontalRule':
      return { type: 'thematicBreak' }
    case 'codeBlock':
      return { type: 'code', lang: node.attrs?.language, value: node.content?.map((n) => n.text).join('') ?? '' }
    default:
      return { type: 'paragraph', children: isEmpty(node) ? [text(BLANK)] : toInline(trimmed(node.content)) }
  }
}

const text = (value: string): MarkdownNode => ({ type: 'text', value })

// "video" is the link of a video that stands in the place of a picture.
export type ImageAttrs = Partial<ImageRef> & { external?: string | null; video?: string | null }

export function videoAttrs(link?: string): ImageAttrs | undefined {
  const video = parseVideoUrl(link)
  return video && { video: video.url, width: video.width, x: video.x }
}

const handlers = {
  guideMark: ((node, _, state, info) => {
    const tracker = state.createTracker(info)
    const open = tracker.move('[')
    const content = tracker.move(state.containerPhrasing(node, { ...tracker.current(), before: open, after: ']' }))
    return `${open}${content}]{.${node.value}}`
  }) satisfies Handle,
  guideImage: ((node) => {
    const { external, video, id = '', width = 100, x = 50, caption = '' } = node.data as ImageAttrs
    if (video) return formatVideo({ video, width, x, caption })
    return external ? toMarkdown({ type: 'image', url: external, alt: caption }).trim() : formatImage({ id, width, x, caption })
  }) satisfies Handle,
  aligned: ((node, _, state, info) => `:::${node.value}\n\n${state.containerFlow(node, info)}\n\n:::`) satisfies Handle,
}

const options: Options = {
  bullet: '-',
  listItemIndent: 'one',
  resourceLink: true,
  handlers: handlers as Options['handlers'],
  unsafe: [
    { character: '[', inConstruct: 'phrasing' },
    { character: ']', inConstruct: 'phrasing' },
    { character: ':', atBreak: true, after: '::' },
  ],
}

export function toGuideMarkdown(document: JSONContent): string {
  const content = [...(document.content ?? [])]
  while (content.length && isEmpty(content[content.length - 1])) content.pop()
  const children: MarkdownNode[] = []
  let group: { align: string; node: MarkdownNode } | undefined
  for (const node of content) {
    const align = node.attrs?.align as string | undefined
    if (!align || align === 'left') {
      group = undefined
      children.push(toBlock(node))
      continue
    }
    if (group?.align !== align) {
      group = { align, node: { type: 'aligned', value: align, children: [] } }
      children.push(group.node)
    }
    group.node.children?.push(toBlock(node))
  }
  return toMarkdown({ type: 'root', children } as never, options).replace(/\n+$/, '')
}

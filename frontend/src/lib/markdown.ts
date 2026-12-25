// Guides are Markdown with three additions that Markdown has no signs for:
//   [text]{.large}            a mark: small, large, huge, underline, strike or spoiler
//   :::center ... :::         centred or right-aligned paragraphs
//   ![Caption](image:12?width=50&x=30)   an uploaded image of the section, by its id
//   ![Caption](https://youtu.be/...#width=50&x=30)   a video. Its link alone in a paragraph is enough (lib/videos.ts).
// Anything that is not written completely is shown as plain text. A single Enter starts a new line, which Markdown would ignore.
// Readers see it through GuideText, authors through the editor (lib/guideDocument.ts). Both use readGuide.

import { parseVideo, type Video } from './videos'

export const sizes = ['small', 'large', 'huge'] as const
export type Size = (typeof sizes)[number]
export type Align = 'left' | 'center' | 'right'

const names = 'small|large|huge|underline|strike|spoiler'

// Images

export interface ImageRef {
  id: string
  // In percent of the width of the text.
  width: number
  // Where it is between the left (0) and the right (100) side.
  x: number
  caption: string
}

export const MIN_IMAGE_WIDTH = 10
// How much of the width has to be free beside an image before text goes there.
const ROOM_FOR_TEXT = 30

const between = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value))

export function parseImageUrl(url = ''): Omit<ImageRef, 'caption'> | undefined {
  const match = /^image:([\w-]+)(?:\?(.*))?$/.exec(url)
  if (!match) return undefined
  return { id: match[1], ...readPlace(match[2], 100, MIN_IMAGE_WIDTH) }
}

function readPlace(from: string | undefined, width: number, smallest: number) {
  const options = new URLSearchParams(from)
  const number = (name: string, missing: number) => {
    const value = Number(options.get(name) ?? missing)
    return Number.isFinite(value) ? value : missing
  }
  const align = options.get('align')
  return {
    width: between(number('width', width), smallest, 100),
    x: align === 'left' ? 0 : align === 'right' ? 100 : between(number('x', 50), 0, 100),
  }
}

function format(caption: string, address: string, sign: string, { width, x }: Pick<ImageRef, 'width' | 'x'>, usual: number) {
  const place = x === 0 ? 'align=left' : x === 100 ? 'align=right' : x !== 50 && `x=${x}`
  const options = [width !== usual && `width=${width}`, place].filter(Boolean).join('&')
  return `![${caption.replace(/\s+/g, ' ').replace(/[\\[\]*_`<&]/g, '\\$&')}](${address}${options && sign + options})`
}

export const formatImage = ({ id, caption, ...place }: ImageRef) => format(caption, `image:${id}`, '?', place, 100)

// Videos. They are placed like images, and never so small that the buttons of the player do not fit.

export const MIN_VIDEO_WIDTH = 30

export function parseVideoUrl(url = ''): (Video & { x: number }) | undefined {
  const video = parseVideo(url)
  return video && { ...video, ...readPlace(url.split('#')[1], video.width, MIN_VIDEO_WIDTH) }
}

export function formatVideo({ video, caption, ...place }: Omit<ImageRef, 'id'> & { video: string }) {
  return format(caption, video, '#', place, parseVideo(video)?.width ?? 100)
}

// Text goes beside an image on the side with more room.
export function placeOf({ width, x }: Pick<ImageRef, 'width' | 'x'>) {
  const left = ((100 - width) * x) / 100
  const right = 100 - width - left
  const beside = x < 50 && right >= ROOM_FOR_TEXT ? 'right' : x > 50 && left >= ROOM_FOR_TEXT ? 'left' : undefined
  return { left, right, beside }
}

export const mentionsImage = (body: string, id: string) => new RegExp(`\\(image:${id}(?![\\w-])`).test(body)

export const renameImage = (body: string, from: string, to: string) =>
  body.replace(new RegExp(`\\(image:${from}(?![\\w-])`, 'g'), `(image:${to}`)

// Reading: turns the additions into nodes of the Markdown tree.

export interface MarkdownNode {
  type: string
  value?: string
  children?: MarkdownNode[]
  data?: { hName: string; hProperties: Record<string, string> }
  url?: string
  alt?: string | null
  title?: string | null
  depth?: number
  ordered?: boolean | null
  start?: number | null
  spread?: boolean | null
  lang?: string | null
  identifier?: string
}

const text = (value: string): MarkdownNode => ({ type: 'text', value })

// The parser drops the backslash of "\[", and then it could no longer be told from the start of a mark.
// So these signs are swapped, until the marks are read, for punctuation of an ancient script that no guide has.
const signs = ['[', ']', '{', ':']
const FIRST = 0x2e30
const hidden = new RegExp(`[${String.fromCharCode(FIRST)}-${String.fromCharCode(FIRST + signs.length - 1)}]`, 'g')

export const protect = (markdown: string) =>
  markdown.replace(/\\[\s\S]/g, (pair) => {
    const sign = signs.indexOf(pair[1])
    return sign < 0 ? pair : String.fromCharCode(FIRST + sign)
  })

function restore(node: MarkdownNode) {
  const back = (value: string, before = '') => value.replace(hidden, (c) => before + signs[c.charCodeAt(0) - FIRST])
  // In code a backslash is only a backslash.
  if (node.value) node.value = back(node.value, node.type === 'inlineCode' || node.type === 'code' ? '\\' : '')
  if (node.url) node.url = back(node.url)
  if (node.alt) node.alt = back(node.alt)
  if (node.title) node.title = back(node.title)
  node.children?.forEach(restore)
}

function readMarks(nodes: MarkdownNode[]): MarkdownNode[] {
  // Every "[" that is still open, with what follows it.
  const open: MarkdownNode[][] = [[]]
  const add = (node: MarkdownNode) => open[open.length - 1].push(node)
  const giveUp = () => {
    const nested = open.pop() ?? []
    add(text('['))
    nested.forEach(add)
  }
  for (const node of nodes) {
    if (node.children) node.children = readMarks(node.children)
    if (node.type !== 'text') {
      add(node)
      continue
    }
    for (const part of (node.value ?? '').split(new RegExp(`(\\[|\\]\\{\\.(?:${names})\\}|\\])`))) {
      const mark = /^\]\{\.(\w+)\}$/.exec(part)?.[1]
      if (part === '[') open.push([])
      else if (mark && open.length > 1) {
        const children = open.pop()
        add({ type: 'mark', children, data: { hName: 'span', hProperties: { dataMark: mark } } })
      } else {
        if (part === ']' && open.length > 1) giveUp()
        part.split('\n').forEach((line, i) => {
          if (i) add({ type: 'break' })
          if (line) add(text(line))
        })
      }
    }
  }
  while (open.length > 1) giveUp()
  return open[0]
}

const isText = (node?: MarkdownNode) => node?.type === 'text'

// An image stands on its own, so a paragraph around it is split.
function splitAtImages(node: MarkdownNode): MarkdownNode[] {
  if ((node.type !== 'paragraph' && node.type !== 'heading') || !node.children) return [node]
  // Takes the images out of links and bold text too.
  const pull = (nodes: MarkdownNode[], images: MarkdownNode[]): MarkdownNode[] =>
    nodes.flatMap((child) => {
      if (child.type === 'image') {
        images.push(child)
        return []
      }
      return child.children ? [{ ...child, children: pull(child.children, images) }] : [child]
    })
  const result: MarkdownNode[] = []
  let line: MarkdownNode[] = []
  const flush = () => {
    const last = line.length - 1
    const trimmed = line
      .map((c, i) => (isText(c) ? { ...c, value: (i === 0 ? c.value?.replace(/^\s+/, '') : c.value)?.replace(i === last ? /[ \t\n]+$/ : /$^/, '') } : c))
      .filter((c) => (isText(c) ? c.value : !c.children || c.children.length))
    if (trimmed.length) result.push({ ...node, children: trimmed })
    line = []
  }
  for (const child of node.children) {
    const images: MarkdownNode[] = []
    line.push(...pull([child], images))
    if (images.length) {
      flush()
      result.push(...images)
    }
  }
  if (!result.length) return [node]
  flush()
  return result
}

const isMarker = (node: MarkdownNode) => node.type === 'marker'

// The ":::" lines may touch the paragraph next to them, so they are cut off it first.
function cutMarkers(node: MarkdownNode): MarkdownNode[] {
  if (node.type !== 'paragraph' || !node.children?.length) return [node]
  const children = [...node.children]
  const before: MarkdownNode[] = []
  const after: MarkdownNode[] = []
  const first = children[0]
  const start = first.type === 'text' && /^:::(center|right)[ \t]*(?:\n|$)/.exec(first.value ?? '')
  if (start) {
    before.push({ type: 'marker', value: start[1] })
    children[0] = text((first.value ?? '').slice(start[0].length))
  }
  const last = children[children.length - 1]
  const end = last.type === 'text' && /(?:^|\n):::[ \t]*$/.exec(last.value ?? '')
  if (end) {
    after.push({ type: 'marker' })
    children[children.length - 1] = text((last.value ?? '').slice(0, end.index))
  }
  const rest = children.filter((c) => c.type !== 'text' || c.value)
  return [...before, ...(rest.length ? [{ ...node, children: rest }] : []), ...after]
}

function readAlignment(nodes: MarkdownNode[]): MarkdownNode[] {
  const result: MarkdownNode[] = []
  let block: MarkdownNode | undefined
  for (const node of nodes.flatMap(cutMarkers)) {
    if (!isMarker(node)) (block?.children ?? result).push(node)
    else if (node.value) {
      block = { type: 'aligned', children: [], data: { hName: 'div', hProperties: { dataAlign: node.value } } }
      result.push(block)
    } else if (block) block = undefined
    else result.push({ type: 'paragraph', children: [text(':::')] })
  }
  return result
}

function readBlocks(node: MarkdownNode) {
  if (!node.children) return
  node.children = node.children.flatMap(splitAtImages)
  for (const child of node.children) if (child.type !== 'paragraph' && child.type !== 'heading') readBlocks(child)
}

// A paragraph that is only the link of a video shows the video. A link with words of its own stays a link.
function showVideo(node: MarkdownNode): MarkdownNode {
  if (node.type === 'aligned') return { ...node, children: node.children?.map(showVideo) }
  if (node.type !== 'paragraph' || node.children?.length !== 1) return node
  const [only] = node.children
  const link = only.type === 'link' && only.children?.length === 1 ? only.children[0] : only
  const url = link.type === 'text' ? (link.value ?? '').trim() : ''
  return (link === only || only.url === url) && parseVideo(url) ? { type: 'image', url, alt: '' } : node
}

// The text must have gone through protect before it was parsed.
export function readGuide(root: MarkdownNode) {
  root.children = readAlignment(root.children ?? []).map(showVideo)
  readBlocks(root)
  root.children = readMarks(root.children)
  restore(root)
}

export const guideMarkdown = () => (tree: { type: string; children?: unknown }) => readGuide(tree as MarkdownNode)

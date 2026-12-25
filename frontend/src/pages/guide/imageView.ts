import type { Editor } from '@tiptap/react'
import type { Node } from '@tiptap/pm/model'
import { NodeSelection } from '@tiptap/pm/state'
import type { NodeView } from '@tiptap/pm/view'
import type { ImageAttrs } from '@/lib/guideDocument'
import { MIN_IMAGE_WIDTH, MIN_VIDEO_WIDTH, placeOf } from '@/lib/markdown'
import { parseVideo, playerAttributes, setUpPlayer } from '@/lib/videos'

// An image or a video in the editor. It looks like the one readers see (components/GuideText.tsx), and it can be dragged to
// another place and resized by its sides. A video does not play here, because clicks and dragging have to reach the editor.

const widthStops = [25, 33, 50, 67, 75, 100]
const placeStops = [0, 50, 100]
// How close, in percent, a width or a place has to come to a stop to stick to it.
const REACH = 2
// Moving less than this, in pixels, is a click.
const CLICK = 4

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value))
const stick = (value: number, stops: number[], reach = REACH) => stops.find((s) => Math.abs(s - value) < reach) ?? Math.round(value)

function element(className: string, parent?: HTMLElement) {
  const made = document.createElement('span')
  made.className = className
  parent?.append(made)
  return made
}

// Calls back while the pointer moves. Escape, or the browser taking over to scroll, cancels.
function follow(e: PointerEvent, target: HTMLElement, onMove: (e: PointerEvent) => void, onEnd: (done: boolean) => void) {
  target.setPointerCapture(e.pointerId)
  const stop = (done: boolean) => {
    target.removeEventListener('pointermove', onMove)
    target.removeEventListener('pointerup', up)
    target.removeEventListener('pointercancel', cancel)
    window.removeEventListener('keydown', key, true)
    if (target.hasPointerCapture(e.pointerId)) target.releasePointerCapture(e.pointerId)
    onEnd(done)
  }
  const up = () => stop(true)
  const cancel = () => stop(false)
  const key = (k: KeyboardEvent) => {
    if (k.key !== 'Escape') return
    k.preventDefault()
    k.stopPropagation()
    stop(false)
  }
  target.addEventListener('pointermove', onMove)
  target.addEventListener('pointerup', up)
  target.addEventListener('pointercancel', cancel)
  window.addEventListener('keydown', key, true)
}

// Every place an image can go: between two blocks, and after an item of a list, so a step can have its own picture.
function placesIn({ view, state }: Editor) {
  const places: { at: number; y: number }[] = []
  const rect = (at: number) => (view.nodeDOM(at) as HTMLElement | null)?.getBoundingClientRect?.()
  const last = state.doc.lastChild
  state.doc.forEach((block, at, index) => {
    const box = rect(at)
    if (!box) return
    places.push({ at, y: box.top })
    if (block.type.name.endsWith('List'))
      block.forEach((item, offset, i) => {
        const itemBox = rect(at + 1 + offset)
        if (itemBox && i < block.childCount - 1) places.push({ at: at + 1 + offset + item.nodeSize - 1, y: itemBox.bottom })
      })
    // An empty line at the end stays there.
    if (index === state.doc.childCount - 1 && !(block === last && block.isTextblock && !block.content.size))
      places.push({ at: at + block.nodeSize, y: box.bottom })
  })
  return places
}

// Changes the selected image and keeps it selected.
export function changeImage(editor: Editor, changes: ImageAttrs) {
  const { selection, tr } = editor.state
  if (!(selection instanceof NodeSelection) || selection.node.type.name !== 'guideImage') return
  for (const [name, value] of Object.entries(changes)) tr.setNodeAttribute(selection.from, name, value)
  editor.view.dispatch(tr)
}

export function imageView(first: Node, editor: Editor, getPos: () => number | undefined, urlOf: (id: string) => string | undefined): NodeView {
  let node = first
  const attrs = () => node.attrs as Required<ImageAttrs>
  const smallest = () => (attrs().video ? MIN_VIDEO_WIDTH : MIN_IMAGE_WIDTH)
  const dom = element('guide-image')
  dom.contentEditable = 'false'
  const picture = document.createElement('img')
  picture.draggable = false
  dom.append(picture)
  let stopPlayer: (() => void) | undefined
  const video = parseVideo(attrs().video ?? '')
  if (video) {
    const frame = document.createElement('iframe')
    for (const [name, value] of Object.entries(playerAttributes)) frame.setAttribute(name, value)
    frame.title = `Video on ${video.platform}`
    frame.tabIndex = -1
    if (video.scrolling) frame.setAttribute('scrolling', video.scrolling)
    frame.style.aspectRatio = String(video.ratio)
    frame.src = video.player
    stopPlayer = setUpPlayer(frame)
    dom.dataset.video = video.ratio < 1 ? 'tall' : 'wide'
    picture.replaceWith(frame)
  }
  const caption = element('guide-caption', dom)
  const missing = element('guide-image-missing', dom)
  missing.textContent = 'This image is no longer part of the guide.'
  const size = element('guide-image-size', dom)

  const show = ({ width, x }: { width: number; x: number } = attrs()) => {
    const { left, right, beside } = placeOf({ width, x })
    dom.style.width = `${width}%`
    dom.style.setProperty('--left', `${left}%`)
    dom.style.setProperty('--right', `${right}%`)
    if (beside) dom.dataset.beside = beside
    else delete dom.dataset.beside
    size.textContent = `${width}%`
  }

  const draw = () => {
    const { id, external, caption: words } = attrs()
    const url = external || urlOf(id)
    if (url && picture.getAttribute('src') !== url) picture.src = url
    picture.hidden = !url
    missing.hidden = !!(url || video)
    picture.alt = words
    caption.textContent = words
    caption.hidden = !words
    dom.toggleAttribute('data-external', !!external)
    show()
  }

  const select = () => {
    const at = getPos()
    if (at === undefined) return
    editor.view.dispatch(editor.state.tr.setSelection(NodeSelection.create(editor.state.doc, at)))
    editor.view.dom.focus({ preventScroll: true })
  }

  const areaOf = () => dom.parentElement!.getBoundingClientRect()

  for (const side of [-1, 1] as const)
    for (const top of [0, 50, 100]) {
      const handle = element('guide-image-handle', dom)
      handle.dataset.side = String(side)
      handle.style.top = `${top}%`
      handle.style.cursor = top === 50 ? 'ew-resize' : (top === 0) === side < 0 ? 'nwse-resize' : 'nesw-resize'
      handle.addEventListener('pointerdown', (e) => {
        if (e.button !== 0 || !editor.isEditable) return
        e.preventDefault()
        e.stopPropagation()
        const area = areaOf().width
        const { width, x } = attrs()
        const { left, right } = placeOf({ width, x })
        // The other side stays where it is. An image in the middle grows on both sides.
        const centred = x === 50
        const least = smallest()
        const largest = centred ? 100 : 100 - (side > 0 ? left : right)
        let next = { width, x }
        follow(
          e,
          handle,
          (m) => {
            const by = ((m.clientX - e.clientX) * side * (centred ? 2 : 1) * 100) / area
            const wanted = clamp(stick(clamp(width + by, least, largest), widthStops, 1.5), least, Math.floor(largest))
            const free = 100 - wanted
            const start = side > 0 ? left : free - right
            next = { width: wanted, x: centred || free <= 0 ? (centred ? 50 : x) : Math.round(clamp((start / free) * 100, 0, 100)) }
            show(next)
          },
          (done) => {
            if (done && next.width !== width) changeImage(editor, next)
            else show()
          },
        )
      })
    }

  dom.addEventListener('pointerdown', (e) => {
    if (e.button !== 0 || !editor.isEditable) return
    const box = dom.getBoundingClientRect()
    const line = element('guide-drop-line')
    let ghost: HTMLElement | undefined
    let pointer = e
    let target: { at: number; x: number } | undefined
    let frame = 0

    const place = () => {
      if (!ghost) return
      const area = editor.view.dom.getBoundingClientRect()
      const style = getComputedStyle(editor.view.dom)
      const areaLeft = area.left + parseFloat(style.paddingLeft)
      const areaWidth = area.width - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
      const free = areaWidth - box.width
      const wanted = ((pointer.clientX - e.clientX + box.left - areaLeft) / free) * 100
      const x = free > 1 ? clamp(stick(clamp(wanted, 0, 100), placeStops, 4), 0, 100) : attrs().x
      const left = areaLeft + (free > 1 ? (free * x) / 100 : 0)
      const top = pointer.clientY - e.clientY + box.top
      ghost.style.translate = `${left}px ${top}px`
      const nearest = placesIn(editor).reduce<{ at: number; y: number } | undefined>(
        (best, p) => (!best || Math.abs(p.y - top) < Math.abs(best.y - top) ? p : best),
        undefined,
      )
      if (!nearest) return
      target = { at: nearest.at, x }
      Object.assign(line.style, { left: `${areaLeft}px`, width: `${areaWidth}px`, top: `${nearest.y}px` })
    }

    // Near the top or bottom of the window the page scrolls along.
    const scroll = () => {
      const edge = 110
      const by = pointer.clientY < edge ? pointer.clientY - edge : Math.max(0, pointer.clientY - (window.innerHeight - edge))
      if (by) {
        window.scrollBy(0, by / 6)
        place()
      }
      frame = requestAnimationFrame(scroll)
    }

    follow(
      e,
      dom,
      (m) => {
        pointer = m
        if (!ghost) {
          if (Math.hypot(m.clientX - e.clientX, m.clientY - e.clientY) < CLICK) return
          select()
          ghost = dom.cloneNode(true) as HTMLElement
          ghost.classList.add('guide-image-ghost')
          ghost.removeAttribute('data-beside')
          // A copy of the player would load the video again.
          const player = ghost.querySelector('iframe')
          if (player) {
            const stand = element('guide-video-ghost')
            stand.textContent = player.title
            stand.style.height = `${dom.querySelector('iframe')?.offsetHeight}px`
            player.replaceWith(stand)
          }
          ghost.style.width = `${box.width}px`
          // Inside a dialog or not, both are placed in the window.
          document.body.append(ghost, line)
          dom.dataset.moving = ''
          frame = requestAnimationFrame(scroll)
        }
        place()
      },
      (done) => {
        cancelAnimationFrame(frame)
        ghost?.remove()
        line.remove()
        delete dom.dataset.moving
        if (!done) return
        if (!ghost) return select()
        const from = getPos()
        if (from === undefined || !target) return
        const { tr } = editor.state
        const moved = node.type.create({ ...node.attrs, x: target.x })
        if (target.at === from || target.at === from + node.nodeSize) tr.setNodeAttribute(from, 'x', target.x)
        else {
          tr.delete(from, from + node.nodeSize)
          tr.insert(tr.mapping.map(target.at), moved)
        }
        let at = from
        tr.doc.descendants((n, pos) => {
          if (n === moved) at = pos
        })
        if (tr.doc.nodeAt(at)?.type === node.type) tr.setSelection(NodeSelection.create(tr.doc, at))
        editor.view.dispatch(tr)
      },
    )
  })
  // Otherwise the browser would start selecting text.
  dom.addEventListener('mousedown', (e) => e.preventDefault())

  draw()
  return {
    dom,
    update(next) {
      if (next.type !== node.type || next.attrs.video !== node.attrs.video) return false
      node = next
      draw()
      return true
    },
    selectNode: () => dom.setAttribute('data-selected', ''),
    deselectNode: () => dom.removeAttribute('data-selected'),
    stopEvent: (e) => /^(pointer|mouse|click|drag|touch)/.test(e.type),
    ignoreMutation: () => true,
    destroy: () => stopPlayer?.(),
  }
}

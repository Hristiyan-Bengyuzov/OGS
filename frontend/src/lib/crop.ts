// A crop is the frame that is laid over a picture, in pixels of that picture. Covers are always 16:9.
// The frame of a cover may reach past the picture; the space around it is then filled in.
export interface Crop {
  left: number
  top: number
  width: number
  // Width divided by height.
  ratio: number
  // The sides can be dragged on their own, which changes the ratio.
  free?: boolean
  // What fills the empty space: a blurred copy of the picture, or a colour. With 'none' the frame stays inside the picture.
  background: 'blur' | 'none' | string
}

// The side or corner of the frame that is being dragged: -1 is left or top, 1 is right or bottom, 0 is neither.
export interface Handle {
  x: -1 | 0 | 1
  y: -1 | 0 | 1
}

export const RATIO = 16 / 9

const MAX_WIDTH = 1920
const MIN_WIDTH = 640
// Room around the picture for a frame that is larger than it.
const ROOM = 1.1

const clamp = (value: number, min: number, max: number) => Math.min(Math.max(min, max), Math.max(min, value))

export const heightOf = (crop: Crop) => crop.width / crop.ratio

const fillWidth = (image: HTMLImageElement, ratio: number) => Math.min(image.naturalWidth, image.naturalHeight * ratio)
const wholeWidth = (image: HTMLImageElement) => Math.max(image.naturalWidth, image.naturalHeight * RATIO)
// Any smaller, and the handles would cover the frame.
const minWidth = (image: HTMLImageElement, crop: Crop) => fillWidth(image, crop.ratio) / (crop.background === 'none' ? 10 : 4)

// What the editor shows.
export function stageOf(image: HTMLImageElement) {
  const width = wholeWidth(image) * ROOM
  const height = width / RATIO
  return { left: (image.naturalWidth - width) / 2, top: (image.naturalHeight - height) / 2, width, height }
}

// The area the frame can move in.
const boundsOf = (image: HTMLImageElement, crop: Crop) =>
  crop.background === 'none' ? { left: 0, top: 0, width: image.naturalWidth, height: image.naturalHeight } : stageOf(image)

const centred = (image: HTMLImageElement, width: number, background: Crop['background'], ratio = RATIO): Crop => ({
  left: (image.naturalWidth - width) / 2,
  top: (image.naturalHeight - width / ratio) / 2,
  width,
  ratio,
  background,
})

// The largest frame without empty space.
export const fillCrop = (image: HTMLImageElement, background: Crop['background'] = 'blur', ratio = RATIO) =>
  centred(image, fillWidth(image, ratio), background, ratio)

// The picture as it is, to be cut into any shape.
export const uncropped = (image: HTMLImageElement): Crop => ({
  left: 0,
  top: 0,
  width: image.naturalWidth,
  ratio: image.naturalWidth / image.naturalHeight,
  free: true,
  background: 'none',
})

export const isUncropped = (image: HTMLImageElement, crop: Crop) =>
  crop.width > image.naturalWidth - 0.5 && heightOf(crop) > image.naturalHeight - 0.5 && !hasEmptySpace(image, crop)

// The smallest frame that holds the whole picture.
export const wholeCrop = (image: HTMLImageElement, background: Crop['background']) => centred(image, wholeWidth(image), background)

export function hasEmptySpace(image: HTMLImageElement, crop: Crop) {
  // Less than half a pixel is rounding.
  return (
    crop.left < -0.5 || crop.top < -0.5 || crop.left + crop.width > image.naturalWidth + 0.5 || crop.top + heightOf(crop) > image.naturalHeight + 0.5
  )
}

function inBounds(image: HTMLImageElement, crop: Crop): Crop {
  const bounds = boundsOf(image, crop)
  return {
    ...crop,
    left: clamp(crop.left, bounds.left, bounds.left + bounds.width - crop.width),
    top: clamp(crop.top, bounds.top, bounds.top + bounds.height - heightOf(crop)),
  }
}

// The target nearest to the value, if one is close enough. It makes the frame stick to the edges of the picture,
// because a frame that is one pixel off would leave a thin line of empty space.
function snap(value: number, targets: number[], reach: number) {
  let best = value
  for (const target of targets) {
    const distance = Math.abs(target - value)
    if (distance <= reach && (best === value || distance < Math.abs(best - value))) best = target
  }
  return best
}

export function moveCrop(image: HTMLImageElement, crop: Crop, x: number, y: number, reach = 0): Crop {
  return inBounds(image, {
    ...crop,
    left: snap(crop.left + x, [0, image.naturalWidth - crop.width], reach),
    top: snap(crop.top + y, [0, image.naturalHeight - heightOf(crop)], reach),
  })
}

// Drags one side or corner to a new place. The opposite one stays where it is, and the shape stays the same.
// A side changes the other direction evenly around the middle, and slides along the picture when it meets its edge.
export function resizeCrop(image: HTMLImageElement, crop: Crop, handle: Handle, x: number, y: number, reach = 0): Crop {
  if (crop.free) return reshapeCrop(image, crop, handle, x, y, reach)
  const bounds = boundsOf(image, crop)
  const height = heightOf(crop)
  const { naturalWidth, naturalHeight } = image
  const right = crop.left + crop.width
  const bottom = crop.top + height

  // The widths at which the moving side reaches the edge of an area. Without a moving side, the area only has to be wide enough.
  const widthTo = (left: number, width: number) => (handle.x > 0 ? left + width - crop.left : handle.x < 0 ? right - left : width)
  const heightTo = (top: number, tall: number) => (handle.y > 0 ? top + tall - crop.top : handle.y < 0 ? bottom - top : tall)

  // A corner follows whichever direction it was dragged furthest in.
  const across = x * handle.x
  const down = y * handle.y * crop.ratio
  const wanted = snap(
    crop.width + (Math.abs(across) > Math.abs(down) ? across : down),
    [widthTo(0, naturalWidth), heightTo(0, naturalHeight) * crop.ratio],
    reach,
  )
  const largest = Math.min(widthTo(bounds.left, bounds.width), heightTo(bounds.top, bounds.height) * crop.ratio)
  const width = clamp(wanted, minWidth(image, crop), largest)

  // Where the frame begins in a direction in which neither side is dragged.
  const slide = (start: number, before: number, after: number, picture: number) => {
    const middle = start + (before - after) / 2
    const wasInside = start > -0.5 && start + before < picture + 0.5
    return wasInside && after <= picture ? clamp(middle, 0, picture - after) : middle
  }
  const tall = width / crop.ratio
  return inBounds(image, {
    ...crop,
    width,
    left: handle.x > 0 ? crop.left : handle.x < 0 ? right - width : slide(crop.left, crop.width, width, naturalWidth),
    top: handle.y > 0 ? crop.top : handle.y < 0 ? bottom - tall : slide(crop.top, height, tall, naturalHeight),
  })
}

// Drags one side or corner and leaves the others where they are.
function reshapeCrop(image: HTMLImageElement, crop: Crop, handle: Handle, x: number, y: number, reach: number): Crop {
  const bounds = boundsOf(image, crop)
  const limit = Math.min(image.naturalWidth, image.naturalHeight) / 10
  // Where the two sides of one direction end up.
  const drag = (side: -1 | 0 | 1, by: number, start: number, end: number, picture: number, first: number, last: number) => {
    // A frame that already is smaller has no room to grow to the limit when it lies at an edge.
    const smallest = Math.min(limit, end - start)
    return [
      side < 0 ? clamp(snap(start + by, [0], reach), first, end - smallest) : start,
      side > 0 ? clamp(snap(end + by, [picture], reach), start + smallest, last) : end,
    ]
  }
  const [left, right] = drag(handle.x, x, crop.left, crop.left + crop.width, image.naturalWidth, bounds.left, bounds.left + bounds.width)
  const [top, bottom] = drag(handle.y, y, crop.top, crop.top + heightOf(crop), image.naturalHeight, bounds.top, bounds.top + bounds.height)
  return { ...crop, left, top, width: right - left, ratio: (right - left) / (bottom - top) }
}

// Makes the frame larger or smaller around its middle.
export function scaleCrop(image: HTMLImageElement, crop: Crop, by: number): Crop {
  const bounds = boundsOf(image, crop)
  const width = clamp(crop.width * by, minWidth(image, crop), Math.min(bounds.width, bounds.height * crop.ratio))
  return inBounds(image, { ...crop, width, left: crop.left + (crop.width - width) / 2, top: crop.top + (crop.width - width) / crop.ratio / 2 })
}

// The editor, its previews and the saved picture are all drawn here, so what you see is what gets saved.
export function drawCrop(canvas: HTMLCanvasElement, image: HTMLImageElement, crop: Crop) {
  const context = canvas.getContext('2d')
  if (!context) throw new Error('This browser cannot edit pictures.')
  const { width: w, height: h } = canvas
  const draw = (area: { left: number; top: number; width: number }) => {
    const scale = w / area.width
    context.drawImage(image, -area.left * scale, -area.top * scale, image.naturalWidth * scale, image.naturalHeight * scale)
  }

  context.imageSmoothingEnabled = true
  context.imageSmoothingQuality = 'high'
  // Under a transparent picture there has to be something, because a JPEG has no transparency.
  context.fillStyle = crop.background === 'blur' || crop.background === 'none' ? '#0c1326' : crop.background
  context.fillRect(0, 0, w, h)
  if (crop.background === 'blur' && hasEmptySpace(image, crop)) {
    context.save()
    context.filter = `blur(${w / 40}px)`
    // Larger than the frame, so the blur has no pale edges.
    draw(centred(image, fillWidth(image, crop.ratio) / 1.15, 'blur', crop.ratio))
    context.restore()
    context.fillStyle = 'rgb(12 19 38 / 0.45)'
    context.fillRect(0, 0, w, h)
  }
  draw(crop)
}

async function encode(canvas: HTMLCanvasElement, name: string, quality: number): Promise<File> {
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality))
  if (!blob) throw new Error('This browser could not make the picture.')
  return new File([blob], `${name.replace(/\.[^.]*$/, '') || 'picture'}.jpg`, { type: 'image/jpeg' })
}

// The cover keeps the detail the picture has, within limits that suit the largest place it is shown.
export async function exportCover(image: HTMLImageElement, crop: Crop, source: File): Promise<File> {
  const canvas = document.createElement('canvas')
  canvas.width = clamp(Math.round(crop.width), MIN_WIDTH, MAX_WIDTH)
  canvas.height = Math.round(canvas.width / crop.ratio)
  drawCrop(canvas, image, crop)
  return encode(canvas, source.name, 0.92)
}

// The server takes images of guides up to this size.
export const MAX_IMAGE_BYTES = 5 * 1024 * 1024
const MAX_HEIGHT = 8000

// A picture that was not cut is sent as it was chosen, so nothing of its quality is lost.
export async function exportImage(image: HTMLImageElement, crop: Crop, source: File): Promise<File> {
  if (isUncropped(image, crop) && source.size <= MAX_IMAGE_BYTES && /^image\/(jpeg|png|webp)$/.test(source.type)) return source
  const scale = Math.min(1, MAX_WIDTH / crop.width, MAX_HEIGHT / heightOf(crop))
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(crop.width * scale))
  canvas.height = Math.max(1, Math.round(heightOf(crop) * scale))
  drawCrop(canvas, image, crop)
  for (const quality of [0.92, 0.8, 0.6]) {
    const file = await encode(canvas, source.name, quality)
    if (file.size <= MAX_IMAGE_BYTES) return file
  }
  throw new Error('This picture is too large. Cut out a smaller part of it.')
}

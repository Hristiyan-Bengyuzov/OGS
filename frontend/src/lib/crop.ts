// Covers are 16:9. A crop is the frame that is laid over a picture, in pixels of that picture.
// The frame may reach past the picture; the space around it is then filled in.
export interface Crop {
  left: number
  top: number
  width: number
  // What fills the empty space: a blurred copy of the picture, or a colour.
  background: 'blur' | string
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

export const heightOf = (crop: Crop) => crop.width / RATIO

const fillWidth = (image: HTMLImageElement) => Math.min(image.naturalWidth, image.naturalHeight * RATIO)
const wholeWidth = (image: HTMLImageElement) => Math.max(image.naturalWidth, image.naturalHeight * RATIO)
// Any smaller, and the handles would cover the frame.
const minWidth = (image: HTMLImageElement) => fillWidth(image) / 4

// The area the frame can move in, which is also what the editor shows.
export function stageOf(image: HTMLImageElement) {
  const width = wholeWidth(image) * ROOM
  const height = width / RATIO
  return { left: (image.naturalWidth - width) / 2, top: (image.naturalHeight - height) / 2, width, height }
}

const centred = (image: HTMLImageElement, width: number, background: Crop['background']): Crop => ({
  left: (image.naturalWidth - width) / 2,
  top: (image.naturalHeight - width / RATIO) / 2,
  width,
  background,
})

// The largest frame without empty space.
export const fillCrop = (image: HTMLImageElement, background: Crop['background'] = 'blur') => centred(image, fillWidth(image), background)

// The smallest frame that holds the whole picture.
export const wholeCrop = (image: HTMLImageElement, background: Crop['background']) => centred(image, wholeWidth(image), background)

export function hasEmptySpace(image: HTMLImageElement, crop: Crop) {
  // Less than half a pixel is rounding.
  return (
    crop.left < -0.5 || crop.top < -0.5 || crop.left + crop.width > image.naturalWidth + 0.5 || crop.top + heightOf(crop) > image.naturalHeight + 0.5
  )
}

function inStage(image: HTMLImageElement, crop: Crop): Crop {
  const stage = stageOf(image)
  return {
    ...crop,
    left: clamp(crop.left, stage.left, stage.left + stage.width - crop.width),
    top: clamp(crop.top, stage.top, stage.top + stage.height - heightOf(crop)),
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
  return inStage(image, {
    ...crop,
    left: snap(crop.left + x, [0, image.naturalWidth - crop.width], reach),
    top: snap(crop.top + y, [0, image.naturalHeight - heightOf(crop)], reach),
  })
}

// Drags one side or corner to a new place. The opposite one stays where it is, and the shape stays 16:9.
// A side changes the other direction evenly around the middle, and slides along the picture when it meets its edge.
export function resizeCrop(image: HTMLImageElement, crop: Crop, handle: Handle, x: number, y: number, reach = 0): Crop {
  const stage = stageOf(image)
  const height = heightOf(crop)
  const { naturalWidth, naturalHeight } = image
  const right = crop.left + crop.width
  const bottom = crop.top + height

  // The widths at which the moving side reaches the edge of an area. Without a moving side, the area only has to be wide enough.
  const widthTo = (left: number, width: number) => (handle.x > 0 ? left + width - crop.left : handle.x < 0 ? right - left : width)
  const heightTo = (top: number, tall: number) => (handle.y > 0 ? top + tall - crop.top : handle.y < 0 ? bottom - top : tall)

  // A corner follows whichever direction it was dragged furthest in.
  const across = x * handle.x
  const down = y * handle.y * RATIO
  const wanted = snap(
    crop.width + (Math.abs(across) > Math.abs(down) ? across : down),
    [widthTo(0, naturalWidth), heightTo(0, naturalHeight) * RATIO],
    reach,
  )
  const largest = Math.min(widthTo(stage.left, stage.width), heightTo(stage.top, stage.height) * RATIO)
  const width = clamp(wanted, minWidth(image), largest)

  // Where the frame begins in a direction in which neither side is dragged.
  const slide = (start: number, before: number, after: number, picture: number) => {
    const middle = start + (before - after) / 2
    const wasInside = start > -0.5 && start + before < picture + 0.5
    return wasInside && after <= picture ? clamp(middle, 0, picture - after) : middle
  }
  const tall = width / RATIO
  return inStage(image, {
    ...crop,
    width,
    left: handle.x > 0 ? crop.left : handle.x < 0 ? right - width : slide(crop.left, crop.width, width, naturalWidth),
    top: handle.y > 0 ? crop.top : handle.y < 0 ? bottom - tall : slide(crop.top, height, tall, naturalHeight),
  })
}

// Makes the frame larger or smaller around its middle.
export function scaleCrop(image: HTMLImageElement, crop: Crop, by: number): Crop {
  const width = clamp(crop.width * by, minWidth(image), stageOf(image).width)
  return inStage(image, { ...crop, width, left: crop.left + (crop.width - width) / 2, top: crop.top + (crop.width - width) / RATIO / 2 })
}

// The editor, its previews and the saved cover are all drawn here, so what you see is what gets saved.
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
  context.fillStyle = crop.background === 'blur' ? '#0c1326' : crop.background
  context.fillRect(0, 0, w, h)
  if (crop.background === 'blur' && hasEmptySpace(image, crop)) {
    context.save()
    context.filter = `blur(${w / 40}px)`
    // Larger than the frame, so the blur has no pale edges.
    draw(centred(image, fillWidth(image) / 1.15, 'blur'))
    context.restore()
    context.fillStyle = 'rgb(12 19 38 / 0.45)'
    context.fillRect(0, 0, w, h)
  }
  draw(crop)
}

// The cover keeps the detail the picture has, within limits that suit the largest place it is shown.
export async function exportCrop(image: HTMLImageElement, crop: Crop, name: string): Promise<File> {
  const canvas = document.createElement('canvas')
  canvas.width = clamp(Math.round(crop.width), MIN_WIDTH, MAX_WIDTH)
  canvas.height = Math.round(canvas.width / RATIO)
  drawCrop(canvas, image, crop)
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.92))
  if (!blob) throw new Error('This browser could not make the cover.')
  return new File([blob], `${name.replace(/\.[^.]*$/, '') || 'cover'}.jpg`, { type: 'image/jpeg' })
}

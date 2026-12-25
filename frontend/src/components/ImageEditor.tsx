import { Plus } from 'lucide-react'
import { useEffect, useRef, useState, type CSSProperties, type KeyboardEvent, type PointerEvent } from 'react'
import {
  drawCrop,
  exportCover,
  exportImage,
  fillCrop,
  hasEmptySpace,
  heightOf,
  moveCrop,
  resizeCrop,
  scaleCrop,
  stageOf,
  uncropped,
  wholeCrop,
  type Crop,
  type Handle,
} from '@/lib/crop'
import { Button } from './Button'
import { Dialog } from './Dialog'

interface Props {
  // A cover is always 16:9, an image of a guide can have any shape.
  kind: 'cover' | 'image'
  source: File
  crop?: Crop
  onCancel: () => void
  onDone: (crop: Crop, file: File) => void
}

const STEP = 1.05
const PLAIN = '#111930'
// How close, in pixels on the screen, the frame has to come to an edge of the picture to stick to it.
const REACH = 7

const handles: (Handle & { cursor: string })[] = [
  { x: -1, y: -1, cursor: 'nwse-resize' },
  { x: 0, y: -1, cursor: 'ns-resize' },
  { x: 1, y: -1, cursor: 'nesw-resize' },
  { x: 1, y: 0, cursor: 'ew-resize' },
  { x: 1, y: 1, cursor: 'nwse-resize' },
  { x: 0, y: 1, cursor: 'ns-resize' },
  { x: -1, y: 1, cursor: 'nesw-resize' },
  { x: -1, y: 0, cursor: 'ew-resize' },
]

// The places a cover is shown in, with about the sizes it has there.
const previews = [
  { label: 'Game page', width: '38%' },
  { label: 'Store', width: '25%' },
  { label: 'Lists', width: '12%' },
]

const shapes = [
  { label: '16:9', ratio: 16 / 9 },
  { label: '4:3', ratio: 4 / 3 },
  { label: 'Square', ratio: 1 },
]

const share = (part: number, whole: number) => `${(part / whole) * 100}%`

// The whole picture with a frame over it, to be moved and resized before anything is uploaded.
export function ImageEditor({ kind, source, crop: initial, onCancel, onDone }: Props) {
  const [image, setImage] = useState<HTMLImageElement>()
  const [crop, setCrop] = useState<Crop | undefined>(initial)
  const [error, setError] = useState('')
  const [working, setWorking] = useState(false)

  useEffect(() => {
    const url = URL.createObjectURL(source)
    const next = new Image()
    next.onload = () => {
      setImage(next)
      setCrop((prev) => prev ?? (kind === 'cover' ? fillCrop(next) : uncropped(next)))
    }
    next.onerror = () => setError('This file is not a picture that can be read. Choose a JPEG, PNG or WebP image.')
    next.src = url
    return () => {
      next.onload = next.onerror = null
      URL.revokeObjectURL(url)
    }
  }, [source, kind])

  const done = async () => {
    if (!image || !crop) return
    setWorking(true)
    try {
      onDone(crop, await (kind === 'cover' ? exportCover : exportImage)(image, crop, source))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'The picture could not be made.')
      setWorking(false)
    }
  }

  const emptySpace = !!image && !!crop && hasEmptySpace(image, crop)

  return (
    <Dialog title={kind === 'cover' ? 'Adjust the cover' : 'Adjust the image'} onClose={onCancel}>
      <div className="flex flex-col gap-5">
        {error ? (
          <p role="alert" className="text-sm text-danger">
            {error}
          </p>
        ) : image && crop ? (
          <>
            {kind === 'cover' && (
              <div className="flex items-end gap-5" aria-label="Previews" role="group">
                {previews.map((p) => (
                  <figure key={p.label} style={{ width: p.width }}>
                    <CropCanvas image={image} crop={crop} width={640} className="w-full rounded-[var(--radius-control)] ring-1 ring-line" />
                    <figcaption className="mt-1.5 text-sm text-ink-3">{p.label}</figcaption>
                  </figure>
                ))}
              </div>
            )}
            <Stage image={image} crop={crop} onChange={setCrop} />
            {kind === 'image' ? (
              <Shapes image={image} crop={crop} onChange={setCrop} />
            ) : (
              <div className="flex flex-wrap items-center gap-x-5 gap-y-3">
                <div className="flex flex-wrap gap-2">
                  <Button type="button" size="sm" variant="secondary" onClick={() => setCrop(fillCrop(image, crop.background))}>
                    Fill the cover
                  </Button>
                  <Button type="button" size="sm" variant="secondary" onClick={() => setCrop(wholeCrop(image, crop.background))}>
                    Whole picture
                  </Button>
                </div>
                {/* Its place is kept when there is no empty space, so the window does not jump while resizing. */}
                <div
                  role="radiogroup"
                  aria-label="Empty space"
                  className={`flex min-h-8 flex-wrap items-center gap-x-4 gap-y-2 text-sm ${emptySpace ? '' : 'invisible'}`}
                >
                  <span className="font-medium text-ink-2">Empty space</span>
                  <label className="flex items-center gap-2">
                    <input type="radio" name="background" checked={crop.background === 'blur'} onChange={() => setCrop({ ...crop, background: 'blur' })} />
                    Blurred
                  </label>
                  <label className="flex items-center gap-2">
                    <input type="radio" name="background" checked={crop.background !== 'blur'} onChange={() => setCrop({ ...crop, background: PLAIN })} />
                    Colour
                  </label>
                  {crop.background !== 'blur' && (
                    <input
                      type="color"
                      aria-label="Colour of the empty space"
                      value={crop.background}
                      onChange={(e) => setCrop({ ...crop, background: e.target.value })}
                      className="h-8 w-12 cursor-pointer rounded border border-line bg-transparent"
                    />
                  )}
                </div>
              </div>
            )}
          </>
        ) : (
          <div className="aspect-video animate-pulse rounded-[var(--radius-control)] bg-raised" />
        )}
      </div>
      <footer className="sticky -bottom-px -mx-5 mt-6 -mb-6 flex flex-wrap items-center gap-3 border-t border-line bg-ground px-5 py-4 sm:-mx-6 sm:px-6">
        {!error && (
          <Button type="button" disabled={!image} loading={working} onClick={done}>
            {kind === 'cover' ? 'Use this cover' : 'Use this image'}
          </Button>
        )}
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
      </footer>
    </Dialog>
  )
}

function Shapes({ image, crop, onChange }: { image: HTMLImageElement; crop: Crop; onChange: (crop: Crop) => void }) {
  const option = (label: string, active: boolean, choose: () => void) => (
    <Button key={label} type="button" size="sm" variant="secondary" aria-pressed={active} className={active ? 'border-accent! bg-raised-2!' : ''} onClick={choose}>
      {label}
    </Button>
  )
  return (
    <div role="group" aria-label="Shape" className="flex flex-wrap items-center gap-2">
      {option('Any shape', !!crop.free, () => onChange({ ...crop, free: true }))}
      {shapes.map((s) =>
        option(s.label, !crop.free && Math.abs(crop.ratio - s.ratio) < 0.001, () => onChange(fillCrop(image, 'none', s.ratio))),
      )}
      <Button type="button" size="sm" variant="ghost" className="ml-auto" onClick={() => onChange(uncropped(image))}>
        Whole picture
      </Button>
    </div>
  )
}

function Stage({ image, crop, onChange }: { image: HTMLImageElement; crop: Crop; onChange: (update: (prev?: Crop) => Crop) => void }) {
  const ref = useRef<HTMLDivElement>(null)
  // Where a drag began. Every move is measured from there, so sticking to an edge never loses the pointer.
  const drag = useRef<{ x: number; y: number; crop: Crop; handle?: Handle }>(undefined)
  const frame = useRef<HTMLDivElement>(null)
  const stage = stageOf(image)

  useEffect(() => frame.current?.focus({ preventScroll: true }), [])

  useEffect(() => {
    const area = ref.current
    if (!area) return
    // React's own wheel listener cannot stop the window behind from scrolling.
    const onWheel = (e: WheelEvent) => {
      e.preventDefault()
      onChange((prev) => scaleCrop(image, prev ?? uncropped(image), Math.exp(e.deltaY / 1000)))
    }
    area.addEventListener('wheel', onWheel, { passive: false })
    return () => area.removeEventListener('wheel', onWheel)
  }, [image, onChange])

  const start = (e: PointerEvent, handle?: Handle) => {
    if (e.button !== 0) return
    e.stopPropagation()
    e.currentTarget.setPointerCapture(e.pointerId)
    drag.current = { x: e.clientX, y: e.clientY, crop, handle }
  }
  const move = (e: PointerEvent) => {
    const from = drag.current
    if (!from || !ref.current || !e.currentTarget.hasPointerCapture(e.pointerId)) return
    e.stopPropagation()
    const scale = stage.width / ref.current.getBoundingClientRect().width
    const x = (e.clientX - from.x) * scale
    const y = (e.clientY - from.y) * scale
    onChange(() => (from.handle ? resizeCrop(image, from.crop, from.handle, x, y, REACH * scale) : moveCrop(image, from.crop, x, y, REACH * scale)))
  }
  const end = () => {
    drag.current = undefined
  }

  const onKeyDown = (e: KeyboardEvent) => {
    const step = stage.width / 100
    const next = {
      ArrowLeft: () => moveCrop(image, crop, -step, 0),
      ArrowRight: () => moveCrop(image, crop, step, 0),
      ArrowUp: () => moveCrop(image, crop, 0, -step),
      ArrowDown: () => moveCrop(image, crop, 0, step),
      '+': () => scaleCrop(image, crop, STEP),
      '=': () => scaleCrop(image, crop, STEP),
      '-': () => scaleCrop(image, crop, 1 / STEP),
    }[e.key]
    if (!next) return
    e.preventDefault()
    onChange(next)
  }

  const place = (area: { left: number; top: number; width: number }, height: number): CSSProperties => ({
    left: share(area.left - stage.left, stage.width),
    top: share(area.top - stage.top, stage.height),
    width: share(area.width, stage.width),
    height: share(height, stage.height),
  })

  return (
    <div className="rounded-[var(--radius-control)] bg-black/50 p-2.5 select-none">
      {/* Never taller than about half the screen, so the previews stay in sight. */}
      <div ref={ref} className="relative mx-auto aspect-video w-[min(100%,calc(40vh*16/9))]">
        <img
          src={image.src}
          alt=""
          draggable={false}
          className="absolute max-w-none opacity-35"
          style={place({ left: 0, top: 0, width: image.naturalWidth }, image.naturalHeight)}
        />
        <div
          role="group"
          tabIndex={0}
          ref={frame}
          aria-label="Frame of the picture. Arrow keys move it, plus and minus resize it."
          className="absolute cursor-move touch-none outline-2 outline-accent focus-visible:outline-ink"
          style={place(crop, heightOf(crop))}
          onPointerDown={(e) => start(e)}
          onPointerMove={move}
          onPointerUp={end}
          onPointerCancel={end}
          onKeyDown={onKeyDown}
        >
          <CropCanvas image={image} crop={crop} width={1280} className="size-full" />
          <div aria-hidden className="pointer-events-none absolute inset-0">
            <span className="absolute inset-y-0 left-1/3 border-l border-dashed border-white/60" />
            <span className="absolute inset-y-0 left-2/3 border-l border-dashed border-white/60" />
            <span className="absolute inset-x-0 top-1/3 border-t border-dashed border-white/60" />
            <span className="absolute inset-x-0 top-2/3 border-t border-dashed border-white/60" />
            <Plus className="absolute top-1/2 left-1/2 size-4 -translate-1/2 text-white/80" />
          </div>
          {handles.map((h) => (
            // The square is small, the area around it that can be grabbed is not.
            <span
              key={`${h.x} ${h.y}`}
              data-handle={`${h.x} ${h.y}`}
              className="absolute flex size-7 -translate-1/2 touch-none items-center justify-center"
              style={{ left: `${(h.x + 1) * 50}%`, top: `${(h.y + 1) * 50}%`, cursor: h.cursor }}
              onPointerDown={(e) => start(e, h)}
              onPointerMove={move}
              onPointerUp={end}
              onPointerCancel={end}
            >
              <span className="size-2.5 bg-accent ring-1 ring-ground" />
            </span>
          ))}
        </div>
      </div>
    </div>
  )
}

function CropCanvas({ image, crop, width, className }: { image: HTMLImageElement; crop: Crop; width: number; className: string }) {
  const ref = useRef<HTMLCanvasElement>(null)
  useEffect(() => {
    if (ref.current) drawCrop(ref.current, image, crop)
  }, [image, crop])
  return <canvas ref={ref} width={width} height={Math.max(1, Math.round(width / crop.ratio))} aria-hidden className={`block ${className}`} />
}

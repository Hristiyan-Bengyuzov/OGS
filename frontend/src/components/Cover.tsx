import { useState } from 'react'

// Game art in a fixed 16:9 frame, the store-capsule shape,, so the grid never shifts while images load.
// Without a cover the title is set in type on a tinted ground instead of an empty box.
export function Cover({ src, title, className = '' }: { src?: string; title: string; className?: string }) {
  const [failed, setFailed] = useState(false)
  const hue = [...title].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 7)

  return (
    <div className={`relative aspect-video overflow-hidden bg-raised ${className}`}>
      {src && !failed ? (
        <img
          src={src}
          alt=""
          loading="lazy"
          decoding="async"
          onError={() => setFailed(true)}
          className="size-full object-cover transition-transform duration-500 ease-[var(--ease-out)] group-hover:scale-[1.03]"
        />
      ) : (
        <div
          className="flex size-full items-end p-4"
          style={{ background: `linear-gradient(160deg, oklch(0.34 0.07 ${hue}), oklch(0.2 0.04 ${hue}))` }}
        >
          <span className="font-display text-2xl leading-[1.05] font-semibold tracking-tight text-ink">{title}</span>
        </div>
      )}
    </div>
  )
}

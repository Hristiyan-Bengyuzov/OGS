import { useState } from 'react'

// Game cover at a fixed 3:4 frame, so the grid never shifts while images load.
// Without a cover the title is set in type on a tinted ground instead of an empty box.
export function Cover({ src, title, className = '' }: { src?: string; title: string; className?: string }) {
  const [failed, setFailed] = useState(false)
  const hue = [...title].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 7)

  return (
    <div className={`relative aspect-[3/4] overflow-hidden bg-raised ${className}`}>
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
          style={{ background: `linear-gradient(160deg, oklch(0.32 0.06 ${hue}), oklch(0.18 0.03 ${hue}))` }}
        >
          <span className="font-display text-2xl leading-[1.05] font-semibold tracking-tight text-ink/90">{title}</span>
        </div>
      )}
    </div>
  )
}

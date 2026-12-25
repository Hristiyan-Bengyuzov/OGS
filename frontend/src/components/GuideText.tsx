import { createContext, memo, useContext, useState, type CSSProperties, type ReactNode } from 'react'
import Markdown, { defaultUrlTransform, type Components } from 'react-markdown'
import { guideMarkdown, parseImageUrl, parseVideoUrl, placeOf, protect, type ImageRef } from '@/lib/markdown'
import { playerAttributes, setUpPlayer, type Video } from '@/lib/videos'

const UrlsContext = createContext<ReadonlyMap<string, string>>(new Map())

const plugins = [guideMarkdown]
const keepImages = (url: string) => (parseImageUrl(url) ? url : defaultUrlTransform(url))

const components: Components = {
  // The titles of sections are the second level, so nothing in the text goes above the third.
  h1: 'h3',
  h2: 'h3',
  a: ({ href, children }) => (
    <a href={href} target="_blank" rel="noreferrer nofollow">
      {children}
    </a>
  ),
  span: ({ node, children }) => {
    const mark = node?.properties.dataMark
    return mark === 'spoiler' ? <Spoiler>{children}</Spoiler> : <span data-mark={mark}>{children}</span>
  },
  img: ({ src, alt }) => {
    const ref = parseImageUrl(typeof src === 'string' ? src : '')
    if (ref) return <GuideImage {...ref} caption={alt ?? ''} />
    const video = parseVideoUrl(typeof src === 'string' ? src : '')
    if (video) return <GuideVideo {...video} caption={alt ?? ''} />
    return <img src={src} alt={alt ?? ''} loading="lazy" />
  },
}

// The text of a guide as readers see it. react-markdown renders no raw HTML.
export const GuideText = memo(function GuideText({ text, urls }: { text: string; urls: ReadonlyMap<string, string> }) {
  return (
    <UrlsContext value={urls}>
      <div className="guide-text">
        <Markdown remarkPlugins={plugins} urlTransform={keepImages} components={components}>
          {protect(text)}
        </Markdown>
      </div>
    </UrlsContext>
  )
})

function Spoiler({ children }: { children: ReactNode }) {
  const [shown, setShown] = useState(false)
  if (shown)
    return (
      <span data-mark="spoiler" data-shown>
        {children}
      </span>
    )
  return (
    <span
      data-mark="spoiler"
      role="button"
      tabIndex={0}
      aria-label="Spoiler. Show it."
      title="Show the spoiler"
      onClick={() => setShown(true)}
      onKeyDown={(e) => {
        if (e.key !== 'Enter' && e.key !== ' ') return
        e.preventDefault()
        setShown(true)
      }}
    >
      <span aria-hidden>{children}</span>
    </span>
  )
}

// The editor draws the same elements in pages/guide/imageView.ts.
function GuideImage({ id, ...place }: ImageRef) {
  const url = useContext(UrlsContext).get(id)
  if (!url) return null
  return (
    <Placed {...place}>
      <img src={url} alt={place.caption} loading="lazy" />
    </Placed>
  )
}

function GuideVideo({ platform, player, ratio, scrolling, ...place }: Video & Omit<ImageRef, 'id'>) {
  return (
    <Placed {...place} video={ratio < 1 ? 'tall' : 'wide'}>
      <iframe
        ref={(frame) => (frame ? setUpPlayer(frame) : undefined)}
        src={player}
        title={place.caption || `Video on ${platform}`}
        style={{ aspectRatio: ratio }}
        scrolling={scrolling}
        {...playerAttributes}
      />
    </Placed>
  )
}

function Placed({ width, x, caption, video, children }: Omit<ImageRef, 'id'> & { video?: 'tall' | 'wide'; children: ReactNode }) {
  const { left, right, beside } = placeOf({ width, x })
  return (
    <span
      className="guide-image"
      data-video={video}
      data-beside={beside}
      style={{ width: `${width}%`, '--left': `${left}%`, '--right': `${right}%` } as CSSProperties}
    >
      {children}
      {caption && (
        <span aria-hidden className="guide-caption">
          {caption}
        </span>
      )}
    </span>
  )
}

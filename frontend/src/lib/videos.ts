// The platforms whose videos and posts can be shown inside a guide, in the player that the platform offers for other websites.
// The address of a player is only ever made from the checked parts of a link, so a guide cannot load any other page.

export interface Video {
  platform: string
  // The link without anything that only tracks who shared it.
  url: string
  player: string
  // Width divided by height.
  ratio: number
  // How wide it is, in percent of the text, when its author did not choose.
  width: number
  // Posts get the height they ask for, so they need no scrollbar.
  scrolling?: 'no'
}

const WIDE = { ratio: 16 / 9, width: 100 }
const TALL = { ratio: 9 / 16, width: 45 }
// Posts have text around the picture. They tell their real height once they are loaded.
const POST = { ratio: 4 / 5, width: 70, scrolling: 'no' } as const

export const platforms = 'YouTube, Twitch, TikTok, Vimeo, Instagram, Facebook, X and Streamable'

// "90", "90s" or "1h2m3s" in seconds.
function secondsOf(time: string | null) {
  const match = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s?)?$/.exec(time ?? '')
  return match ? Number(match[1] ?? 0) * 3600 + Number(match[2] ?? 0) * 60 + Number(match[3] ?? 0) : 0
}

export function parseVideo(link: string): Video | undefined {
  if (!/^https?:\/\/\S+$/i.test(link) || !URL.canParse(link)) return undefined
  const { hostname, pathname, searchParams } = new URL(link)
  const host = hostname.replace(/^(www|m|music|mobile|web)\./, '')
  const path = (pattern: RegExp) => pattern.exec(pathname)?.[1]

  switch (host) {
    case 'youtube.com':
    case 'youtube-nocookie.com':
    case 'youtu.be': {
      const short = path(/^\/shorts\/([\w-]{11})\/?$/)
      const watched = pathname === '/watch' ? /^[\w-]{11}$/.exec(searchParams.get('v') ?? '')?.[0] : undefined
      const id = short ?? watched ?? path(host === 'youtu.be' ? /^\/([\w-]{11})\/?$/ : /^\/(?:live|embed)\/([\w-]{11})\/?$/)
      if (!id) return undefined
      const start = secondsOf(searchParams.get('t') ?? searchParams.get('start'))
      return {
        platform: 'YouTube',
        url: short ? `https://www.youtube.com/shorts/${id}` : `https://www.youtube.com/watch?v=${id}${start ? `&t=${start}` : ''}`,
        player: `https://www.youtube-nocookie.com/embed/${id}${start ? `?start=${start}` : ''}`,
        ...(short ? TALL : WIDE),
      }
    }
    case 'twitch.tv':
    case 'clips.twitch.tv': {
      // Twitch wants to know which website shows the player.
      const parent = `parent=${location.hostname}&autoplay=false`
      const clip = path(host === 'twitch.tv' ? /^\/\w+\/clip\/([\w-]+)\/?$/ : /^\/([\w-]+)\/?$/)
      if (clip && clip !== 'embed')
        return { platform: 'Twitch', url: `https://clips.twitch.tv/${clip}`, player: `https://clips.twitch.tv/embed?clip=${clip}&${parent}`, ...WIDE }
      const id = host === 'twitch.tv' && path(/^\/videos\/(\d+)\/?$/)
      if (!id) return undefined
      const start = secondsOf(searchParams.get('t'))
      return {
        platform: 'Twitch',
        url: `https://www.twitch.tv/videos/${id}${start ? `?t=${start}s` : ''}`,
        player: `https://player.twitch.tv/?video=v${id}&${parent}${start ? `&time=${start}s` : ''}`,
        ...WIDE,
      }
    }
    case 'tiktok.com': {
      // Some share links lead to an address without the name of the author.
      const match = /^\/(@[\w.-]*)\/video\/(\d+)\/?$/.exec(pathname)
      return match
        ? { platform: 'TikTok', url: `https://www.tiktok.com/${match[1]}/video/${match[2]}`, player: `https://www.tiktok.com/player/v1/${match[2]}`, ...TALL }
        : undefined
    }
    case 'vimeo.com':
    case 'player.vimeo.com': {
      // A video that is not listed has a second part, without which it does not play.
      const match = /^\/(?:video\/|channels\/[\w-]+\/)?(\d+)(?:\/([\da-f]+))?\/?$/.exec(pathname)
      if (!match) return undefined
      const secret = match[2] ?? /^[\da-f]+$/.exec(searchParams.get('h') ?? '')?.[0]
      return {
        platform: 'Vimeo',
        url: `https://vimeo.com/${match[1]}${secret ? `/${secret}` : ''}`,
        player: `https://player.vimeo.com/video/${match[1]}${secret ? `?h=${secret}` : ''}`,
        ...WIDE,
      }
    }
    case 'instagram.com': {
      const match = /^\/(?:(?!share\/)[\w.]+\/)?(p|reel|tv)s?\/([\w-]+)\/?$/.exec(pathname)
      if (!match || match[2] === 'audio') return undefined
      const url = `https://www.instagram.com/${match[1]}/${match[2]}/`
      return { platform: 'Instagram', url, player: `${url}embed/`, ...POST }
    }
    case 'facebook.com': {
      const reel = path(/^\/reel\/(\d+)\/?$/)
      const watched = /^\/watch\/?$/.test(pathname) ? /^\d+$/.exec(searchParams.get('v') ?? '')?.[0] : undefined
      const id = reel ?? watched ?? path(/^\/[\w.-]+\/videos\/(?:[^/]+\/)?(\d+)\/?$/)
      if (!id) return undefined
      const url = reel ? `https://www.facebook.com/reel/${id}` : `https://www.facebook.com/watch/?v=${id}`
      return { platform: 'Facebook', url, player: `https://www.facebook.com/plugins/video.php?href=${encodeURIComponent(url)}`, ...(reel ? TALL : WIDE) }
    }
    case 'x.com':
    case 'twitter.com': {
      const match = /^\/(\w+)\/status\/(\d+)(?:\/(?:video|photo)\/\d+)?\/?$/.exec(pathname)
      return match
        ? {
            platform: 'X',
            url: `https://x.com/${match[1]}/status/${match[2]}`,
            player: `https://platform.twitter.com/embed/Tweet.html?id=${match[2]}&theme=dark&dnt=true`,
            ...POST,
          }
        : undefined
    }
    case 'streamable.com': {
      const id = path(/^\/(?:e\/)?([a-z\d]+)\/?$/)
      return id ? { platform: 'Streamable', url: `https://streamable.com/${id}`, player: `https://streamable.com/e/${id}`, ...WIDE } : undefined
    }
  }
  return undefined
}

// The Share buttons of some apps give a short link that does not say which video it is. Only the server can follow it.
export function isShareLink(link: string) {
  if (!/^https?:\/\/\S+$/i.test(link) || !URL.canParse(link)) return false
  const { hostname, pathname } = new URL(link)
  switch (hostname.replace(/^(www|m|web)\./, '')) {
    case 'vm.tiktok.com':
    case 'vt.tiktok.com':
    case 'fb.watch':
      return /^\/[\w-]+\/?$/.test(pathname)
    case 'tiktok.com':
      return /^\/t\/\w+\/?$/.test(pathname)
    case 'facebook.com':
      return /^\/share\/(?:[rv]\/)?[\w-]+\/?$/.test(pathname)
    case 'instagram.com':
      return /^\/share\/(?:(?:reel|p)\/)?[\w-]+\/?$/.test(pathname)
  }
  return false
}

// The share link that a line of Markdown consists of: written as it is, or as a link with its own address as the text.
export function shareLinkOn(line: string) {
  const [, plain, text, address] = /^(?:<?(https?:[^\s<>]+)>?|\[(\S+)\]\(<?([^\s<>]+)>?\))\s*$/i.exec(line) ?? []
  const link = plain ?? (text?.replace(/\\([^a-z\d\s])/gi, '$1') === address ? address : undefined)
  return link && isShareLink(link) ? link : undefined
}

export function findShareLink(typed: string) {
  const link = /^https?:/i.test(typed.trim()) ? typed.trim() : `https://${typed.trim()}`
  return isShareLink(link) ? link : undefined
}

// The video in what someone typed or pasted: a link with or without "https://", or the code a platform gives for websites.
export function findVideo(typed: string): Video | undefined {
  const text = typed.trim()
  for (const link of text.match(/https?:\/\/[^\s"'<>]+/gi) ?? [`https://${text}`]) {
    const video = parseVideo(link.replaceAll('&amp;', '&'))
    if (video) return video
  }
  return undefined
}

// The same player for readers and in the editor.
export function setUpPlayer(frame: HTMLIFrameElement) {
  const onMessage = ({ source, origin, data }: MessageEvent) => {
    if (source !== frame.contentWindow) return
    let height: unknown
    try {
      const message = typeof data === 'string' ? JSON.parse(data) : data
      if (origin === 'https://www.instagram.com' && message?.type === 'MEASURE') height = message.details?.height
      if (origin === 'https://platform.twitter.com') height = message?.['twttr.embed']?.params?.[0]?.height
    } catch {
      return
    }
    if (typeof height !== 'number' || !(height > 0)) return
    frame.style.aspectRatio = 'auto'
    frame.style.height = `${Math.min(height, 2000)}px`
  }
  window.addEventListener('message', onMessage)
  return () => window.removeEventListener('message', onMessage)
}

export const playerAttributes = {
  // It can play, open its own website in a new tab and go full screen, but it cannot lead this page somewhere else.
  sandbox: 'allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox allow-presentation allow-forms',
  allow: 'autoplay; encrypted-media; fullscreen; picture-in-picture',
  loading: 'lazy',
  // YouTube refuses to play when it is not told which website it is on.
  referrerPolicy: 'strict-origin-when-cross-origin',
} as const

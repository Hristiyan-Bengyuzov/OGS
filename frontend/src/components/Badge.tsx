import type { ReactNode } from 'react'

const tones = {
  neutral: 'bg-raised-2 text-ink-2',
  tone: 'bg-tone-soft text-tone-ink',
  warn: 'bg-accent-soft text-warn',
}

export function Badge({ tone = 'neutral', children }: { tone?: keyof typeof tones; children: ReactNode }) {
  return <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap ${tones[tone]}`}>{children}</span>
}

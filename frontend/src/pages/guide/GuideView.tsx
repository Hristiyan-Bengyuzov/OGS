import type { ReactNode } from 'react'
import type { GuideCategory } from '@/api/types'
import { GuideText } from '@/components/GuideText'

// What readers see.

export function GuideHeading({ category, title, children }: { category: GuideCategory; title: string; children?: ReactNode }) {
  return (
    <header className="mb-10 flex flex-col gap-4 border-b border-line pb-8">
      <span className="self-start rounded-full bg-tone-soft px-2.5 py-0.5 text-xs text-tone-ink capitalize">{category}</span>
      <h1 className="text-[clamp(2rem,4.5vw,3.25rem)] leading-[1.05] font-bold break-words">{title}</h1>
      {children}
    </header>
  )
}

export function GuideSections({ sections, urls }: { sections: { id: string; title: string; body: string }[]; urls: ReadonlyMap<string, string> }) {
  if (sections.length === 0) return <p className="text-ink-3">This guide has no sections yet.</p>
  return (
    <>
      {sections.length > 1 && (
        <nav aria-label="Contents" className="mb-10 rounded-[var(--radius-card)] border border-line bg-raised p-5">
          <p className="mb-2 font-medium">Contents</p>
          <ol className="list-decimal pl-6 text-ink-2 marker:text-ink-3">
            {sections.map((s) => (
              <li key={s.id} className="my-1">
                <a href={`#${s.id}`} className="hover:text-ink hover:underline">
                  {s.title}
                </a>
              </li>
            ))}
          </ol>
        </nav>
      )}
      <div className="flex flex-col gap-12">
        {sections.map((s) => (
          <section key={s.id} aria-labelledby={s.id} className="flex flex-col gap-4">
            <h2 id={s.id} className="scroll-mt-24 text-2xl font-semibold break-words">
              {s.title}
            </h2>
            {s.body && <GuideText text={s.body} urls={urls} />}
          </section>
        ))}
      </div>
    </>
  )
}

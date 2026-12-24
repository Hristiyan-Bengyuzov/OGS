import { useUrlState } from '@/lib/useUrlState'
import { GamesTab } from './catalog/GamesTab'
import { GenresTab } from './catalog/GenresTab'
import { PublishersTab } from './catalog/PublishersTab'

const tabs = [
  { value: 'games', label: 'Games' },
  { value: 'genres', label: 'Genres' },
  { value: 'publishers', label: 'Publishers' },
]

export default function Catalog() {
  const url = useUrlState<'tab' | 'search' | 'game'>({ tab: 'games' })
  const tab = url.get('tab')

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-4xl font-bold sm:text-5xl">Catalog</h1>
        <div className="flex gap-1 rounded-[var(--radius-control)] border border-line p-1" role="group" aria-label="Section">
          {tabs.map((t) => (
            <button
              key={t.value}
              type="button"
              aria-pressed={tab === t.value}
              onClick={() => url.set({ tab: t.value, search: '', game: '' })}
              className={`press rounded-md px-3 py-1.5 text-sm font-medium ${
                tab === t.value ? 'bg-raised-2 text-ink' : 'text-ink-2 hover:text-ink'
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>
      {tab === 'genres' ? <GenresTab /> : tab === 'publishers' ? <PublishersTab /> : <GamesTab />}
    </>
  )
}

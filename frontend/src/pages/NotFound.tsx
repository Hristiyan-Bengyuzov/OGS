import { ButtonLink } from '@/components/Button'
import { Page } from '@/components/Layout'

export default function NotFound() {
  return (
    <Page className="flex min-h-[60dvh] flex-col items-start justify-center gap-5">
      <p className="tabular font-display text-7xl font-bold text-ink-3">404</p>
      <h1 className="text-3xl font-semibold">No page at this address.</h1>
      <p className="max-w-[50ch] text-ink-2">The link may be old, or the game or guide was removed.</p>
      <ButtonLink to="/games">Browse games</ButtonLink>
    </Page>
  )
}

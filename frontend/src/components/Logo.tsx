import { Link } from 'react-router'

export function Logo() {
  return (
    <Link to="/" className="group flex items-baseline gap-0.5 font-display text-xl font-bold tracking-tight" aria-label="OGS home">
      OGS
      <span className="inline-block size-1.5 rounded-full bg-accent transition-transform duration-300 ease-[var(--ease-out)] group-hover:scale-150" />
    </Link>
  )
}

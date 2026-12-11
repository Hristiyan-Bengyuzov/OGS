import { Page } from '@/components/Layout'

const facts = [
  ['Client', 'React 19, TypeScript, Vite, React Router, TanStack Query, axios'],
  ['API', 'Go with chi and GORM, REST and JSON, JWT sign-in'],
  ['Data', 'PostgreSQL; covers, guide images and game files in MinIO'],
  ['Payments', 'Stripe Checkout and Refunds; an order is paid only after a signed webhook'],
  ['AI', 'Jev by TypeSafe AI checks reviews for abuse and sentiment and classifies refund requests'],
]

export default function About() {
  return (
    <Page className="max-w-4xl">
      <h1 className="mb-8 text-[clamp(2.5rem,6vw,4.5rem)] leading-[1] font-bold">About OGS</h1>
      <div className="flex max-w-[65ch] flex-col gap-5 text-lg leading-relaxed text-ink-2">
        <p>
          The Online Game Store sells PC games from independent publishers. Customers buy games, download them from a
          personal library, keep a receipt for every payment and refund, and write reviews and player guides for the
          games they own.
        </p>
        <p>
          Administrators manage the catalog, users, orders and refunds, and watch the review moderation and refund
          queues live on a dashboard.
        </p>
      </div>

      <h2 className="mt-16 mb-6 text-2xl font-semibold">How it is built</h2>
      <dl className="divide-y divide-line border-y border-line">
        {facts.map(([term, value]) => (
          <div key={term} className="grid gap-1 py-4 sm:grid-cols-[10rem_1fr]">
            <dt className="text-sm text-ink-3">{term}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>

      <h2 className="mt-16 mb-6 text-2xl font-semibold">Authors</h2>
      <ul className="flex flex-col gap-2 text-lg">
        <li>Hristiyan Bengyuzov</li>
        <li>Haralampy Slavkov</li>
      </ul>
    </Page>
  )
}

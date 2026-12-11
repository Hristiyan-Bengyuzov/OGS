import { ArrowLeft, Printer } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { Button } from '@/components/Button'
import { Page } from '@/components/Layout'
import { ErrorState, Skeleton } from '@/components/States'
import { money as price } from '@/lib/format'
import { useReceipt } from '@/queries/commerce'

const issued = new Intl.DateTimeFormat(undefined, { dateStyle: 'long', timeStyle: 'short' })

export default function Receipt() {
  const receipt = useReceipt(Number(useParams().receiptId))

  if (receipt.isError)
    return (
      <Page narrow>
        <ErrorState error={receipt.error} retry={() => receipt.refetch()} />
      </Page>
    )
  if (!receipt.data)
    return (
      <Page narrow>
        <Skeleton className="h-[32rem]" />
      </Page>
    )

  const r = receipt.data
  const refund = r.kind === 'refund'
  const sign = (n: number) => (refund ? -n : n)
  const money = (n: number, currency: string) => price(n, currency, false)
  const card = r.cardBrand && r.cardLast4 ? `${r.cardBrand[0].toUpperCase()}${r.cardBrand.slice(1)} ending ${r.cardLast4}` : r.paymentMethod === 'free' ? 'No payment needed' : r.paymentMethod

  return (
    <Page narrow>
      <div className="mb-6 flex items-center justify-between gap-4 print:hidden">
        <Link to="/receipts" className="inline-flex items-center gap-1.5 text-sm text-ink-2 hover:text-ink">
          <ArrowLeft className="size-4" /> Receipts
        </Link>
        <Button variant="secondary" size="sm" onClick={() => window.print()}>
          <Printer className="size-3.5" /> Print
        </Button>
      </div>

      <article className="rounded-[var(--radius-card)] border border-line bg-raised p-6 sm:p-10 print:border-0 print:p-0">
        <header className="flex flex-wrap items-start justify-between gap-6 border-b border-line pb-6">
          <div>
            <p className="text-sm text-ink-3">{refund ? 'Refund receipt' : 'Receipt'}</p>
            <h1 className="tabular text-3xl font-bold">{r.number}</h1>
            <p className="mt-1 text-sm text-ink-2">Issued {issued.format(new Date(r.issuedAt))}</p>
          </div>
          <div className="text-sm sm:text-right">
            <p className="font-display text-lg font-bold">OGS</p>
            <p className="text-ink-3">Online Game Store</p>
          </div>
        </header>

        <dl className="grid gap-4 border-b border-line py-6 text-sm sm:grid-cols-3">
          <div>
            <dt className="text-ink-3">Billed to</dt>
            <dd className="mt-1">
              {r.billingName}
              <br />
              <span className="break-all text-ink-2">{r.billingEmail}</span>
              {r.billingCountry && <span className="block text-ink-2">{r.billingCountry}</span>}
            </dd>
          </div>
          <div>
            <dt className="text-ink-3">{refund ? 'Returned to' : 'Paid with'}</dt>
            <dd className="mt-1">{card}</dd>
          </div>
          <div>
            <dt className="text-ink-3">Order</dt>
            <dd className="tabular mt-1">{r.orderId}</dd>
          </div>
        </dl>

        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-ink-3">
              <th className="py-3 font-normal">Game</th>
              <th className="py-3 text-right font-normal">Amount</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line border-y border-line">
            {r.items.map((item) => (
              <tr key={item.orderItemId}>
                <td className="py-3">
                  <span className="font-medium">{item.gameTitle}</span>
                  <span className="block text-ink-3">{item.publisherName}</span>
                </td>
                <td className="tabular py-3 text-right">{money(sign(item.amount), r.currency)}</td>
              </tr>
            ))}
          </tbody>
        </table>

        <dl className="tabular ml-auto mt-4 flex max-w-64 flex-col gap-2 text-sm">
          <div className="flex justify-between gap-6 text-ink-2">
            <dt>Subtotal</dt>
            <dd>{money(sign(r.subtotal), r.currency)}</dd>
          </div>
          <div className="flex justify-between gap-6 text-ink-2">
            <dt>VAT {(r.taxRate / 100).toLocaleString()}%</dt>
            <dd>{money(sign(r.taxAmount), r.currency)}</dd>
          </div>
          <div className="flex justify-between gap-6 border-t border-line pt-2 text-base font-semibold">
            <dt>{refund ? 'Refunded' : 'Total'}</dt>
            <dd>{money(sign(r.total), r.currency)}</dd>
          </div>
        </dl>
      </article>
    </Page>
  )
}

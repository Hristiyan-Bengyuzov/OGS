import { useQueryClient } from '@tanstack/react-query'
import { ArrowRight, CircleCheck, Lock, X } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { Button, ButtonLink } from '@/components/Button'
import { Cover } from '@/components/Cover'
import { Page } from '@/components/Layout'
import { EmptyState, ErrorState } from '@/components/States'
import { useAuth } from '@/lib/auth'
import { useCart } from '@/lib/cart'
import { money, plural } from '@/lib/format'
import { useCheckout } from '@/queries/account'
import { useOrders } from '@/queries/commerce'

export default function Checkout() {
  const [search] = useSearchParams()
  if (search.get('session_id')) return <Paid />
  return <Cart cancelled={search.get('cancelled') === 'true'} />
}

function Cart({ cancelled }: { cancelled: boolean }) {
  const cart = useCart()
  const { user, isAdmin } = useAuth()
  const checkout = useCheckout()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const currencies = new Set(cart.items.map((i) => i.currency))
  const mixed = currencies.size > 1
  const total = cart.items.reduce((sum, i) => sum + i.price, 0)
  const currency = cart.items[0]?.currency ?? 'USD'

  const pay = () => {
    if (!user) return navigate('/login', { state: { from: '/checkout' } })
    checkout.mutate(
      cart.items.map((i) => i.id),
      {
        onSuccess: async ({ checkoutUrl }) => {
          // A free order is paid at once and has no Stripe page.
          if (!checkoutUrl) {
            cart.clear()
            await queryClient.invalidateQueries({ queryKey: ['library'] })
            return navigate('/library')
          }
          window.location.assign(checkoutUrl)
        },
      },
    )
  }

  return (
    <Page>
      <h1 className="mb-8 text-4xl font-bold sm:text-5xl">Cart</h1>

      {cancelled && (
        <p role="status" className="mb-6 max-w-3xl rounded-[var(--radius-card)] border border-line bg-raised px-4 py-3 text-ink-2">
          Payment cancelled. Nothing was charged and your cart is as you left it.
        </p>
      )}

      {cart.items.length === 0 ? (
        <div className="max-w-3xl">
          <EmptyState title="Your cart is empty.">
            <Link to="/games" className="underline underline-offset-4 hover:text-ink">
              Browse games
            </Link>{' '}
            and add the ones you want to buy together.
          </EmptyState>
        </div>
      ) : (
        <div className="grid gap-10 lg:grid-cols-[minmax(0,1fr)_22rem]">
          <ul className="flex flex-col divide-y divide-line border-y border-line">
            {cart.items.map((item) => (
              <li key={item.id} className="flex items-center gap-4 py-4">
                <Link to={`/games/${item.id}`} className="w-32 shrink-0 sm:w-40">
                  <Cover src={item.coverUrl} title={item.title} className="rounded-[var(--radius-control)] ring-1 ring-line" />
                </Link>
                <div className="flex min-w-0 flex-1 flex-col gap-1 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
                  <Link to={`/games/${item.id}`} className="truncate font-medium hover:underline">
                    {item.title}
                  </Link>
                  <span className="tabular text-ink-2">{money(item.price, item.currency)}</span>
                </div>
                <button
                  onClick={() => cart.remove(item.id)}
                  className="press flex size-9 shrink-0 items-center justify-center rounded-full text-ink-3 hover:bg-raised-2 hover:text-ink"
                  aria-label={`Remove ${item.title}`}
                >
                  <X className="size-4" />
                </button>
              </li>
            ))}
          </ul>

          <aside className="flex flex-col gap-4 self-start rounded-[var(--radius-card)] border border-line bg-raised p-5 lg:sticky lg:top-24">
            <div className="flex items-baseline justify-between">
              <span className="text-ink-2">{plural(cart.items.length, 'game')}</span>
              {!mixed && <span className="tabular font-display text-3xl font-semibold">{money(total, currency)}</span>}
            </div>
            {mixed ? (
              <p className="text-sm text-danger">
                These games are priced in different currencies, so they cannot be paid together. Remove the ones in{' '}
                {[...currencies].slice(1).join(', ')} and buy them separately.
              </p>
            ) : isAdmin ? (
              <p className="text-sm text-ink-2">Administrator accounts cannot buy games.</p>
            ) : (
              <Button size="lg" onClick={pay} loading={checkout.isPending}>
                {user ? 'Pay with Stripe' : 'Log in to pay'} <ArrowRight className="size-4" />
              </Button>
            )}
            {checkout.isError && <ErrorState error={checkout.error} />}
            <p className="flex gap-2 text-sm text-ink-3">
              <Lock className="mt-0.5 size-3.5 shrink-0" />
              Card details are entered on Stripe and never reach OGS. Refundable within 14 days.
            </p>
          </aside>
        </div>
      )}
    </Page>
  )
}

// Stripe sends the customer back here; the order turns paid when its webhook arrives.
function Paid() {
  const cart = useCart()
  const queryClient = useQueryClient()
  const latest = useOrders({ orderBy: 'createdAt', order: 'desc', limit: 1 }, { poll: true })
  const order = latest.data?.items[0]
  const cleared = useRef(false)

  useEffect(() => {
    if (cleared.current) return
    cleared.current = true
    cart.clear()
  }, [cart])

  useEffect(() => {
    if (order?.status === 'paid') void queryClient.invalidateQueries({ queryKey: ['library'] })
  }, [order?.status, queryClient])

  const paid = order?.status === 'paid'
  const receiptId = paid ? order.receiptIds[0] : undefined
  return (
    <Page narrow>
      <div className="flex animate-enter flex-col items-start gap-5">
        <CircleCheck className="size-8 text-tone-ink" aria-hidden />
        <h1 className="text-4xl font-bold sm:text-5xl">{paid ? 'Thanks, the games are yours.' : 'Payment received.'}</h1>
        <p className="text-lg text-ink-2" aria-live="polite">
          {paid && order
            ? `${plural(order.items.length, 'game')} added to your library, and your receipt is ready.`
            : 'Stripe is confirming the payment. Your games appear in the library as soon as it does, usually within a few seconds.'}
        </p>
        <div className="flex flex-wrap gap-3">
          <ButtonLink to="/library" size="lg">
            Go to library <ArrowRight className="size-4" />
          </ButtonLink>
          {receiptId && (
            <ButtonLink to={`/receipts/${receiptId}`} size="lg" variant="secondary">
              View receipt
            </ButtonLink>
          )}
          <ButtonLink to="/orders" size="lg" variant="secondary">
            View orders
          </ButtonLink>
        </div>
      </div>
    </Page>
  )
}

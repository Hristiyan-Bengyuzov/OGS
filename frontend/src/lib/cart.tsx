import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import type { Game, ID } from '@/api/types'

// The cart is client-side only: the server sees it once, as POST /orders at checkout.
export interface CartItem {
  id: ID
  title: string
  price: number
  currency: string
  coverUrl: string
}

interface Cart {
  items: CartItem[]
  has: (id: ID) => boolean
  add: (game: Game) => void
  remove: (id: ID) => void
  clear: () => void
}

const KEY = 'ogs.cart'
const CartContext = createContext<Cart | null>(null)

function load(): CartItem[] {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? '[]') as CartItem[]
  } catch {
    return []
  }
}

export function CartProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<CartItem[]>(load)

  useEffect(() => {
    localStorage.setItem(KEY, JSON.stringify(items))
  }, [items])

  const value: Cart = {
    items,
    has: (id) => items.some((i) => i.id === id),
    add: (game) =>
      setItems((prev) =>
        prev.some((i) => i.id === game.id)
          ? prev
          : [...prev, { id: game.id, title: game.title, price: game.price, currency: game.currency, coverUrl: game.coverUrl }],
      ),
    remove: (id) => setItems((prev) => prev.filter((i) => i.id !== id)),
    clear: () => setItems([]),
  }

  return <CartContext value={value}>{children}</CartContext>
}

export function useCart() {
  const cart = useContext(CartContext)
  if (!cart) throw new Error('useCart must be used inside CartProvider')
  return cart
}

import { createBrowserRouter } from 'react-router'
import { Layout } from '@/components/Layout'
import { RequireAuth } from '@/components/RequireAuth'
import About from '@/pages/About'
import Checkout from '@/pages/Checkout'
import GameDetails from '@/pages/GameDetails'
import GameGuides from '@/pages/GameGuides'
import Games from '@/pages/Games'
import Home from '@/pages/Home'
import Library from '@/pages/Library'
import Login from '@/pages/Login'
import NotFound from '@/pages/NotFound'
import Orders from '@/pages/Orders'
import Personal from '@/pages/Personal'
import PublisherDetails from '@/pages/PublisherDetails'
import Publishers from '@/pages/Publishers'
import Receipt from '@/pages/Receipt'
import Receipts from '@/pages/Receipts'
import Register from '@/pages/Register'

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      { index: true, element: <Home /> },
      { path: 'games', element: <Games /> },
      { path: 'games/:gameId', element: <GameDetails /> },
      { path: 'games/:gameId/guides', element: <GameGuides /> },
      // Loaded on demand: only this page needs the Markdown renderer.
      { path: 'guides/:guideId', HydrateFallback: () => null, lazy: async () => ({ Component: (await import('@/pages/Guide')).default }) },
      { path: 'publishers', element: <Publishers /> },
      { path: 'publishers/:publisherId', element: <PublisherDetails /> },
      { path: 'about', element: <About /> },
      { path: 'login', element: <Login /> },
      { path: 'register', element: <Register /> },
      { path: 'checkout', element: <Checkout /> },
      {
        element: <RequireAuth />,
        children: [
          { path: 'personal', element: <Personal /> },
          { path: 'orders', element: <Orders /> },
          { path: 'receipts', element: <Receipts /> },
          { path: 'receipts/:receiptId', element: <Receipt /> },
        ],
      },
      { element: <RequireAuth role="customer" />, children: [{ path: 'library', element: <Library /> }] },
      { path: '*', element: <NotFound /> },
    ],
  },
])

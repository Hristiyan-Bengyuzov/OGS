import { createBrowserRouter, Navigate } from 'react-router'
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
import NewGuide from '@/pages/NewGuide'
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
      // Loaded on demand: only the pages of a guide need the Markdown renderer.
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
          { path: 'guides/:guideId/edit', HydrateFallback: () => null, lazy: async () => ({ Component: (await import('@/pages/Guide')).EditGuide }) },
          { path: 'personal', element: <Personal /> },
          { path: 'orders', element: <Orders /> },
          { path: 'receipts', element: <Receipts /> },
          { path: 'receipts/:receiptId', element: <Receipt /> },
        ],
      },
      {
        element: <RequireAuth role="customer" />,
        children: [
          { path: 'library', element: <Library /> },
          { path: 'games/:gameId/guides/new', element: <NewGuide /> },
        ],
      },
      // Loaded on demand, so customers never download the admin pages.
      {
        path: 'admin',
        element: <RequireAuth role="administrator" />,
        HydrateFallback: () => null,
        children: [
          {
            lazy: async () => ({ Component: (await import('@/pages/admin/AdminLayout')).default }),
            children: [
              { index: true, element: <Navigate to="/admin/dashboard" replace /> },
              { path: 'dashboard', lazy: async () => ({ Component: (await import('@/pages/admin/Dashboard')).default }) },
              { path: 'catalog', lazy: async () => ({ Component: (await import('@/pages/admin/Catalog')).default }) },
              { path: 'moderation', lazy: async () => ({ Component: (await import('@/pages/admin/Moderation')).default }) },
              { path: 'refunds', lazy: async () => ({ Component: (await import('@/pages/admin/Refunds')).default }) },
              { path: 'users', lazy: async () => ({ Component: (await import('@/pages/admin/Users')).default }) },
            ],
          },
        ],
      },
      { path: '*', element: <NotFound /> },
    ],
  },
])

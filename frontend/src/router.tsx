import { createBrowserRouter } from 'react-router'
import { Layout } from '@/components/Layout'
import About from '@/pages/About'
import GameDetails from '@/pages/GameDetails'
import Games from '@/pages/Games'
import Home from '@/pages/Home'
import NotFound from '@/pages/NotFound'
import PublisherDetails from '@/pages/PublisherDetails'
import Publishers from '@/pages/Publishers'

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      { index: true, element: <Home /> },
      { path: 'games', element: <Games /> },
      { path: 'games/:gameId', element: <GameDetails /> },
      { path: 'publishers', element: <Publishers /> },
      { path: 'publishers/:publisherId', element: <PublisherDetails /> },
      { path: 'about', element: <About /> },
      { path: '*', element: <NotFound /> },
    ],
  },
])

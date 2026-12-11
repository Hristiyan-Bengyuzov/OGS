import { createBrowserRouter } from 'react-router'
import { Layout } from '@/components/Layout'
import { RequireAuth } from '@/components/RequireAuth'
import About from '@/pages/About'
import GameDetails from '@/pages/GameDetails'
import Games from '@/pages/Games'
import Home from '@/pages/Home'
import Login from '@/pages/Login'
import NotFound from '@/pages/NotFound'
import Personal from '@/pages/Personal'
import PublisherDetails from '@/pages/PublisherDetails'
import Publishers from '@/pages/Publishers'
import Register from '@/pages/Register'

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
      { path: 'login', element: <Login /> },
      { path: 'register', element: <Register /> },
      { element: <RequireAuth />, children: [{ path: 'personal', element: <Personal /> }] },
      { path: '*', element: <NotFound /> },
    ],
  },
])

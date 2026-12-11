import { createBrowserRouter } from 'react-router'
import { Layout } from '@/components/Layout'
import NotFound from '@/pages/NotFound'

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [{ path: '*', element: <NotFound /> }],
  },
])

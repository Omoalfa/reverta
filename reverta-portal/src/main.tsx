import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Navigate, RouterProvider, createBrowserRouter } from 'react-router'

import './index.css'
import { LoginPage } from './features/auth/LoginPage'
import { SignupPage } from './features/auth/SignupPage'
import { RequireAuth, RequireGuest, RequireRole, RoleHome } from './features/auth/guards'
import { NotificationsPage } from './features/notifications/NotificationsPage'
import { MyPropertiesPage } from './features/properties/MyPropertiesPage'
import { PortalShell } from './layouts/PortalShell'

const queryClient = new QueryClient()

// Each route's handle.title feeds the top bar and the browser tab.
const router = createBrowserRouter([
  {
    element: <RequireGuest />,
    children: [
      { path: '/login', element: <LoginPage /> },
      { path: '/signup', element: <SignupPage /> },
    ],
  },
  {
    element: <RequireAuth />,
    children: [
      { path: '/', element: <RoleHome /> },
      {
        element: <PortalShell />,
        children: [
          { path: '/notifications', element: <NotificationsPage />, handle: { title: 'Notifications' } },
          {
            path: '/owner',
            element: <RequireRole role="landowner" />,
            children: [
              { index: true, element: <Navigate to="/owner/properties" replace /> },
              { path: 'properties', element: <MyPropertiesPage />, handle: { title: 'My properties' } },
              // The listing detail page comes next; until then a notification's link lands on the list.
              { path: 'properties/:id', element: <Navigate to="/owner/properties" replace /> },
            ],
          },
        ],
      },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
])

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
)

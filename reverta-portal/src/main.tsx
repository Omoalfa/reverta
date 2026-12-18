import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Navigate, RouterProvider, createBrowserRouter, type Location } from 'react-router'

import './index.css'
import { ApiError } from './api/client'
import { LoginPage } from './features/auth/LoginPage'
import { SignupPage } from './features/auth/SignupPage'
import { RequireAuth, RequireGuest, RequireRole, RoleHome } from './features/auth/guards'
import { AgreementPage } from './features/deals/AgreementPage'
import { DocumentPage } from './features/deals/DocumentPage'
import { EditAgreementPage } from './features/deals/EditAgreementPage'
import { PaymentPage } from './features/deals/PaymentPage'
import { NotificationsPage } from './features/notifications/NotificationsPage'
import { BrowsePage } from './features/properties/browse/BrowsePage'
import { ListingPage } from './features/properties/browse/ListingPage'
import { EditPropertyPage, NewPropertyPage } from './features/properties/form/PropertyFormPage'
import { MyPropertiesPage } from './features/properties/MyPropertiesPage'
import { OwnerPropertyPage } from './features/properties/OwnerPropertyPage'
import { ComparePage } from './features/proposals/ComparePage'
import { MyProposalPage } from './features/proposals/MyProposalPage'
import { MyProposalsPage } from './features/proposals/MyProposalsPage'
import { ProposePage } from './features/proposals/ProposePage'
import { ReceivedProposalPage } from './features/proposals/ReceivedProposalPage'
import { RevisePage } from './features/proposals/RevisePage'
import { OwnerUnitsPage } from './features/units/OwnerUnitsPage'
import { UnitPage } from './features/units/UnitPage'
import { WalletPage } from './features/wallet/WalletPage'
import { PortalShell } from './layouts/PortalShell'

// Retry a dropped connection or a server fault, but not an answer: a 404 stays a 404.
const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: (failures, error) => failures < 2 && !(error instanceof ApiError && error.status < 500) },
  },
})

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
          { path: '/deals/:id', element: <AgreementPage />, handle: { title: 'Agreement' } },
          { path: '/deals/:id/payment', element: <PaymentPage />, handle: { title: 'Payment' } },
          { path: '/wallet', element: <WalletPage />, handle: { title: 'Wallet' } },
          { path: '/deals/:id/document', element: <DocumentPage />, handle: { title: 'Full agreement' } },
          { path: '/deals/:id/owner-units', element: <OwnerUnitsPage />, handle: { title: 'Choose units' } },
          { path: '/deals/:id/units/:unitId', element: <UnitPage />, handle: { title: 'Unit' } },
          { path: '/deals/:id/edit', element: <EditAgreementPage />, handle: { title: 'Edit agreement' } },
          {
            path: '/owner',
            element: <RequireRole role="landowner" />,
            children: [
              { index: true, element: <Navigate to="/owner/properties" replace /> },
              { path: 'properties', element: <MyPropertiesPage />, handle: { title: 'My properties' } },
              { path: 'properties/new', element: <NewPropertyPage />, handle: { title: 'List a property' } },
              {
                path: 'properties/:id/edit',
                element: <EditPropertyPage />,
                // A listing saved moments ago is still being listed: its photos and documents come next.
                handle: { title: (location: Location) => (location.state?.created ? 'List a property' : 'Edit listing') },
              },
              { path: 'properties/:id', element: <OwnerPropertyPage />, handle: { title: 'Property' } },
              { path: 'properties/:id/proposals', element: <ComparePage />, handle: { title: 'Proposals' } },
              { path: 'properties/:id/proposals/:proposalId', element: <ReceivedProposalPage />, handle: { title: 'Proposal' } },
            ],
          },
          {
            path: '/dev',
            element: <RequireRole role="developer" />,
            children: [
              { index: true, element: <Navigate to="/dev/properties" replace /> },
              { path: 'properties', element: <BrowsePage />, handle: { title: 'Browse properties' } },
              { path: 'properties/:id', element: <ListingPage />, handle: { title: 'Property' } },
              { path: 'properties/:id/propose', element: <ProposePage />, handle: { title: 'Submit a proposal' } },
              { path: 'proposals', element: <MyProposalsPage />, handle: { title: 'My proposals' } },
              { path: 'proposals/:id', element: <MyProposalPage />, handle: { title: 'Proposal' } },
              { path: 'proposals/:id/revise', element: <RevisePage />, handle: { title: 'Revise proposal' } },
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

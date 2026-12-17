import { Bell, Building2, FileText, Search, Wallet, type LucideIcon } from 'lucide-react'

import type { Role } from '../api/types'

// `short` is the label in the phone's tab bar, where a long one doesn't fit.
export type NavItem = { label: string; short?: string; to: string; icon: LucideIcon }

// Each role's navigation, in the PDD's order. Sections join as they're built: dashboards and
// deals come with their phases.
export const navigation: Record<Role, NavItem[]> = {
  landowner: [
    { label: 'My properties', short: 'Properties', to: '/owner/properties', icon: Building2 },
    { label: 'Wallet', to: '/wallet', icon: Wallet },
    { label: 'Notifications', to: '/notifications', icon: Bell },
  ],
  developer: [
    { label: 'Browse properties', short: 'Browse', to: '/dev/properties', icon: Search },
    { label: 'My proposals', short: 'Proposals', to: '/dev/proposals', icon: FileText },
    { label: 'Wallet', to: '/wallet', icon: Wallet },
    { label: 'Notifications', to: '/notifications', icon: Bell },
  ],
}

export const homeFor: Record<Role, string> = {
  landowner: '/owner/properties',
  developer: '/dev/properties',
}

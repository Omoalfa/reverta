import { Bell, Building2, Search, type LucideIcon } from 'lucide-react'

import type { Role } from '../api/types'

export type NavItem = { label: string; to: string; icon: LucideIcon }

// Each role's navigation, in the PDD's order. Sections join as they're built: dashboards, deals and
// proposals come with their phases.
export const navigation: Record<Role, NavItem[]> = {
  landowner: [
    { label: 'My properties', to: '/owner/properties', icon: Building2 },
    { label: 'Notifications', to: '/notifications', icon: Bell },
  ],
  developer: [
    { label: 'Browse properties', to: '/dev/properties', icon: Search },
    { label: 'Notifications', to: '/notifications', icon: Bell },
  ],
}

export const homeFor: Record<Role, string> = {
  landowner: '/owner/properties',
  developer: '/dev/properties',
}

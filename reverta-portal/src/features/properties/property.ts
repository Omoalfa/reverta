import type { Property } from '../../api/types'

// Developers can act on a listing only while its title is verified and no deal has started.
export function isOpenToDevelopers(property: Property) {
  return property.title_status === 'verified' && property.status === 'listed'
}

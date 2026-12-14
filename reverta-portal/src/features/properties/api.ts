import { useQuery } from '@tanstack/react-query'

import { api } from '../../api/client'
import type { Page, Property } from '../../api/types'

export function useMyProperties(page: number) {
  return useQuery({
    queryKey: ['properties', 'mine', page],
    queryFn: () => api<Page<Property>>(`/properties?page=${page}`),
    placeholderData: (previous) => previous,
  })
}

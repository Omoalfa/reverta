import { useQuery } from '@tanstack/react-query'

import { api } from '../../api/client'
import type { Wallet } from '../../api/types'

export function useWallet(page: number) {
  return useQuery({
    queryKey: ['wallet', page],
    queryFn: () => api<Wallet>(`/wallet?page=${page}`),
    placeholderData: (previous) => previous,
  })
}

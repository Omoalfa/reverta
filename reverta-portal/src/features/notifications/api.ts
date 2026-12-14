import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api } from '../../api/client'
import type { Notification, Page } from '../../api/types'

export function useUnreadCount() {
  return useQuery({
    queryKey: ['notifications', 'unread'],
    queryFn: () => api<{ unread: number }>('/notifications/unread'),
    select: (body) => body.unread,
    // The bell stays current without a socket: poll while the tab is open.
    refetchInterval: 30_000,
  })
}

export function useNotifications(page: number) {
  return useQuery({
    queryKey: ['notifications', 'list', page],
    queryFn: () => api<Page<Notification>>(`/notifications?page=${page}`),
    placeholderData: (previous) => previous,
  })
}

export function useMarkRead() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api<Notification>(`/notifications/${id}`, { method: 'PATCH' }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['notifications'] }),
  })
}

export function useMarkAllRead() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>('/notifications/unread', { method: 'DELETE' }),
    // Marking read is safe to show at once; the server catches up behind it.
    onMutate: () => {
      queryClient.setQueryData(['notifications', 'unread'], { unread: 0 })
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['notifications'] }),
  })
}

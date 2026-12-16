import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api, upload } from '../../api/client'
import type { Page, Property } from '../../api/types'

export type PropertyInput = Pick<
  Property,
  | 'title'
  | 'state'
  | 'city'
  | 'area'
  | 'address'
  | 'plot_size_sqm'
  | 'intended_use'
  | 'site_condition'
  | 'development_type'
  | 'existing_structure'
  | 'description'
  | 'desired_terms'
>

export function useMyProperties(page: number) {
  return useQuery({
    queryKey: ['properties', 'mine', page],
    queryFn: () => api<Page<Property>>(`/properties?page=${page}`),
    placeholderData: (previous) => previous,
  })
}

// The listings open to developers. `query` is the filter query string, so each set of filters caches apart.
export function useBrowseProperties(query: string) {
  return useQuery({
    queryKey: ['properties', 'browse', query],
    queryFn: () => api<Page<Property>>(`/properties?${query}`),
    placeholderData: (previous) => previous,
  })
}

export function useProperty(id: number) {
  return useQuery({
    queryKey: ['properties', id],
    queryFn: () => api<Property>(`/properties/${id}`),
    // Document links are signed for 15 minutes; refetch well before they lapse.
    refetchInterval: 10 * 60_000,
  })
}

// Every write answers with the fresh property, so it goes straight into the cache and the list refetches.
// It's merged because a write's answer leaves out the proposal count.
function useStore() {
  const queryClient = useQueryClient()

  return (property: Property) => {
    queryClient.setQueryData<Property>(['properties', property.id], (old) => ({ ...old, ...property }))
    queryClient.invalidateQueries({ queryKey: ['properties', 'mine'] })
  }
}

export function useSaveProperty(id?: number) {
  const store = useStore()

  return useMutation({
    mutationFn: (input: PropertyInput) =>
      id
        ? api<Property>(`/properties/${id}`, { method: 'PATCH', body: input })
        : api<Property>('/properties', { method: 'POST', body: input }),
    onSuccess: store,
  })
}

export function useUploadFile(id: number, kind: 'photos' | 'documents') {
  const store = useStore()

  return useMutation({
    mutationFn: ({ file, type, onProgress }: { file: File; type?: string; onProgress?: (fraction: number) => void }) => {
      const form = new FormData()
      form.append(kind === 'photos' ? 'photo' : 'document', file)
      if (type) form.append('type', type)
      return upload<Property>(`/properties/${id}/${kind}`, form, onProgress)
    },
    onSuccess: store,
  })
}

export function useRemoveFile(id: number, kind: 'photos' | 'documents') {
  const store = useStore()

  return useMutation({
    mutationFn: (key: string) => api<Property>(`/properties/${id}/${kind}/${key}`, { method: 'DELETE' }),
    onSuccess: store,
  })
}

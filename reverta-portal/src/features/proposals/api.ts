import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { ApiError, ValidationError, api } from '../../api/client'
import type { Page, Proposal, ProposalTerms } from '../../api/types'

export function useMyProposals(page: number) {
  return useQuery({
    queryKey: ['proposals', 'mine', page],
    queryFn: () => api<Page<Proposal>>(`/proposals?page=${page}`),
    placeholderData: (previous) => previous,
  })
}

export function useProposal(id: number) {
  return useQuery({ queryKey: ['proposals', id], queryFn: () => api<Proposal>(`/proposals/${id}`) })
}

// Every open proposal on the owner's property, oldest first.
export function usePropertyProposals(propertyId: number) {
  return useQuery({
    queryKey: ['proposals', 'property', propertyId],
    queryFn: async () => (await api<{ data: Proposal[] }>(`/properties/${propertyId}/proposals`)).data,
  })
}

// A proposal also shows on its listing, so both reload after a write. They reload after a refusal too: it means
// the listing closed or the proposal moved on in the meantime, and the fresh copy shows which.
function useRefresh() {
  const queryClient = useQueryClient()
  const refresh = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: ['proposals'] }),
      queryClient.invalidateQueries({ queryKey: ['properties'] }),
    ])

  return {
    onSuccess: refresh,
    onError: (error: Error) => {
      if (error instanceof ApiError && !(error instanceof ValidationError)) refresh()
    },
  }
}

export function useSubmitProposal(propertyId: number) {
  return useMutation({
    mutationFn: (terms: ProposalTerms) => api<Proposal>(`/properties/${propertyId}/proposals`, { method: 'POST', body: terms }),
    ...useRefresh(),
  })
}

// `version` is the one being edited. The server refuses if a newer one exists.
export function useReviseProposal(id: number, version: number) {
  return useMutation({
    mutationFn: (terms: ProposalTerms) => api<Proposal>(`/proposals/${id}`, { method: 'PUT', body: { ...terms, version } }),
    ...useRefresh(),
  })
}

// The owner's answers. Each names the version they read, so none can land on terms they haven't seen.
export function useRequestChanges(id: number) {
  return useMutation({
    mutationFn: (input: { version: number; note: string }) =>
      api<Proposal>(`/proposals/${id}/change-requests`, { method: 'POST', body: input }),
    ...useRefresh(),
  })
}

export function useAcceptProposal(id: number) {
  return useMutation({
    mutationFn: (version: number) => api<Proposal>(`/proposals/${id}/acceptance`, { method: 'POST', body: { version } }),
    ...useRefresh(),
  })
}

export function useRejectProposal(id: number) {
  return useMutation({
    mutationFn: ({ version, note }: { version: number; note: string }) =>
      api<Proposal>(`/proposals/${id}/rejection`, { method: 'POST', body: { version, reason: note } }),
    ...useRefresh(),
  })
}

export function useWithdrawProposal(id: number) {
  return useMutation({
    mutationFn: () => api<Proposal>(`/proposals/${id}/withdrawal`, { method: 'POST' }),
    ...useRefresh(),
  })
}

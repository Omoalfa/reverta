import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { ApiError, ValidationError, api } from '../../api/client'
import type { Agreement, AgreementDocument, AgreementTerms, Deal } from '../../api/types'

export function useDeal(id: number) {
  return useQuery({ queryKey: ['deals', id], queryFn: () => api<Deal>(`/deals/${id}`) })
}

// The whole agreement in words. Keyed by version, so a new one is never shown with the old text.
export function useAgreementDocument(dealId: number, version: number) {
  return useQuery({
    queryKey: ['deals', dealId, 'document', version],
    queryFn: () => api<AgreementDocument>(`/deals/${dealId}/agreement/document`),
  })
}

// A deal shows on its property and its proposal too, so all three reload after a write. They reload after a
// refusal as well: it means the other side got there first, and the fresh copy shows what they did.
function useRefresh() {
  const queryClient = useQueryClient()
  const refresh = () => Promise.all(['deals', 'proposals', 'properties'].map((key) => queryClient.invalidateQueries({ queryKey: [key] })))

  return {
    onSuccess: refresh,
    onError: (error: Error) => {
      if (error instanceof ApiError && !(error instanceof ValidationError)) refresh()
    },
  }
}

// `version` is the one being edited. The server refuses if a newer one exists.
export function useReviseAgreement(dealId: number, version: number) {
  return useMutation({
    mutationFn: (input: AgreementTerms & { note: string }) =>
      api<Agreement>(`/deals/${dealId}/agreement`, { method: 'PUT', body: { ...input, version } }),
    ...useRefresh(),
  })
}

export function useApproveAgreement(dealId: number) {
  return useMutation({
    mutationFn: (version: number) => api<Agreement>(`/deals/${dealId}/agreement/approval`, { method: 'POST', body: { version } }),
    ...useRefresh(),
  })
}

export function useEndTalks(dealId: number) {
  return useMutation({
    mutationFn: ({ note }: { version: number; note: string }) =>
      api<Deal>(`/deals/${dealId}/cancellation`, { method: 'POST', body: { reason: note } }),
    ...useRefresh(),
  })
}

import { useEffect } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { ApiError, ValidationError, api, upload } from '../../api/client'
import type { Agreement, AgreementDocument, AgreementTerms, Deal, Payment } from '../../api/types'

export function useDeal(id: number) {
  return useQuery({
    queryKey: ['deals', id],
    queryFn: () => api<Deal>(`/deals/${id}`),
    // Links to the signed copy work for 15 minutes; refetch well before they lapse.
    refetchInterval: 10 * 60_000,
  })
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
export function useRefresh() {
  const queryClient = useQueryClient()
  const refresh = () => Promise.all(['deals', 'proposals', 'properties', 'units'].map((key) => queryClient.invalidateQueries({ queryKey: [key] })))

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

export function useUploadSignedCopy(dealId: number) {
  return useMutation({
    mutationFn: ({ file, onProgress }: { file: File; onProgress: (fraction: number) => void }) => {
      const form = new FormData()
      form.append('document', file)
      return upload<Deal>(`/deals/${dealId}/signed-copies`, form, onProgress)
    },
    ...useRefresh(),
  })
}

export function useRemoveSignedCopy(dealId: number) {
  return useMutation({
    mutationFn: (key: string) => api<Deal>(`/deals/${dealId}/signed-copies/${key}`, { method: 'DELETE' }),
    ...useRefresh(),
  })
}

export function useConfirmOwnerSigning(dealId: number) {
  return useMutation({
    mutationFn: (version: number) => api<Deal>(`/deals/${dealId}/owner-signature`, { method: 'POST', body: { version } }),
    ...useRefresh(),
  })
}

export function useTakeBackSigning(dealId: number) {
  return useMutation({
    mutationFn: () => api<Deal>(`/deals/${dealId}/owner-signature`, { method: 'DELETE' }),
    ...useRefresh(),
  })
}

export function useReportSignedCopy(dealId: number) {
  return useMutation({
    mutationFn: ({ note }: { version: number; note: string }) =>
      api<Deal>(`/deals/${dealId}/signed-copy-report`, { method: 'POST', body: { problem: note } }),
    ...useRefresh(),
  })
}

// Binds the deal and releases the escrow. The server refuses if `release_kobo` isn't exactly what is held.
export function useConfirmDeveloperSigning(dealId: number) {
  return useMutation({
    mutationFn: (input: { version: number; release_kobo: number }) =>
      api<Deal>(`/deals/${dealId}/developer-signature`, { method: 'POST', body: input }),
    ...useRefresh(),
  })
}

export function useAddEvidence(milestoneId: number) {
  return useMutation({
    mutationFn: ({ file, onProgress }: { file: File; onProgress: (fraction: number) => void }) => {
      const form = new FormData()
      form.append('document', file)
      return upload<Deal>(`/milestones/${milestoneId}/evidence`, form, onProgress)
    },
    ...useRefresh(),
  })
}

export function useRemoveEvidence(milestoneId: number) {
  return useMutation({
    mutationFn: (key: string) => api<Deal>(`/milestones/${milestoneId}/evidence/${key}`, { method: 'DELETE' }),
    ...useRefresh(),
  })
}

// For the two that carry a note, `version` is the milestone the dialog opened on.
export function useSubmitMilestone() {
  return useMutation({
    mutationFn: ({ version, note }: { version: number; note: string }) =>
      api<Deal>(`/milestones/${version}/submission`, { method: 'POST', body: { note: note || null } }),
    ...useRefresh(),
  })
}

export function useReturnMilestone() {
  return useMutation({
    mutationFn: ({ version, note }: { version: number; note: string }) => api<Deal>(`/milestones/${version}/return`, { method: 'POST', body: { note } }),
    ...useRefresh(),
  })
}

export function useApproveMilestone() {
  return useMutation({
    mutationFn: (id: number) => api<Deal>(`/milestones/${id}/approval`, { method: 'POST' }),
    ...useRefresh(),
  })
}

// Opens the payment page in this tab. The provider sends the developer back to /deals/:id/payment.
export function usePayUpfront(dealId: number) {
  const { onError } = useRefresh()
  return useMutation({
    mutationFn: () => api<Payment>(`/deals/${dealId}/payments`, { method: 'POST' }),
    onSuccess: (payment) => window.location.assign(payment.checkout_url),
    onError,
  })
}

const CHECKS = 10

// Asks how the latest payment went, every 3 seconds until there's an answer or it has asked enough. `waiting` is true while it's asking.
export function usePaymentCheck(dealId: number) {
  const queryClient = useQueryClient()
  const check = useQuery({
    queryKey: ['payment', dealId],
    queryFn: () => api<Payment>(`/deals/${dealId}/payments`, { method: 'PATCH' }),
    refetchInterval: ({ state }) => (state.data?.status === 'pending' && state.dataUpdateCount < CHECKS ? 3000 : false),
    refetchOnWindowFocus: ({ state }) => state.data?.status === 'pending',
    gcTime: 0,
  })
  const status = check.data?.status
  useEffect(() => {
    if (status && status !== 'pending') queryClient.invalidateQueries({ queryKey: ['deals'] })
  }, [status, queryClient])

  const asked = queryClient.getQueryState(['payment', dealId])?.dataUpdateCount ?? 0

  return { ...check, waiting: asked < CHECKS }
}

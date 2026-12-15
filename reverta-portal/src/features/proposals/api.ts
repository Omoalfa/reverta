import { useMutation, useQueryClient } from '@tanstack/react-query'

import { ApiError, ValidationError, api } from '../../api/client'
import type { Proposal, ProposalTerms } from '../../api/types'

export function useSubmitProposal(propertyId: number) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (terms: ProposalTerms) =>
      api<Proposal>(`/properties/${propertyId}/proposals`, { method: 'POST', body: terms }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['properties'] }),
    // Refused for a reason outside the form: the listing closed, or a proposal already went in from another tab.
    // Reloading the listing shows which.
    onError: (error) => {
      if (error instanceof ApiError && !(error instanceof ValidationError)) {
        queryClient.invalidateQueries({ queryKey: ['properties', propertyId] })
      }
    },
  })
}

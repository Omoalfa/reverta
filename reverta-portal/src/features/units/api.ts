import { useMutation } from '@tanstack/react-query'

import { api, upload } from '../../api/client'
import type { Deal, RentCycle, Unit } from '../../api/types'
import { useRefresh } from '../deals/api'

export type UnitInput = {
  label: string
  description: string
  rent_kobo: number | null
  rent_cycle: RentCycle
  /** Null to have the building's. */
  facilities: string[] | null
}

export function useSaveUnit(unitId: number) {
  return useMutation({
    mutationFn: (input: UnitInput) => api<Unit>(`/units/${unitId}`, { method: 'PATCH', body: input }),
    ...useRefresh(),
  })
}

export function useAddUnitFile(unitId: number, kind: 'photo' | 'video') {
  return useMutation({
    mutationFn: ({ file, onProgress }: { file: File; onProgress: (fraction: number) => void }) => {
      const form = new FormData()
      form.append(kind, file)
      return upload<Unit>(`/units/${unitId}/${kind}s`, form, onProgress)
    },
    ...useRefresh(),
  })
}

export function useRemoveUnitFile(unitId: number, kind: 'photo' | 'video') {
  return useMutation({
    mutationFn: (key: string) => api<Unit>(`/units/${unitId}/${kind}s/${key}`, { method: 'DELETE' }),
    ...useRefresh(),
  })
}

export function useSaveFacilities(dealId: number) {
  return useMutation({
    mutationFn: (facilities: string[]) => api<Deal>(`/deals/${dealId}/facilities`, { method: 'PUT', body: { facilities } }),
    ...useRefresh(),
  })
}

export function useAssignOwnerUnits(dealId: number) {
  return useMutation({
    mutationFn: (unitIds: number[]) => api<Deal>(`/deals/${dealId}/owner-units`, { method: 'PUT', body: { unit_ids: unitIds } }),
    ...useRefresh(),
  })
}

export function useAcceptOwnerUnits(dealId: number) {
  return useMutation({
    mutationFn: () => api<Deal>(`/deals/${dealId}/owner-units/approval`, { method: 'POST' }),
    ...useRefresh(),
  })
}

export function useReturnOwnerUnits(dealId: number) {
  return useMutation({
    mutationFn: ({ note }: { version: number; note: string }) => api<Deal>(`/deals/${dealId}/owner-units/return`, { method: 'POST', body: { note } }),
    ...useRefresh(),
  })
}

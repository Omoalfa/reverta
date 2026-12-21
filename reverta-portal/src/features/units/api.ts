import { useMutation, useQuery } from '@tanstack/react-query'

import { api, upload } from '../../api/client'
import type { Deal, PaymentMethod, RentCycle, UnitDetail } from '../../api/types'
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
    mutationFn: (input: UnitInput) => api<UnitDetail>(`/units/${unitId}`, { method: 'PATCH', body: input }),
    ...useRefresh(),
  })
}

export function useAddUnitFile(unitId: number, kind: 'photo' | 'video') {
  return useMutation({
    mutationFn: ({ file, onProgress }: { file: File; onProgress: (fraction: number) => void }) => {
      const form = new FormData()
      form.append(kind, file)
      return upload<UnitDetail>(`/units/${unitId}/${kind}s`, form, onProgress)
    },
    ...useRefresh(),
  })
}

export function useRemoveUnitFile(unitId: number, kind: 'photo' | 'video') {
  return useMutation({
    mutationFn: (key: string) => api<UnitDetail>(`/units/${unitId}/${kind}s/${key}`, { method: 'DELETE' }),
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

export function useUnitDetail(unitId: number) {
  return useQuery({
    queryKey: ['units', unitId],
    queryFn: () => api<UnitDetail>(`/units/${unitId}`),
    // Photo links don't expire, but tenants and rent change from the other side too.
    refetchInterval: 10 * 60_000,
  })
}

export type TenancyInput = {
  tenant_name: string
  tenant_phone: string
  tenant_email: string
  rent_kobo: number
  rent_cycle: RentCycle
  start_date: string
  end_date: string | null
}

export function useAddTenant(unitId: number) {
  return useMutation({
    mutationFn: (input: TenancyInput) => api<UnitDetail>(`/units/${unitId}/tenancies`, { method: 'POST', body: input }),
    ...useRefresh(),
  })
}

export function useSetTenancyEnd(tenancyId: number) {
  return useMutation({
    mutationFn: (endDate: string | null) => api<UnitDetail>(`/tenancies/${tenancyId}`, { method: 'PATCH', body: { end_date: endDate } }),
    ...useRefresh(),
  })
}

export type ReceiptInput = { amount_kobo: number; paid_on: string; method: PaymentMethod; note: string }

export function useRecordRent(periodId: number) {
  return useMutation({
    mutationFn: (input: ReceiptInput) => api<UnitDetail>(`/rent/${periodId}/receipts`, { method: 'POST', body: input }),
    ...useRefresh(),
  })
}

export function useRemoveReceipt(periodId: number) {
  return useMutation({
    mutationFn: (receiptId: string) => api<UnitDetail>(`/rent/${periodId}/receipts/${receiptId}`, { method: 'DELETE' }),
    ...useRefresh(),
  })
}

import { label } from '../lib/format'

// Tones follow the design system's Badge mapping. The word is always shown, never colour alone.
const tones: Record<string, string> = {
  verified: 'rv-badge-success',
  pending: 'rv-badge-warning',
  rejected: 'rv-badge-danger',
  in_talks: 'rv-badge-info',
  in_deal: 'rv-badge-info',
  developed: 'rv-badge-primary',
}

export function StatusBadge({ value, prefix }: { value: string; prefix?: string }) {
  const text = prefix ? `${prefix} ${label(value).toLowerCase()}` : label(value)

  return <span className={`rv-badge whitespace-nowrap ${tones[value] ?? ''}`}>{text}</span>
}

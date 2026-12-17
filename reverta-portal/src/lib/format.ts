// How the portal writes values: sentence-case labels, dates as "3 Dec 2026", money as ₦12,500,000.

const labels: Record<string, string> = {
  landowner: 'Property owner',
  developer: 'Developer',
  residential: 'Residential',
  commercial: 'Commercial',
  mixed_use: 'Mixed use',
  industrial: 'Industrial',
  bare_land: 'Bare land',
  existing_building: 'Existing building',
  new_build: 'New build',
  renovation: 'Renovation',
  rebuild: 'Demolish and rebuild',
  c_of_o: 'Certificate of Occupancy',
  survey: 'Survey plan',
  deed: 'Deed',
  other: 'Other document',
  pending: 'Pending',
  verified: 'Verified',
  rejected: 'Rejected',
  listed: 'Listed',
  in_talks: 'In talks',
  in_deal: 'In deal',
  developed: 'Developed',
  handed_back: 'Handed back',
}

export function label(value: string | null | undefined) {
  return value ? (labels[value] ?? value) : ''
}

const dateFormat = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })

export function formatDate(iso: string) {
  return dateFormat.format(new Date(iso))
}

// A calendar day, YYYY-MM-DD, with no time or time zone to shift it.
export function formatDay(day: string) {
  return dateFormat.format(new Date(`${day}T00:00`))
}

// "Just now", "5 min ago", "3 h ago", "Yesterday", then the date.
export function timeAgo(iso: string, now = Date.now()) {
  const minutes = Math.floor((now - new Date(iso).getTime()) / 60_000)
  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes} min ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} h ago`
  if (hours < 48) return 'Yesterday'
  return formatDate(iso)
}

const numberFormat = new Intl.NumberFormat('en-NG')

export function formatNumber(value: number) {
  return numberFormat.format(value)
}

export function formatNaira(kobo: number) {
  return `${kobo < 0 ? '−' : ''}₦${numberFormat.format(Math.abs(Math.round(kobo / 100)))}`
}

// What someone types into a whole-number box: digits only, with no zeros in front.
export function digits(text: string, max: number) {
  return text.replace(/\D/g, '').replace(/^0+(?=\d)/, '').slice(0, max)
}

// Those digits with commas, to show in the box.
export function grouped(text: string) {
  return text ? formatNumber(Number(text)) : ''
}

// A share held in basis points: 3250 is 32.5%.
export function formatShare(bps: number) {
  return `${bps / 100}%`
}

// "Bungalow", or "Storey building, 3 floors".
export function formatFloors(floors: number) {
  return floors === 1 ? 'Bungalow' : `Storey building, ${plural(floors, 'floor')}`
}

export function formatBytes(bytes: number) {
  if (bytes < 1024 * 1024) return `${formatNumber(Math.max(1, Math.round(bytes / 1024)))} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

export function plural(count: number, one: string, many = `${one}s`) {
  return `${formatNumber(count)} ${count === 1 ? one : many}`
}

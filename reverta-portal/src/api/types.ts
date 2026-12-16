export type Role = 'landowner' | 'developer'

export type User = {
  id: number
  name: string
  email: string
  phone: string
  role: Role
  email_verified_at: string | null
  created_at: string
  updated_at: string
}

// What sign-up and login return: a token for this device and the user it belongs to.
export type Session = {
  token: string
  user: User
}

export type Page<T> = {
  data: T[]
  current_page: number
  last_page: number
  total: number
}

export type FileLink = {
  key: string
  type?: string
  original_name: string
  mime: string
  size: number
  uploaded_at: string
  url: string
}

export type TitleStatus = 'pending' | 'verified' | 'rejected'
export type PropertyStatus = 'listed' | 'in_talks' | 'in_deal' | 'developed' | 'handed_back'

export type Property = {
  id: number
  owner_id: number
  title: string
  state: string
  city: string
  area: string
  plot_size_sqm: number
  intended_use: string
  site_condition: 'bare_land' | 'existing_building'
  development_type: 'new_build' | 'renovation' | 'rebuild'
  existing_structure: string | null
  description: string
  desired_terms: string | null
  title_status: TitleStatus
  title_note: string | null
  title_reviewed_at: string | null
  status: PropertyStatus
  photos: FileLink[]
  documents?: FileLink[]
  document_types: string[]
  proposals_count?: number
  my_proposal?: Proposal
  created_at: string
  updated_at: string
}

export type UnitGroup = { type: string; count: number }

export type ProposalTerms = {
  lease_years: number
  development_plan: string
  units: UnitGroup[]
  /** Those of `units` that go to the owner, who keeps all the rent they earn. May be empty. */
  owner_units: UnitGroup[]
  /** Every level counting the ground floor: 1 is a bungalow. */
  floors: number
  construction_months: number
  upfront_payment_kobo: number
  /** The owner's part of the rent from the units the developer lets. */
  owner_share_bps: number
}

export type Proposal = ProposalTerms & {
  id: number
  property_id: number
  developer_id: number
  /** Pending waits for the owner; changes_requested waits for the developer. */
  status: 'pending' | 'changes_requested' | 'accepted' | 'rejected' | 'withdrawn'
  reject_reason: string | null
  version: number
  history: ProposalEvent[]
  developer?: { id: number; name: string }
  property?: Property
  created_at: string
  updated_at: string
}

export type ProposalEvent = {
  type: 'submitted' | 'revised' | 'changes_requested' | 'withdrawn' | 'accepted' | 'rejected'
  version: number
  /** Set when the developer sent a version. */
  terms?: ProposalTerms
  /** Set when the owner asked for changes, or gave a reason for saying no. */
  note?: string
  at: string
}

export type Notification = {
  id: number
  type: string
  message: string
  link: string | null
  read_at: string | null
  created_at: string
}

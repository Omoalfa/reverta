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
  /** Street and number. Only the owner gets it here; both sides of a deal read it in the agreement. */
  address?: string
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
  /** What every unit in the building has, unless a unit has its own list. */
  unit_facilities: string[]
  documents?: FileLink[]
  document_types: string[]
  proposals_count?: number
  my_proposal?: Proposal
  /** The deal it's in, or in talks for. Only on a single listing. */
  deal_id?: number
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
  developer?: Person
  /** Set once it has been accepted. */
  deal_id?: number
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

export type Person = { id: number; name: string }

/** Phone and email are only there once the deal is binding. */
export type DealSide = Person & { phone?: string; email?: string }

export type Party = 'owner' | 'developer' | 'both'

/** What the two sides settle between them. Everything else comes from the accepted proposal. */
export type AgreementTerms = {
  /** When the lease starts and the developer takes over, as YYYY-MM-DD. Null until a side proposes one. */
  commencement_date: string | null
  /** Each falls due a number of months after the commencement date. */
  milestones: { name: string; month: number }[]
  responsibilities: { task: string; party: Party }[]
}

export type Agreement = AgreementTerms & {
  id: number
  version: number
  history: AgreementEvent[]
  /** When each side agreed to the current version. */
  owner_agreed_at: string | null
  developer_agreed_at: string | null
  /** When each side confirmed that the paper is signed. The owner goes first; the developer's makes the deal binding. */
  owner_signed_at: string | null
  developer_signed_at: string | null
  /** Set while Reverta looks into the developer's report that the signed copy is wrong. */
  copy_reported_at: string | null
  /** What the developer reported. If Reverta agreed, it stays until the owner confirms again. */
  copy_problem: string | null
}

export type AgreementEvent = {
  type: 'drafted' | 'revised' | 'agreed'
  /** The user who did it. Null for Reverta's first draft. */
  by: number | null
  version: number
  terms?: AgreementTerms
  note?: string
  at: string
}

/** The agreement written out. Clauses and their paragraphs are numbered by their place. */
export type AgreementDocument = {
  title: string
  property: string
  owner: string
  developer: string
  recitals: string[]
  clauses: { title: string; paragraphs: { text: string; points?: string[] }[] }[]
  schedules: { title: string; rows: { name: string; value: string }[] }[]
}

export type Deal = {
  id: number
  proposal_id: number
  property_id: number
  owner_id: number
  developer_id: number
  /** Binding from active on. */
  status: 'agreement' | 'cancelled' | 'active' | 'construction' | 'leasing' | 'handed_over'
  proposal: Proposal
  property: Property
  owner: DealSide
  developer: DealSide
  agreement: Agreement
  /** The signed copy: one file, or one for each page. */
  documents: FileLink[]
  lease_start: string | null
  lease_end: string | null
  /** The upfront payment, from when the developer first goes to pay. */
  escrow: EscrowHold | null
  /** How long the owner will have to sign once a payment arrives. */
  escrow_days: number
  /** The stages of the build, in order. Empty until the deal is binding. */
  milestones: Milestone[]
  /** How long the owner has to answer each submitted milestone, and the units chosen for them. */
  milestone_days: number
  /** Created when construction ends. Empty until then. */
  units: Unit[]
  /** When the developer chose the owner's units, and when that was settled: accepted, out of time, or none to choose. */
  owner_units_submitted_at: string | null
  owner_units_approved_at: string | null
  /** What the owner wanted instead, when they sent the choice back. */
  owner_units_return_note: string | null
  /** After this, the choice counts as approved. */
  owner_units_review_by: string | null
  owner_units_auto_approved: boolean
}

export type RentCycle = 'year' | 'month' | 'day'

export type Unit = {
  id: number
  property_id: number
  deal_id: number | null
  /** Who sets it up, lets it and collects its rent. */
  manager_id: number
  label: string
  unit_type: string
  /** Null until its manager decides it. */
  rent_kobo: number | null
  rent_cycle: RentCycle
  /** Chosen for the owner, who manages it once that is settled. */
  for_owner: boolean
  description: string | null
  /** Its own, or the building's while `own_facilities` is false. */
  facilities: string[]
  own_facilities: boolean
  photos: FileLink[]
  videos: FileLink[]
  /** When it went up for rent. */
  listed_at: string | null
  /** Who rents it today, or moves in next. */
  tenant: Occupancy | null
}

export type Occupancy = {
  tenancy_id: number
  tenant_name: string
  /** YYYY-MM-DD. */
  start_date: string
  end_date: string | null
  /** Unpaid on periods that have started, and the part of that past the grace days. */
  owing_kobo: number
  overdue_kobo: number
}

/** A unit with everyone who has rented it, newest first. */
export type UnitDetail = Unit & { tenancies: Tenancy[]; grace_days: number }

export type Tenancy = {
  id: number
  unit_id: number
  tenant_name: string
  tenant_phone: string
  tenant_email: string | null
  rent_kobo: number
  rent_cycle: RentCycle
  /** YYYY-MM-DD. The tenant leaves on the end date; null while it runs on. */
  start_date: string
  end_date: string | null
  /** Newest first. */
  periods: RentPeriod[]
  owing_kobo: number
  overdue_kobo: number
}

export type RentPeriod = {
  id: number
  tenancy_id: number
  /** YYYY-MM-DD. Rent falls due on the first day; the period ends the day before `period_end`. */
  period_start: string
  period_end: string
  amount_due_kobo: number
  amount_paid_kobo: number
  paid_at: string | null
  receipts: Receipt[]
  status: 'paid' | 'partial' | 'overdue' | 'upcoming'
}

export type PaymentMethod = 'transfer' | 'cash' | 'pos' | 'other'

export type Receipt = {
  id: string
  amount_kobo: number
  /** YYYY-MM-DD. */
  paid_on: string
  method: PaymentMethod
  note?: string
  recorded_by: number
  recorded_at: string
}

export type Milestone = {
  id: number
  name: string
  /** YYYY-MM-DD. */
  due_date: string
  status: 'pending' | 'submitted' | 'approved'
  /** From the developer, with what they submitted. */
  note: string | null
  /** From the owner, when they sent it back. */
  return_note: string | null
  submitted_at: string | null
  approved_at: string | null
  /** After this, a submitted milestone counts as approved. */
  review_by: string | null
  auto_approved: boolean
  /** The owner only gets it once it's submitted. */
  evidence: FileLink[]
}

export type EscrowHold = {
  status: 'awaiting_deposit' | 'held' | 'released' | 'refunded'
  amount_kobo: number
  /** After this the developer may take the money back if the owner hasn't signed. Set once it's held. */
  held_until: string | null
  /** Set while the payment is disputed with the payer's bank, which freezes it. */
  disputed_at: string | null
}

export type Payment = {
  id: number
  reference: string
  amount_kobo: number
  status: 'pending' | 'paid' | 'failed' | 'reversed'
  /** The provider's payment page. */
  checkout_url: string
}

export type Wallet = { balance_kobo: number; entries: Page<WalletEntry> }

export type WalletEntry = {
  id: number
  type: string
  /** Negative when money left the wallet. */
  amount_kobo: number
  deal_id: number
  property: string
  created_at: string
}

export type Notification = {
  id: number
  type: string
  message: string
  link: string | null
  read_at: string | null
  created_at: string
}

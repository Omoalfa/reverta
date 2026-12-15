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
export type PropertyStatus = 'listed' | 'in_deal' | 'developed' | 'handed_back'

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
  created_at: string
  updated_at: string
}

export type Notification = {
  id: number
  type: string
  message: string
  link: string | null
  read_at: string | null
  created_at: string
}

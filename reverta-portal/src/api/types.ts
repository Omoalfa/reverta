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

// The portal's only way to reach the backend: adds the bearer token, and turns error responses into typed errors.

const TOKEN_KEY = 'reverta.token'

let token: string | null = localStorage.getItem(TOKEN_KEY)
const listeners = new Set<() => void>()

export function getToken() {
  return token
}

export function setToken(next: string | null) {
  token = next
  if (next) localStorage.setItem(TOKEN_KEY, next)
  else localStorage.removeItem(TOKEN_KEY)
  listeners.forEach((listener) => listener())
}

export function onTokenChange(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

// A 422: the server rejected some fields. `errors` maps each field to its messages.
export class ValidationError extends ApiError {
  readonly errors: Record<string, string[]>

  constructor(message: string, errors: Record<string, string[]>) {
    super(422, message)
    this.errors = errors
  }
}

export function fieldErrors(error: Error | null) {
  return error instanceof ValidationError ? error.errors : {}
}

export async function api<T>(path: string, options: { method?: string; body?: unknown } = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(`/api/v1${path}`, {
    method: options.method ?? 'GET',
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  })

  if (res.status === 401) {
    setToken(null)
    throw new ApiError(401, 'Your session has ended. Log in again.')
  }
  if (res.status === 204) return undefined as T

  const body = await res.json().catch(() => ({}))
  if (res.status === 422) throw new ValidationError(body.message ?? 'Check the highlighted fields.', body.errors ?? {})
  if (res.status === 429) throw new ApiError(429, 'Too many attempts. Wait a minute and try again.')
  if (!res.ok) throw new ApiError(res.status, body.message ?? 'Something went wrong. Try again.')

  return body as T
}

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

// Sends a multipart form, reporting progress from 0 to 1. Uses XHR because fetch can't report upload progress.
export function upload<T>(path: string, form: FormData, onProgress?: (fraction: number) => void): Promise<T> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', `/api/v1${path}`)
    xhr.setRequestHeader('Accept', 'application/json')
    if (token) xhr.setRequestHeader('Authorization', `Bearer ${token}`)
    xhr.responseType = 'json'

    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress?.(event.loaded / event.total)
    }
    xhr.onerror = () => reject(new Error('Could not reach Reverta. Check your connection.'))
    xhr.onload = () => {
      const body = xhr.response ?? {}
      if (xhr.status === 401) {
        setToken(null)
        reject(new ApiError(401, 'Your session has ended. Log in again.'))
      } else if (xhr.status === 413) {
        reject(new ApiError(413, 'That file is too large.'))
      } else if (xhr.status === 422) {
        reject(new ValidationError(body.message ?? 'Check the file and try again.', body.errors ?? {}))
      } else if (xhr.status >= 400) {
        reject(new ApiError(xhr.status, body.message ?? 'The upload failed. Try again.'))
      } else {
        resolve(body as T)
      }
    }

    xhr.send(form)
  })
}

// The first message for any field: what an upload or a form shows when it has one error to show.
export function firstError(error: Error | null) {
  if (error instanceof ValidationError) return Object.values(error.errors)[0]?.[0] ?? error.message
  return error?.message ?? null
}

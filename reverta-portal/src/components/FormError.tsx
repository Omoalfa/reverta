import { ApiError, ValidationError } from '../api/client'

// Shows a request's failure above a form. Field errors appear next to their fields, so a 422 shows nothing here.
export function FormError({ error }: { error: Error | null }) {
  if (!error || error instanceof ValidationError) return null

  return (
    <p role="alert" className="rounded-sm bg-danger-soft p-3 text-sm text-danger">
      {error instanceof ApiError ? error.message : 'Could not reach Reverta. Check your connection.'}
    </p>
  )
}

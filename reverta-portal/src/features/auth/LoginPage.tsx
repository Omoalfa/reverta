import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'

import { fieldErrors } from '../../api/client'
import { Field } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { useLogin } from './auth'
import { AuthLayout } from './AuthLayout'

export function LoginPage() {
  const login = useLogin()
  const navigate = useNavigate()
  const from = (useLocation().state as { from?: string } | null)?.from ?? '/'
  const errors = fieldErrors(login.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    login.mutate(
      { email: String(form.get('email')), password: String(form.get('password')) },
      { onSuccess: () => navigate(from, { replace: true }) },
    )
  }

  return (
    <AuthLayout title="Log in">
      <form onSubmit={submit} className="flex flex-col gap-4">
        <FormError error={login.error} />
        <Field label="Email" name="email" type="email" autoComplete="username" required autoFocus errors={errors.email} />
        <Field label="Password" name="password" type="password" autoComplete="current-password" required errors={errors.password} />
        <button type="submit" className="rv-btn rv-btn-primary justify-center" disabled={login.isPending}>
          {login.isPending ? 'Logging in…' : 'Log in'}
        </button>
      </form>

      <p className="text-sm text-ink-muted">
        New to Reverta?{' '}
        <Link to="/signup" className="font-medium text-primary">
          Create an account
        </Link>
      </p>
    </AuthLayout>
  )
}

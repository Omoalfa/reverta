import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'

import type { Role } from '../../api/types'
import { fieldErrors } from '../../api/client'
import { Field } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { useSignup } from './auth'
import { AuthLayout } from './AuthLayout'

const roles: { value: Role; title: string; detail: string }[] = [
  { value: 'landowner', title: 'I own a property', detail: 'List land or a building and choose a developer to develop it.' },
  { value: 'developer', title: 'I’m a developer', detail: 'Find sites, propose a build or refurbishment and manage it for a lease term.' },
]

export function SignupPage() {
  const signup = useSignup()
  const navigate = useNavigate()
  const errors = fieldErrors(signup.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    signup.mutate(
      {
        name: String(form.get('name')),
        email: String(form.get('email')),
        phone: String(form.get('phone')),
        role: form.get('role') as Role,
        password: String(form.get('password')),
      },
      { onSuccess: () => navigate('/', { replace: true }) },
    )
  }

  return (
    <AuthLayout title="Create your account">
      <form onSubmit={submit} className="flex flex-col gap-4">
        <FormError error={signup.error} />

        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1 text-sm font-medium">I’m joining as</legend>
          {roles.map((role) => (
            <label
              key={role.value}
              className="flex cursor-pointer gap-3 rounded-md border border-line bg-surface p-3 has-checked:border-primary has-checked:bg-primary-soft"
            >
              <input type="radio" name="role" value={role.value} required className="mt-1 accent-primary" />
              <span className="flex flex-col">
                <span className="text-sm font-medium">{role.title}</span>
                <span className="text-sm text-ink-muted">{role.detail}</span>
              </span>
            </label>
          ))}
          {errors.role && <p className="text-sm text-danger">{errors.role[0]}</p>}
        </fieldset>

        <Field label="Full name" name="name" autoComplete="name" required errors={errors.name} />
        <Field label="Email" name="email" type="email" autoComplete="email" required errors={errors.email} />
        <Field label="Phone" name="phone" type="tel" autoComplete="tel" placeholder="+2348031234567" required errors={errors.phone} />
        <Field label="Password" name="password" type="password" autoComplete="new-password" minLength={8} required errors={errors.password} />

        <button type="submit" className="rv-btn rv-btn-primary justify-center" disabled={signup.isPending}>
          {signup.isPending ? 'Creating account…' : 'Create account'}
        </button>
      </form>

      <p className="text-sm text-ink-muted">
        Already have an account?{' '}
        <Link to="/login" className="font-medium text-primary">
          Log in
        </Link>
      </p>
    </AuthLayout>
  )
}

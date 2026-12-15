import type { LucideIcon } from 'lucide-react'
import { useId, type ComponentProps, type ReactNode } from 'react'

// Form controls per the PDD: label above, helper text below, the error inline in place of the helper.

type Chrome = { label: string; hint?: ReactNode; errors?: string[]; optional?: boolean }

const control =
  'w-full rounded-sm border border-line bg-surface px-3 text-body text-ink placeholder:text-ink-muted/60 aria-invalid:border-danger'

function Shell({ id, label, hint, errors, optional, extra, children }: Chrome & { id: string; extra?: ReactNode; children: ReactNode }) {
  const error = errors?.[0]

  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="flex items-baseline justify-between gap-2 text-label">
        <span>
          {label}
          {optional && <span className="font-normal text-ink-muted"> (optional)</span>}
        </span>
        {extra}
      </label>
      {children}
      {error ? (
        <p id={`${id}-error`} className="text-body-sm text-danger">
          {error}
        </p>
      ) : (
        hint && (
          <p id={`${id}-hint`} className="text-body-sm text-ink-muted">
            {hint}
          </p>
        )
      )}
    </div>
  )
}

function describedBy(id: string, errors?: string[], hint?: ReactNode) {
  if (errors?.[0]) return `${id}-error`
  return hint ? `${id}-hint` : undefined
}

export function Field({
  label,
  hint,
  errors,
  optional,
  prefix,
  suffix,
  className = '',
  ...input
}: Chrome & Omit<ComponentProps<'input'>, 'prefix'> & { prefix?: string; suffix?: string }) {
  const id = useId()

  return (
    <Shell id={id} label={label} hint={hint} errors={errors} optional={optional}>
      <div className="relative">
        <input
          id={id}
          aria-invalid={errors?.[0] ? true : undefined}
          aria-describedby={describedBy(id, errors, hint)}
          className={`${control} h-11 md:h-10 ${prefix ? 'pl-8' : ''} ${suffix ? 'pr-16' : ''} ${className}`}
          {...input}
        />
        {prefix && (
          <span aria-hidden="true" className="pointer-events-none absolute inset-y-0 left-3 flex items-center text-body text-ink-muted">
            {prefix}
          </span>
        )}
        {suffix && (
          <span aria-hidden="true" className="pointer-events-none absolute inset-y-0 right-3 flex items-center text-body-sm text-ink-muted">
            {suffix}
          </span>
        )}
      </div>
    </Shell>
  )
}

export function TextArea({ label, hint, errors, optional, maxLength, value, className = '', ...textarea }: Chrome & ComponentProps<'textarea'> & { value: string }) {
  const id = useId()
  const near = maxLength !== undefined && value.length > maxLength * 0.8

  return (
    <Shell
      id={id}
      label={label}
      hint={hint}
      errors={errors}
      optional={optional}
      extra={
        near && (
          <span className="text-caption font-normal text-ink-muted rv-figure">
            {value.length} / {maxLength}
          </span>
        )
      }
    >
      <textarea
        id={id}
        value={value}
        maxLength={maxLength}
        aria-invalid={errors?.[0] ? true : undefined}
        aria-describedby={describedBy(id, errors, hint)}
        className={`${control} min-h-32 resize-y py-2.5 ${className}`}
        {...textarea}
      />
    </Shell>
  )
}

export function Select({ label, hint, errors, optional, placeholder, options, className = '', ...select }: Chrome & ComponentProps<'select'> & { placeholder?: string; options: { value: string; label: string }[] }) {
  const id = useId()

  return (
    <Shell id={id} label={label} hint={hint} errors={errors} optional={optional}>
      <select
        id={id}
        aria-invalid={errors?.[0] ? true : undefined}
        aria-describedby={describedBy(id, errors, hint)}
        className={`${control} h-11 md:h-10 ${className}`}
        {...select}
      >
        {placeholder && (
          <option value="" disabled>
            {placeholder}
          </option>
        )}
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </Shell>
  )
}

export type Choice<T extends string> = { value: T; label: string; detail?: string; icon?: LucideIcon }

// A radio group drawn as cards: the whole card is the target, the checked one is tinted green.
export function ChoiceCards<T extends string>({
  legend,
  name,
  choices,
  value,
  onChange,
  errors,
  columns = 2,
}: {
  legend: string
  name: string
  choices: Choice<T>[]
  value: T | ''
  onChange: (value: T) => void
  errors?: string[]
  columns?: 2 | 4
}) {
  const id = useId()
  const error = errors?.[0]

  return (
    <fieldset data-invalid={error ? true : undefined} aria-describedby={error ? `${id}-error` : undefined} className="flex flex-col gap-1.5">
      <legend className="mb-1.5 text-label">{legend}</legend>
      <div className={`grid gap-3 ${columns === 4 ? 'grid-cols-2 sm:grid-cols-4' : 'sm:grid-cols-2'}`}>
        {choices.map((choice) => {
          const Icon = choice.icon
          return (
            <label
              key={choice.value}
              className={`flex cursor-pointer gap-3 rounded-sm border bg-surface p-3 transition-colors hover:border-primary has-checked:border-primary has-checked:bg-primary-soft has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-(--focus-ring) ${
                error ? 'border-danger' : 'border-line'
              } ${choice.detail ? 'items-start' : 'min-h-11 items-center'}`}
            >
              <input
                type="radio"
                name={name}
                value={choice.value}
                checked={value === choice.value}
                onChange={() => onChange(choice.value)}
                className="sr-only"
              />
              {Icon && (
                <span className="flex size-10 shrink-0 items-center justify-center rounded-sm bg-bg text-primary">
                  <Icon size={20} strokeWidth={1.5} aria-hidden="true" />
                </span>
              )}
              <span className="flex min-w-0 flex-col gap-0.5">
                <span className="text-label">{choice.label}</span>
                {choice.detail && <span className="text-body-sm text-ink-muted">{choice.detail}</span>}
              </span>
            </label>
          )
        })}
      </div>
      {error && (
        <p id={`${id}-error`} className="text-body-sm text-danger">
          {error}
        </p>
      )}
    </fieldset>
  )
}

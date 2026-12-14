import { useId, type ComponentProps } from 'react'

type Props = ComponentProps<'input'> & { label: string; errors?: string[] }

export function Field({ label, errors, ...input }: Props) {
  const id = useId()
  const error = errors?.[0]

  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      <input
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        className="h-10 rounded-sm border border-line bg-surface px-3 text-ink aria-invalid:border-danger"
        {...input}
      />
      {error && (
        <p id={`${id}-error`} className="text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  )
}

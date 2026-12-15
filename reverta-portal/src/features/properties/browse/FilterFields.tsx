import { useEffect, useRef, useState, type ComponentProps } from 'react'

import { Field, Select } from '../../../components/Field'
import { formatNumber, label } from '../../../lib/format'
import { nigerianStates } from '../../../lib/nigeria'
import type { Filters } from './filters'

const any = { value: '', label: 'Any' }
const options = (values: string[]) => [any, ...values.map((value) => ({ value, label: label(value) }))]

// Every control applies as it changes; there is no separate Apply step, in the sidebar or the sheet.
export function FilterFields({ filters, onChange }: { filters: Filters; onChange: (change: Partial<Filters>) => void }) {
  const impossible = Boolean(filters.min_sqm && filters.max_sqm) && Number(filters.min_sqm) > Number(filters.max_sqm)

  return (
    <div className="flex flex-col gap-5">
      <LiveField label="Search" type="search" maxLength={100} placeholder="Title, area or city" value={filters.q} onCommit={(q) => onChange({ q })} />
      <Select
        label="State"
        value={filters.state}
        onChange={(e) => onChange({ state: e.target.value })}
        options={[any, ...nigerianStates.map((state) => ({ value: state, label: state === 'FCT' ? 'FCT (Abuja)' : state }))]}
      />
      <LiveField label="City or town" maxLength={100} placeholder="Any" value={filters.city} onCommit={(city) => onChange({ city })} />
      <Select
        label="What the owner wants"
        value={filters.development_type}
        onChange={(e) => onChange({ development_type: e.target.value })}
        options={options(['new_build', 'renovation', 'rebuild'])}
      />
      <Select
        label="Intended use"
        value={filters.intended_use}
        onChange={(e) => onChange({ intended_use: e.target.value })}
        options={options(['residential', 'commercial', 'mixed_use', 'industrial'])}
      />
      <fieldset className="min-w-0">
        <legend className="mb-1.5 text-label">Plot size (m²)</legend>
        <div className="grid grid-cols-2 gap-3">
          <LiveField label="From" numeric placeholder="Any" value={filters.min_sqm} onCommit={(min_sqm) => onChange({ min_sqm })} />
          <LiveField label="To" numeric placeholder="Any" value={filters.max_sqm} onCommit={(max_sqm) => onChange({ max_sqm })} />
        </div>
        {impossible && (
          <p role="alert" className="mt-1.5 text-body-sm text-danger">
            “From” is larger than “To”, so nothing can match.
          </p>
        )}
      </fieldset>
    </div>
  )
}

// A text filter that applies once the typing pauses, so each letter isn't its own request.
function LiveField({
  value,
  onCommit,
  numeric = false,
  ...field
}: Omit<ComponentProps<typeof Field>, 'value' | 'onChange'> & { value: string; onCommit: (value: string) => void; numeric?: boolean }) {
  const [text, setText] = useState(value)
  const committed = useRef(value)
  const commit = useRef(onCommit)

  useEffect(() => {
    commit.current = onCommit
  }, [onCommit])

  // Cleared or changed from outside, by a chip or the Back button.
  useEffect(() => {
    if (value !== committed.current) {
      committed.current = value
      setText(value)
    }
  }, [value])

  useEffect(() => {
    const next = text.trim()
    if (next === committed.current) return

    const timer = setTimeout(() => {
      committed.current = next
      commit.current(next)
    }, 350)
    return () => clearTimeout(timer)
  }, [text])

  return (
    <Field
      {...field}
      inputMode={numeric ? 'numeric' : undefined}
      value={numeric && text ? formatNumber(Number(text)) : text}
      onChange={(e) => setText(numeric ? e.target.value.replace(/\D/g, '').replace(/^0+/, '').slice(0, 8) : e.target.value)}
      className={numeric ? 'rv-figure' : ''}
    />
  )
}

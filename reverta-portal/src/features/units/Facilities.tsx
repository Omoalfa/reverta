import { Check, Plus, X } from 'lucide-react'
import { useState } from 'react'

import { Field } from '../../components/Field'

const common = [
  'Borehole water', 'Prepaid meter', 'Parking space', 'Security guard', 'Fenced compound', 'Generator', 'Solar power', 'CCTV',
  'Fitted kitchen', 'Wardrobes', 'Air conditioning', 'Water heater', 'Balcony', 'En-suite bathrooms', 'Lift', 'Internet', 'Waste collection',
]
const most = 50

export function FacilityList({ facilities }: { facilities: string[] }) {
  return (
    <ul className="flex flex-wrap gap-2">
      {facilities.map((name) => (
        <li key={name} className="flex max-w-full items-center gap-1.5 rounded-pill bg-primary-soft px-3 py-1 text-body-sm text-primary">
          <Check size={16} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
          <span className="min-w-0 wrap-anywhere">{name}</span>
        </li>
      ))}
    </ul>
  )
}

// Builds a list of facilities: tap a common one, or type any other.
export function FacilityPicker({ value, onChange, error }: { value: string[]; onChange: (value: string[]) => void; error?: string }) {
  const [typed, setTyped] = useState('')
  const has = (name: string) => value.some((other) => other.toLowerCase() === name.toLowerCase())
  const full = value.length >= most

  function add(names: string[]) {
    const fresh = names.map((name) => name.trim()).filter((name, i, all) => name && !has(name) && all.findIndex((n) => n.toLowerCase() === name.toLowerCase()) === i)
    if (fresh.length) onChange([...value, ...fresh].slice(0, most))
    setTyped('')
  }

  return (
    <div className="flex flex-col gap-4">
      {value.length > 0 && (
        <ul aria-label="Chosen facilities" className="flex flex-wrap gap-2">
          {value.map((name) => (
            <li key={name} className="flex max-w-full items-center rounded-pill bg-primary-soft pl-3 text-body-sm text-primary">
              <span className="min-w-0 wrap-anywhere">{name}</span>
              <button
                type="button"
                onClick={() => onChange(value.filter((other) => other !== name))}
                aria-label={`Remove ${name}`}
                className="flex size-11 shrink-0 items-center justify-center rounded-pill hover:text-danger md:size-8"
              >
                <X size={16} strokeWidth={1.5} aria-hidden="true" />
              </button>
            </li>
          ))}
        </ul>
      )}

      <div className="flex items-end gap-3">
        <div className="min-w-0 flex-1">
          <Field
            label="Add a facility"
            value={typed}
            maxLength={80}
            disabled={full}
            placeholder="Children’s playground"
            onChange={(event) => setTyped(event.target.value)}
            // Leaving the box keeps what was typed, so saving straight after doesn't lose it.
            onBlur={() => add(typed.split(','))}
            onKeyDown={(event) => {
              if (event.key !== 'Enter') return
              event.preventDefault()
              add(typed.split(','))
            }}
          />
        </div>
        <button type="button" disabled={full} onClick={() => add(typed.split(','))} className="rv-btn h-11 md:h-10">
          <Plus size={20} strokeWidth={1.5} aria-hidden="true" />
          Add
        </button>
      </div>
      {(error || full) && (
        <p role={error ? 'alert' : 'status'} className={`text-body-sm ${error ? 'text-danger' : 'text-ink-muted'}`}>
          {error ?? `That’s the most a list can hold: ${most}.`}
        </p>
      )}

      {!full && common.some((name) => !has(name)) && (
        <div className="flex flex-col gap-2">
          <p className="text-body-sm text-ink-muted">Common ones</p>
          <ul className="flex flex-wrap gap-2">
            {common
              .filter((name) => !has(name))
              .map((name) => (
                <li key={name}>
                  <button
                    type="button"
                    onClick={() => add([name])}
                    className="flex h-11 items-center gap-1.5 rounded-pill border border-line bg-surface px-3 text-body-sm hover:border-primary hover:text-primary md:h-8"
                  >
                    <Plus size={16} strokeWidth={1.5} aria-hidden="true" />
                    {name}
                  </button>
                </li>
              ))}
          </ul>
        </div>
      )}
    </div>
  )
}

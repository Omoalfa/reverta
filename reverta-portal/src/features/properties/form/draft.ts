import type { Property } from '../../../api/types'
import type { PropertyInput } from '../api'

// The listing as the form edits it: every field a string until it is sent.
export type Draft = {
  title: string
  site_condition: Property['site_condition'] | ''
  development_type: Property['development_type'] | ''
  existing_structure: string
  intended_use: string
  plot_size_sqm: string
  description: string
  state: string
  city: string
  area: string
  address: string
  desired_terms: string
}

export type Errors = Partial<Record<keyof Draft, string[]>>

export const emptyDraft: Draft = {
  title: '',
  site_condition: '',
  development_type: '',
  existing_structure: '',
  intended_use: '',
  plot_size_sqm: '',
  description: '',
  state: '',
  city: '',
  area: '',
  address: '',
  desired_terms: '',
}

export function fromProperty(property: Property): Draft {
  return {
    title: property.title,
    site_condition: property.site_condition,
    development_type: property.development_type,
    existing_structure: property.existing_structure ?? '',
    intended_use: property.intended_use,
    plot_size_sqm: String(property.plot_size_sqm),
    description: property.description,
    state: property.state,
    city: property.city,
    area: property.area,
    address: property.address ?? '',
    desired_terms: property.desired_terms ?? '',
  }
}

export function toInput(draft: Draft): PropertyInput {
  const bare = draft.site_condition === 'bare_land'

  return {
    title: draft.title.trim(),
    site_condition: draft.site_condition as Property['site_condition'],
    development_type: (bare ? 'new_build' : draft.development_type) as Property['development_type'],
    existing_structure: bare ? null : draft.existing_structure.trim(),
    intended_use: draft.intended_use,
    plot_size_sqm: Number(draft.plot_size_sqm),
    description: draft.description.trim(),
    state: draft.state,
    city: draft.city.trim(),
    area: draft.area.trim(),
    address: draft.address.trim(),
    desired_terms: draft.desired_terms.trim() || null,
  }
}

export const limits = { title: 255, existing_structure: 5000, description: 5000, city: 100, area: 100, address: 255, desired_terms: 2000 }

// The steps the listing's own fields live on, in order. Photos and documents follow once it is saved.
export const fieldSteps = {
  details: ['title', 'site_condition', 'development_type', 'existing_structure', 'intended_use', 'plot_size_sqm', 'description'],
  location: ['state', 'city', 'area', 'address'],
  terms: ['desired_terms'],
} satisfies Record<string, (keyof Draft)[]>

export type FieldStep = keyof typeof fieldSteps

// The quick checks before a step moves on. The server repeats them all and has the last word.
export function check(step: FieldStep, draft: Draft): Errors {
  const errors: Errors = {}
  const need = (field: keyof Draft, message: string) => {
    if (!draft[field].trim()) errors[field] = [message]
  }

  if (step === 'details') {
    need('title', 'Give the listing a title.')
    need('site_condition', 'Choose what is on the site now.')
    if (draft.site_condition === 'existing_building') {
      need('development_type', 'Choose what should happen to the building.')
      need('existing_structure', 'Describe the building so developers can price the work.')
    }
    need('intended_use', 'Choose what the property should be used for.')
    if (!(Number(draft.plot_size_sqm) > 0)) errors.plot_size_sqm = ['Enter the plot size in square metres.']
    need('description', 'Describe the property.')
  }
  if (step === 'location') {
    need('state', 'Choose a state.')
    need('city', 'Enter the city or town.')
    need('area', 'Enter the area or neighbourhood.')
    need('address', 'Enter the street address. It goes into the agreement.')
  }

  return errors
}

// The first step holding a field the server rejected, so the form can take the owner back to it.
export function stepWithErrors(errors: Record<string, string[]>): FieldStep | undefined {
  return (Object.keys(fieldSteps) as FieldStep[]).find((step) =>
    fieldSteps[step].some((field) => errors[field]?.length),
  )
}

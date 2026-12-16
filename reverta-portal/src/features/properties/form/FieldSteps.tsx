import { Building, Building2, Factory, Hammer, Home, Landmark, PaintRoller, Store, TriangleAlert } from 'lucide-react'

import { ChoiceCards, Field, Select, TextArea, type Choice } from '../../../components/Field'
import { formatNumber } from '../../../lib/format'
import { nigerianStates } from '../../../lib/nigeria'
import { limits, type Draft, type Errors } from './draft'

type StepProps = {
  draft: Draft
  errors: Errors
  set: <K extends keyof Draft>(field: K, value: Draft[K]) => void
}

const siteConditions: Choice<'bare_land' | 'existing_building'>[] = [
  { value: 'bare_land', label: 'Bare land', detail: 'An empty plot, ready to build on.', icon: Landmark },
  { value: 'existing_building', label: 'Existing building', detail: 'A structure that needs work or replacing.', icon: Building2 },
]

const buildingPlans: Choice<'renovation' | 'rebuild'>[] = [
  { value: 'renovation', label: 'Renovation', detail: 'Keep the structure and refurbish it.', icon: PaintRoller },
  { value: 'rebuild', label: 'Demolish and rebuild', detail: 'Clear the site and put up a new building.', icon: Hammer },
]

const uses: Choice<string>[] = [
  { value: 'residential', label: 'Residential', icon: Home },
  { value: 'commercial', label: 'Commercial', icon: Store },
  { value: 'mixed_use', label: 'Mixed use', icon: Building },
  { value: 'industrial', label: 'Industrial', icon: Factory },
]

export function DetailsStep({ draft, errors, set }: StepProps) {
  return (
    <>
      <Field
        label="Listing title"
        value={draft.title}
        onChange={(e) => set('title', e.target.value)}
        maxLength={limits.title}
        placeholder="Corner plot off Admiralty Way"
        hint="A short name developers will recognise. Leave out the exact address."
        errors={errors.title}
      />

      <ChoiceCards
        legend="What is on the site now?"
        name="site_condition"
        choices={siteConditions}
        value={draft.site_condition}
        onChange={(value) => set('site_condition', value)}
        errors={errors.site_condition}
      />

      {draft.site_condition === 'existing_building' && (
        <div className="flex flex-col gap-6 border-l-2 border-primary-soft pl-4 sm:pl-5">
          <ChoiceCards
            legend="What should happen to the building?"
            name="development_type"
            choices={buildingPlans}
            value={draft.development_type === 'new_build' ? '' : draft.development_type}
            onChange={(value) => set('development_type', value)}
            errors={errors.development_type}
          />
          <TextArea
            label="Describe the building"
            value={draft.existing_structure}
            onChange={(e) => set('existing_structure', e.target.value)}
            maxLength={limits.existing_structure}
            rows={4}
            placeholder="A four-bedroom bungalow from the 1980s. The roof leaks and the wiring needs replacing."
            hint="Its size, age and condition help developers price the work."
            errors={errors.existing_structure}
          />
        </div>
      )}

      <ChoiceCards
        legend="What should it be used for?"
        name="intended_use"
        choices={uses}
        value={draft.intended_use}
        onChange={(value) => set('intended_use', value)}
        errors={errors.intended_use}
        columns={4}
      />

      <div className="sm:max-w-xs">
        <Field
          label="Plot size"
          inputMode="numeric"
          suffix="m²"
          value={draft.plot_size_sqm ? formatNumber(Number(draft.plot_size_sqm)) : ''}
          onChange={(e) => set('plot_size_sqm', e.target.value.replace(/\D/g, '').slice(0, 8))}
          placeholder="900"
          hint="As shown on your survey plan."
          errors={errors.plot_size_sqm}
          className="rv-figure"
        />
      </div>

      <TextArea
        label="Description"
        value={draft.description}
        onChange={(e) => set('description', e.target.value)}
        maxLength={limits.description}
        rows={6}
        placeholder="Dry, level land on a tarred road, two minutes from the expressway. Mains power and water reach the plot."
        hint="Access, soil, utilities and the neighbourhood: what a developer would ask on a site visit."
        errors={errors.description}
      />
    </>
  )
}

export function LocationStep({ draft, errors, set, titleVerified }: StepProps & { titleVerified: boolean }) {
  return (
    <>
      {titleVerified && (
        <p className="flex gap-3 rounded-sm bg-warning-soft p-3 text-body-sm text-ink">
          <TriangleAlert size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-warning" />
          Reverta verified the title for this location and plot size. Changing them sends the title back for review,
          and developers won’t see the listing until it is verified again.
        </p>
      )}

      <div className="sm:max-w-xs">
        <Select
          label="State"
          value={draft.state}
          onChange={(e) => set('state', e.target.value)}
          placeholder="Choose a state"
          options={nigerianStates.map((state) => ({ value: state, label: state === 'FCT' ? 'FCT (Abuja)' : state }))}
          errors={errors.state}
        />
      </div>

      <div className="grid gap-6 sm:grid-cols-2">
        <Field
          label="City or town"
          value={draft.city}
          onChange={(e) => set('city', e.target.value)}
          maxLength={limits.city}
          placeholder="Lagos"
          autoComplete="address-level2"
          errors={errors.city}
        />
        <Field
          label="Area"
          value={draft.area}
          onChange={(e) => set('area', e.target.value)}
          maxLength={limits.area}
          placeholder="Lekki Phase 1"
          autoComplete="address-level3"
          errors={errors.area}
        />
      </div>

      <Field
        label="Street address"
        value={draft.address}
        onChange={(e) => set('address', e.target.value)}
        maxLength={limits.address}
        placeholder="Plot 14, Admiralty Way"
        autoComplete="street-address"
        hint="As on your title documents. Developers see only the state, city and area. The address appears in the agreement once you accept a proposal."
        errors={errors.address}
      />
    </>
  )
}

export function TermsStep({ draft, errors, set }: StepProps) {
  return (
    <TextArea
      label="What would a good deal look like?"
      optional
      value={draft.desired_terms}
      onChange={(e) => set('desired_terms', e.target.value)}
      maxLength={limits.desired_terms}
      rows={6}
      placeholder="A 25-year lease, an upfront payment of ₦20,000,000, and 30% of the rent once tenants move in."
      hint="The lease length, upfront payment, units or share of rent you have in mind. Developers read this before they propose, and you can still negotiate."
      errors={errors.desired_terms}
    />
  )
}

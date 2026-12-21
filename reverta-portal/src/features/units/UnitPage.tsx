import { ArrowLeft, ArrowRight } from 'lucide-react'
import { useState, type FormEvent, type ReactNode } from 'react'
import { Link, Navigate, useBlocker, useParams } from 'react-router'

import { fieldErrors, firstError } from '../../api/client'
import type { Deal, Unit } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { ChoiceCards, Field, Select, TextArea } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Skeleton } from '../../components/Skeleton'
import { PhotoManager } from '../../components/PhotoManager'
import { RemoveButton } from '../../components/RemoveButton'
import { UploadButton } from '../../components/UploadButton'
import { digits, formatDate, grouped } from '../../lib/format'
import { LoadedDeal } from '../deals/LoadedDeal'
import { Gallery } from '../properties/Gallery'
import type { Viewer } from '../proposals/proposal'
import { useAddUnitFile, useRemoveUnitFile, useSaveUnit, useUnitDetail } from './api'
import { FacilityList, FacilityPicker } from './Facilities'
import { TenantsCard } from './Tenants'
import { formatRent, rentCycles } from './unit'

const maxVideos = 3

export function UnitPage() {
  const { id, unitId } = useParams()

  return (
    <LoadedDeal id={Number(id)}>
      {(deal, viewer, other) => {
        const unit = deal.units.find((candidate) => candidate.id === Number(unitId))
        // Keyed, so going to the next unit starts a fresh form.
        return unit ? <UnitDetail key={unit.id} unit={unit} deal={deal} viewer={viewer} other={other} /> : <Navigate to={`/deals/${id}`} replace />
      }}
    </LoadedDeal>
  )
}

function UnitDetail({ unit, deal, viewer, other }: { unit: Unit; deal: Deal; viewer: Viewer; other: string }) {
  const manages = unit.manager_id === (viewer === 'owner' ? deal.owner_id : deal.developer_id)
  // Next and back go through the units this person sets up. In the other side's units, through all of them.
  const round = manages ? deal.units.filter(({ manager_id }) => manager_id === unit.manager_id) : deal.units
  const place = round.findIndex(({ id }) => id === unit.id)

  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={`/deals/${deal.id}`} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Back to {deal.property.title}
        </Link>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
          <h2 className="text-h3 wrap-anywhere md:text-h2">{unit.label}</h2>
          <span className={`rv-badge ${unit.listed_at ? 'rv-badge-success' : ''}`}>{unit.listed_at ? `Listed ${formatDate(unit.listed_at)}` : 'Not listed yet'}</span>
          {unit.for_owner && <span className="rv-badge rv-badge-info max-w-full">{viewer === 'owner' ? 'Yours' : `${other}’s`}</span>}
        </div>
        <p className="text-body-sm text-ink-muted wrap-anywhere">
          {unit.unit_type}. {manages ? 'You manage this unit.' : `${other} manages this unit.`}
        </p>
      </header>

      {/* Rent is what people come back for, so it comes before setting the unit up. */}
      <Tenants unitId={unit.id} manages={manages} />
      {manages ? <SetUp unit={unit} shared={deal.property.unit_facilities} /> : <AsOffered unit={unit} />}

      {round.length > 1 && (
        <nav aria-label="Other units" className="flex justify-between gap-3 border-t border-line pt-6">
          <Neighbour deal={deal} unit={round[place - 1]} back />
          <Neighbour deal={deal} unit={round[place + 1]} />
        </nav>
      )}
    </article>
  )
}

// Tenants load with the unit's own page, since the deal only carries each unit's current one.
function Tenants({ unitId, manages }: { unitId: number; manages: boolean }) {
  const detail = useUnitDetail(unitId)
  if (detail.data) return <TenantsCard unit={detail.data} manages={manages} />

  return (
    <section aria-label="Tenants" className="flex flex-col gap-3 rounded-md border border-line bg-surface p-5 md:p-6">
      <h3 className="text-h4">Tenants</h3>
      {detail.isError ? (
        <p role="alert" className="flex flex-wrap items-center gap-3 text-body-sm text-danger">
          The tenants didn’t load.
          <button type="button" onClick={() => detail.refetch()} className="rv-btn h-11 md:h-10">
            Try again
          </button>
        </p>
      ) : (
        <Skeleton className="h-24 rounded-md" />
      )}
    </section>
  )
}

function Neighbour({ deal, unit, back = false }: { deal: Deal; unit?: Unit; back?: boolean }) {
  if (!unit) return <span />

  return (
    <Link to={`/deals/${deal.id}/units/${unit.id}`} className="rv-btn h-11 min-w-0 md:h-10">
      {back && <ArrowLeft size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />}
      <span className="sr-only">{back ? 'Previous unit:' : 'Next unit:'}</span>
      <span className="truncate">{unit.label}</span>
      {!back && <ArrowRight size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />}
    </Link>
  )
}

function Card({ title, intro, children }: { title: string; intro?: string; children: ReactNode }) {
  return (
    <section aria-label={title} className="flex min-w-0 flex-col gap-5 rounded-md border border-line bg-surface p-5 md:p-6">
      <div className="flex flex-col gap-1">
        <h3 className="text-h4">{title}</h3>
        {intro && <p className="text-body-sm text-ink-muted">{intro}</p>}
      </div>
      {children}
    </section>
  )
}

// For whoever manages the unit.
function SetUp({ unit, shared }: { unit: Unit; shared: string[] }) {
  return (
    <>
      <DetailsForm unit={unit} shared={shared} />
      <Card title="Photos" intro="These save as you add them.">
        <PhotoManager
          photos={unit.photos}
          holder="unit"
          coverNote="The first is the cover."
          uploadPhoto={useAddUnitFile(unit.id, 'photo')}
          removePhoto={useRemoveUnitFile(unit.id, 'photo')}
        />
      </Card>
      <Videos unit={unit} />
    </>
  )
}

const toDraft = (unit: Unit) => ({
  label: unit.label,
  description: unit.description ?? '',
  rent: unit.rent_kobo === null ? '' : String(Math.round(unit.rent_kobo / 100)),
  cycle: unit.rent_cycle,
  facilities: unit.own_facilities ? unit.facilities : null,
})

function DetailsForm({ unit, shared }: { unit: Unit; shared: string[] }) {
  const [saved, setSaved] = useState(() => toDraft(unit))
  const [draft, setDraft] = useState(saved)
  const [missing, setMissing] = useState<string | null>(null)
  const save = useSaveUnit(unit.id)
  const errors = fieldErrors(save.error)
  const changed = JSON.stringify(draft) !== JSON.stringify(saved)
  const blocker = useBlocker(changed)
  const facilityError = Object.entries(errors).find(([field]) => field.startsWith('facilities'))?.[1][0]

  function set(change: Partial<typeof draft>) {
    setDraft((d) => ({ ...d, ...change }))
    setMissing(null)
    if (save.error || save.isSuccess) save.reset()
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (!draft.label.trim()) return setMissing('Give the unit a name.')
    if (draft.rent === '0') return

    save.mutate(
      {
        label: draft.label,
        description: draft.description,
        rent_kobo: draft.rent ? Number(draft.rent) * 100 : null,
        rent_cycle: draft.cycle,
        facilities: draft.facilities,
      },
      {
        onSuccess: (fresh) => {
          setSaved(toDraft(fresh))
          setDraft(toDraft(fresh))
        },
      },
    )
  }

  return (
    <form onSubmit={onSubmit} noValidate>
      <Card title="Details">
        <div className="grid gap-5 md:grid-cols-2">
          <div className="md:col-span-2">
            <Field
              label="Name"
              value={draft.label}
              maxLength={120}
              onChange={(event) => set({ label: event.target.value })}
              hint="What tenants will see. Change it from the placeholder if you like."
              errors={missing ? [missing] : errors.label}
            />
          </div>
          <Field
            label="Rent"
            prefix="₦"
            inputMode="numeric"
            value={grouped(draft.rent)}
            onChange={(event) => set({ rent: digits(event.target.value, 11) })}
            placeholder="1,500,000"
            className="rv-figure"
            hint="Leave it empty if you haven’t decided."
            errors={draft.rent === '0' ? ['Enter a rent above zero, or leave it empty.'] : errors.rent_kobo}
          />
          <Select label="How often" value={draft.cycle} options={rentCycles} onChange={(event) => set({ cycle: event.target.value as Unit['rent_cycle'] })} errors={errors.rent_cycle} />
          <div className="md:col-span-2">
            <TextArea
              label="Description"
              optional
              value={draft.description}
              maxLength={5000}
              rows={5}
              onChange={(event) => set({ description: event.target.value })}
              placeholder="Two bedrooms on the second floor, facing the street, with a large sitting room."
              errors={errors.description}
            />
          </div>
        </div>

        <ChoiceCards
          legend="Facilities"
          name="facilities"
          choices={[
            { value: 'building', label: 'Same as the building', detail: 'Follows the list every unit shares.' },
            { value: 'own', label: 'This unit’s own list', detail: 'Starts from the building’s. Add or remove any.' },
          ]}
          value={draft.facilities ? 'own' : 'building'}
          onChange={(choice) => set({ facilities: choice === 'own' ? (draft.facilities ?? shared) : null })}
        />
        {draft.facilities ? (
          <FacilityPicker value={draft.facilities} onChange={(facilities) => set({ facilities })} error={facilityError} />
        ) : shared.length > 0 ? (
          <FacilityList facilities={shared} />
        ) : (
          <p className="text-body-sm text-ink-muted">The building has no facilities listed yet.</p>
        )}

        <FormError error={save.error} />
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-t border-line pt-5">
          <button type="submit" disabled={save.isPending || !changed} className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10">
            {save.isPending ? 'Saving…' : 'Save details'}
          </button>
          <p role="status" className="text-body-sm text-ink-muted">
            {changed ? 'You have unsaved changes.' : save.isSuccess ? 'Saved.' : ''}
          </p>
        </div>
      </Card>

      <ConfirmDialog
        title="Leave without saving?"
        open={blocker.state === 'blocked'}
        onClose={() => blocker.reset?.()}
        onConfirm={() => blocker.proceed?.()}
        confirmLabel="Leave"
        cancelLabel="Stay"
        busy={false}
        error={null}
      >
        Your changes to {saved.label} aren’t saved.
      </ConfirmDialog>
    </form>
  )
}

function Videos({ unit }: { unit: Unit }) {
  const [problem, setProblem] = useState<string | null>(null)
  const add = useAddUnitFile(unit.id, 'video')
  const remove = useRemoveUnitFile(unit.id, 'video')
  const full = unit.videos.length >= maxVideos

  return (
    <Card title="Videos" intro={`MP4, MOV or WebM, up to 100 MB each. Up to ${maxVideos} videos. These save as you add them.`}>
      {unit.videos.length > 0 && (
        <ul className="grid gap-3 sm:grid-cols-2">
          {unit.videos.map((video) => {
            const removing = remove.isPending && remove.variables === video.key
            return (
              <li key={video.key} className={`flex min-w-0 flex-col overflow-hidden rounded-sm border border-line bg-bg ${removing ? 'opacity-50' : ''}`}>
                <video src={video.url} controls preload="metadata" aria-label={video.original_name} className="aspect-video w-full bg-black" />
                <span className="flex min-h-11 items-center gap-1 pl-3">
                  <span className="min-w-0 flex-1 truncate text-caption" title={video.original_name}>
                    {video.original_name}
                  </span>
                  <RemoveButton name={video.original_name} busy={removing} disabled={remove.isPending} onClick={() => remove.mutate(video.key)} />
                </span>
              </li>
            )
          })}
        </ul>
      )}
      {(problem ?? remove.error) && (
        <p role="alert" className="text-body-sm text-danger">
          {problem ?? firstError(remove.error)}
        </p>
      )}
      <UploadButton
        kind="video"
        label={full ? 'This unit has the most videos it can hold' : 'Add a video'}
        about={`of ${unit.label}`}
        disabled={full}
        upload={(file, onProgress) => add.mutateAsync({ file, onProgress })}
        onError={setProblem}
        className="h-11 justify-center max-sm:w-full sm:w-fit md:h-10"
      />
    </Card>
  )
}

// For the other side of the deal: everything about the unit, with nothing to change.
function AsOffered({ unit }: { unit: Unit }) {
  return (
    <>
      {unit.photos.length > 0 && <Gallery photos={unit.photos} title={unit.label} />}
      <Card title="Details">
        <p className={`text-h3 rv-figure ${unit.rent_kobo === null ? 'text-ink-muted' : ''}`}>{formatRent(unit)}</p>
        <p className="text-body whitespace-pre-line wrap-anywhere">{unit.description ?? <span className="text-ink-muted">No description yet.</span>}</p>
        {unit.facilities.length > 0 && <FacilityList facilities={unit.facilities} />}
      </Card>
      {unit.videos.length > 0 && (
        <Card title="Videos">
          <ul className="grid gap-3 sm:grid-cols-2">
            {unit.videos.map((video) => (
              <li key={video.key}>
                <video src={video.url} controls preload="metadata" aria-label={video.original_name} className="aspect-video w-full rounded-sm bg-black" />
              </li>
            ))}
          </ul>
        </Card>
      )}
    </>
  )
}

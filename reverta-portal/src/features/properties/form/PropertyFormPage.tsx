import { ArrowLeft, ArrowRight, Building2, Check, LoaderCircle, Lock } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link, useLocation, useNavigate, useParams, useSearchParams } from 'react-router'

import { ApiError, fieldErrors } from '../../../api/client'
import type { Property } from '../../../api/types'
import { EmptyState } from '../../../components/EmptyState'
import { FormError } from '../../../components/FormError'
import { Skeleton } from '../../../components/Skeleton'
import { StatusBadge } from '../../../components/StatusBadge'
import { Stepper } from '../../../components/Stepper'
import { useProperty, useSaveProperty } from '../api'
import { check, emptyDraft, fromProperty, stepWithErrors, toInput, type Draft, type Errors, type FieldStep } from './draft'
import { DocumentsStep } from './DocumentsStep'
import { DetailsStep, LocationStep, TermsStep } from './FieldSteps'
import { PhotosStep } from './PhotosStep'

const steps = [
  { key: 'details', label: 'Details', title: 'About the property', intro: 'What developers see first when they find your listing.' },
  { key: 'location', label: 'Location', title: 'Location', intro: 'Where the property is. Developers filter by state and city.' },
  { key: 'terms', label: 'Desired terms', title: 'Desired terms', intro: 'What you hope to agree with a developer.' },
  { key: 'photos', label: 'Photos', title: 'Photos', intro: 'Listings with clear photos get more proposals. Show the whole site, the frontage and the street.' },
  { key: 'documents', label: 'Title documents', title: 'Title documents', intro: 'Reverta checks these before developers can see your listing.' },
] as const

type StepKey = (typeof steps)[number]['key']
const isFieldStep = (step: StepKey): step is FieldStep => step === 'details' || step === 'location' || step === 'terms'
const next = (step: StepKey) => steps[steps.findIndex((s) => s.key === step) + 1]?.key
const previous = (step: StepKey) => steps[steps.findIndex((s) => s.key === step) - 1]?.key

export function NewPropertyPage() {
  return <PropertyForm />
}

export function EditPropertyPage() {
  const id = Number(useParams().id)
  const property = useProperty(id)

  if (property.isPending) return <FormSkeleton />
  if (property.isError) {
    const missing = property.error instanceof ApiError && property.error.status === 404
    return (
      <EmptyState
        icon={Building2}
        title={missing ? 'We couldn’t find that listing' : 'The listing didn’t load'}
        action={
          <Link to="/owner/properties" className="rv-btn">
            Back to my properties
          </Link>
        }
      >
        {missing ? 'It may have been removed, or the link is wrong.' : 'Check your connection and refresh the page.'}
      </EmptyState>
    )
  }
  if (property.data.status !== 'listed') {
    return (
      <EmptyState
        icon={Lock}
        title="This listing can no longer be edited"
        action={
          <Link to={`/owner/properties/${id}`} className="rv-btn">
            Back to the listing
          </Link>
        }
      >
        {property.data.status === 'in_talks'
          ? `You’ve accepted a proposal on ${property.data.title}, so its details are fixed while you settle the agreement.`
          : `${property.data.title} is in a deal, so its details are fixed for the length of the agreement.`}
      </EmptyState>
    )
  }

  return <PropertyForm property={property.data} />
}

function PropertyForm({ property }: { property?: Property }) {
  const navigate = useNavigate()
  const location = useLocation()
  const [params, setParams] = useSearchParams()
  const save = useSaveProperty(property?.id)

  const editing = property !== undefined
  // An owner who just saved a new listing is still finishing it, even though the URL is now the edit page.
  const finishing = editing && location.state?.created === true
  // Where leaving the form goes: the listing once there is one, the list before that.
  const home = property ? `/owner/properties/${property.id}` : '/owner/properties'

  const [newStep, setNewStep] = useState<StepKey>('details')
  const [reached, setReached] = useState(0)
  const paramStep = steps.find((s) => s.key === params.get('step'))?.key
  const step: StepKey = editing ? (paramStep ?? 'details') : newStep

  const [saved, setSaved] = useState<Draft>(() => (property ? fromProperty(property) : emptyDraft))
  const [draft, setDraft] = useState<Draft>(saved)
  const [checked, setChecked] = useState<Errors>({})
  const errors: Errors = { ...fieldErrors(save.error), ...checked }
  const dirty = JSON.stringify(draft) !== JSON.stringify(saved)

  const heading = useRef<HTMLHeadingElement>(null)
  const firstRender = useRef(true)
  useEffect(() => {
    if (firstRender.current) {
      firstRender.current = false
      return
    }
    window.scrollTo({ top: 0 })
    heading.current?.focus()
  }, [step])

  function go(to: StepKey) {
    setChecked({})
    if (editing) setParams({ step: to }, { replace: true, state: location.state })
    else {
      setNewStep(to)
      setReached((r) => Math.max(r, steps.findIndex((s) => s.key === to)))
    }
  }

  function set<K extends keyof Draft>(field: K, value: Draft[K]) {
    setDraft((d) => ({ ...d, [field]: value }))
    setChecked((c) => ({ ...c, [field]: undefined }))
    save.reset()
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (!isFieldStep(step)) return

    const problems = check(step, draft)
    if (Object.keys(problems).length) {
      setChecked(problems)
      return
    }

    const following = next(step)!
    // A new listing is saved once, after the last field step; an existing one saves whenever it changes.
    if (!editing && step !== 'terms') return go(following)
    if (editing && !dirty) return go(following)

    save.mutate(toInput(draft), {
      onSuccess: (property) => {
        setSaved(draft)
        if (editing) go(following)
        else navigate(`/owner/properties/${property.id}/edit?step=photos`, { replace: true, state: { created: true } })
      },
      onError: (error) => {
        const back = stepWithErrors(fieldErrors(error))
        if (back && back !== step) go(back)
      },
    })
  }

  function finish() {
    navigate(home)
  }

  const meta = steps.find((s) => s.key === step)!
  const stepIndex = steps.findIndex((s) => s.key === step)
  const isLast = step === 'documents'

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <Link to={home} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          {property ? 'Back to the listing' : 'My properties'}
        </Link>
        {property && (
          <div className="flex flex-wrap items-center gap-3">
            <p className="text-h4">{property.title}</p>
            <StatusBadge value={property.title_status} prefix="Title" />
          </div>
        )}
      </div>

      <div className="grid gap-6 md:grid-cols-[200px_1fr] md:gap-10">
        <Stepper
          steps={[...steps]}
          current={step}
          done={(key) => {
            const i = steps.findIndex((s) => s.key === key)
            if (!editing) return i < reached
            if (key === 'photos') return property.photos.length > 0
            if (key === 'documents') return (property.documents ?? []).length > 0
            return true
          }}
          canOpen={(key) => editing || steps.findIndex((s) => s.key === key) <= reached}
          onOpen={(key) => go(key as StepKey)}
        />

        <form onSubmit={submit} noValidate className="flex min-w-0 flex-col rounded-md border border-line bg-surface">
          <header className="flex flex-col gap-1 border-b border-line p-4 md:p-6">
            <h2 ref={heading} tabIndex={-1} className="text-h3 focus:outline-none">
              {meta.title}
              {step === 'terms' && <span className="text-body font-normal text-ink-muted"> (optional)</span>}
            </h2>
            <p className="text-body-sm text-ink-muted">{meta.intro}</p>
          </header>

          <div className="flex flex-col gap-6 p-4 md:p-6">
            <FormError error={save.error} />
            {step === 'details' && <DetailsStep draft={draft} errors={errors} set={set} />}
            {step === 'location' && (
              <LocationStep draft={draft} errors={errors} set={set} titleVerified={property?.title_status === 'verified'} />
            )}
            {step === 'terms' && <TermsStep draft={draft} errors={errors} set={set} />}
            {step === 'photos' && property && <PhotosStep property={property} />}
            {step === 'documents' && property && <DocumentsStep property={property} editing={!finishing} />}
          </div>

          <footer className="flex flex-col-reverse gap-3 border-t border-line p-4 sm:flex-row sm:items-center sm:justify-between md:px-6">
            {stepIndex > 0 ? (
              <button type="button" className="rv-btn justify-center" onClick={() => go(previous(step)!)}>
                <ArrowLeft size={20} strokeWidth={1.5} aria-hidden="true" />
                Back
              </button>
            ) : (
              <Link to={home} className="rv-btn rv-btn-ghost justify-center">
                Cancel
              </Link>
            )}

            <div className="flex flex-col-reverse items-stretch gap-3 sm:flex-row sm:items-center">
              {editing && isFieldStep(step) && dirty && <span className="text-center text-body-sm text-ink-muted">Unsaved changes</span>}
              <PrimaryAction
                pending={save.isPending}
                onFinish={isLast ? finish : undefined}
                onNext={!isFieldStep(step) && !isLast ? () => go(next(step)!) : undefined}
              >
                {isLast
                  ? finishing
                    ? 'Finish listing'
                    : 'Done'
                  : !isFieldStep(step)
                    ? 'Continue'
                    : !editing && step === 'terms'
                      ? 'Save listing'
                      : editing && dirty
                        ? 'Save and continue'
                        : 'Continue'}
              </PrimaryAction>
            </div>
          </footer>
        </form>
      </div>
    </div>
  )
}

// The one primary button: submits the field steps, moves through the upload steps, and finishes on the last.
function PrimaryAction({ pending, onFinish, onNext, children }: { pending: boolean; onFinish?: () => void; onNext?: () => void; children: ReactNode }) {
  const onClick = onFinish ?? onNext
  const Icon = onFinish ? Check : ArrowRight

  return (
    <button
      type={onClick ? 'button' : 'submit'}
      onClick={onClick}
      disabled={pending}
      className="rv-btn rv-btn-primary justify-center"
    >
      {pending ? 'Saving…' : children}
      {pending ? (
        <LoaderCircle size={20} strokeWidth={1.5} aria-hidden="true" className="animate-spin" />
      ) : (
        <Icon size={20} strokeWidth={1.5} aria-hidden="true" />
      )}
    </button>
  )
}

function FormSkeleton() {
  return (
    <div role="status" aria-label="Loading the listing" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-32" />
      <div className="grid gap-6 md:grid-cols-[200px_1fr] md:gap-10">
        <div className="hidden flex-col gap-6 md:flex">
          {steps.map((s) => (
            <Skeleton key={s.key} className="h-8 w-36" />
          ))}
        </div>
        <div className="flex flex-col gap-6 rounded-md border border-line bg-surface p-6">
          <Skeleton className="h-7 w-48" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-10 w-1/2" />
        </div>
      </div>
    </div>
  )
}

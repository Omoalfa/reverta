import { Check, ChevronDown, RotateCcw, Send } from 'lucide-react'
import { useState, type ReactNode } from 'react'

import { firstError } from '../../api/client'
import type { Deal, Milestone } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Notice } from '../../components/Notice'
import { UploadButton } from '../../components/UploadButton'
import { formatDate, formatDay, plural } from '../../lib/format'
import { NoteDialog } from '../proposals/NoteDialog'
import type { Viewer } from '../proposals/proposal'
import { isOverdue } from './agreement'
import { useAddEvidence, useApproveMilestone, useRemoveEvidence, useReturnMilestone, useSubmitMilestone } from './api'
import { Evidence } from './Evidence'

// The build, stage by stage. One milestone is open at a time: the developer shows it's finished, then the owner answers.
export function ProgressCard({ deal, viewer, other }: { deal: Deal; viewer: Viewer; other: string }) {
  const { milestones } = deal
  if (milestones.length === 0) return null

  const approved = milestones.filter(({ status }) => status === 'approved').length
  const current = milestones.find(({ status }) => status !== 'approved')

  return (
    <section aria-label="Construction progress" className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:p-6">
      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
          <h3 className="text-h4">Construction progress</h3>
          <p className="text-body-sm text-ink-muted rv-figure">
            {approved} of {plural(milestones.length, 'milestone')} approved
          </p>
        </div>
        <div aria-hidden="true" className="h-2 overflow-hidden rounded-pill bg-line">
          <div className="h-full rounded-pill bg-primary transition-[width]" style={{ width: `${(approved / milestones.length) * 100}%` }} />
        </div>
      </div>

      <ol className="flex flex-col">
        {milestones.map((milestone, i) => (
          <li key={milestone.id} className="relative grid grid-cols-[2rem_minmax(0,1fr)] gap-x-3 gap-y-3 pb-6 last:pb-0">
            {i < milestones.length - 1 && <span aria-hidden="true" className="absolute top-9 bottom-1 left-4 w-px bg-line max-sm:hidden" />}
            <span
              aria-hidden="true"
              className={`grid size-8 place-items-center rounded-pill text-label rv-figure ${
                milestone.status === 'approved' ? 'bg-success-soft text-success' : milestone === current ? 'bg-primary text-on-primary' : 'bg-bg text-ink-muted'
              }`}
            >
              {milestone.status === 'approved' ? <Check size={16} strokeWidth={2} /> : i + 1}
            </span>
            <Heading milestone={milestone} viewer={viewer} other={other} />
            {milestone === current ? (
              <Body>
                {milestone.status === 'submitted' ? (
                  <Submitted milestone={milestone} viewer={viewer} other={other} last={i === milestones.length - 1} />
                ) : viewer === 'developer' ? (
                  <Working milestone={milestone} other={other} days={deal.milestone_days} />
                ) : (
                  <Awaiting milestone={milestone} other={other} />
                )}
              </Body>
            ) : (
              milestone.status === 'approved' && (
                <Body>
                  <Approved milestone={milestone} viewer={viewer} other={other} />
                </Body>
              )
            )}
          </li>
        ))}
      </ol>
    </section>
  )
}

function Heading({ milestone, viewer, other }: { milestone: Milestone; viewer: Viewer; other: string }) {
  const { name, due_date, status } = milestone
  const [text, tone] =
    status === 'approved'
      ? ['Approved', 'rv-badge-success']
      : status === 'submitted'
        ? viewer === 'owner'
          ? ['Waiting for you', 'rv-badge-warning']
          : [`With ${other}`, 'rv-badge-info']
        : isOverdue(milestone)
          ? ['Overdue', 'rv-badge-danger']
          : ['', '']

  return (
    <div className="flex min-h-8 min-w-0 flex-wrap items-center justify-between gap-x-6 gap-y-1">
      <span className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
        <span className="min-w-0 text-label wrap-anywhere">{name}</span>
        {text && <span className={`rv-badge max-w-full ${tone}`}>{text}</span>}
      </span>
      <span className="text-body-sm text-ink-muted rv-figure">Due {formatDay(due_date)}</span>
    </div>
  )
}

// On a phone, pictures and buttons need the whole width.
function Body({ children }: { children: ReactNode }) {
  return <div className="col-span-2 flex min-w-0 flex-col gap-4 text-body-sm sm:col-span-1 sm:col-start-2">{children}</div>
}

function Working({ milestone, other, days }: { milestone: Milestone; other: string; days: number }) {
  const { id, name, evidence, note, return_note } = milestone
  const [problem, setProblem] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState<number | null>(null)
  const add = useAddEvidence(id)
  const remove = useRemoveEvidence(id)
  const submit = useSubmitMilestone()

  return (
    <>
      {return_note && (
        <Notice tone="danger">
          {other} sent this back: “{return_note}”
        </Notice>
      )}
      <p className="text-ink-muted">
        {return_note ? 'Put it right, update the files and submit it again. ' : 'When it’s finished, show it with photos or documents. '}
        {other} sees them once you submit.
      </p>
      <Evidence files={evidence} remove={remove} />
      {(problem ?? remove.error) && (
        <p role="alert" className="text-danger">
          {problem ?? firstError(remove.error)}
        </p>
      )}
      <div className="flex flex-wrap gap-3">
        <UploadButton
          label={evidence.length ? 'Add more' : 'Add photos or documents'}
          about={`for ${name}`}
          multiple
          upload={(file, onProgress) => add.mutateAsync({ file, onProgress })}
          onError={setProblem}
          className="h-11 justify-center max-sm:w-full md:h-10"
        />
        <button
          type="button"
          disabled={evidence.length === 0}
          onClick={() => {
            submit.reset()
            setSubmitting(id)
          }}
          className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10"
        >
          <Send size={20} strokeWidth={1.5} aria-hidden="true" />
          Submit
        </button>
      </div>

      <NoteDialog
        title={`Submit “${name}”?`}
        version={submitting}
        onClose={() => setSubmitting(null)}
        answer={submit}
        label="Anything to add?"
        placeholder={note ?? 'The inspector came on Tuesday and passed it.'}
        hint={`${other} has ${plural(days, 'day')} to approve it or send it back. Without an answer, it counts as approved. You can’t change the files until then.`}
        submitLabel="Submit"
      />
    </>
  )
}

function Awaiting({ milestone: { return_note }, other }: { milestone: Milestone; other: string }) {
  return (
    <p className="text-ink-muted wrap-anywhere">
      {return_note ? `You sent this back: “${return_note}” You’ll get a notification when ${other} submits it again.` : `${other} is working on this. You’ll get a notification when it’s ready to check.`}
    </p>
  )
}

function Submitted({ milestone, viewer, other, last }: { milestone: Milestone; viewer: Viewer; other: string; last: boolean }) {
  const { id, name, evidence, note, review_by, submitted_at } = milestone
  const [approving, setApproving] = useState(false)
  const [returning, setReturning] = useState<number | null>(null)
  const approve = useApproveMilestone()
  const sendBack = useReturnMilestone()
  const owner = viewer === 'owner'
  const by = review_by ? formatDate(review_by) : ''

  return (
    <>
      <p className="text-ink-muted">
        {owner
          ? `${other} submitted this on ${formatDate(submitted_at!)}. Answer by ${by}, or it counts as approved.`
          : `You submitted this on ${formatDate(submitted_at!)}. If ${other} doesn’t answer by ${by}, it counts as approved.`}
      </p>
      {note && <blockquote className="border-l-2 border-line pl-3 text-body whitespace-pre-line wrap-anywhere">{note}</blockquote>}
      <Evidence files={evidence} />

      {owner && (
        <div className="flex flex-wrap gap-3">
          <button
            type="button"
            onClick={() => {
              approve.reset()
              setApproving(true)
            }}
            className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10"
          >
            <Check size={20} strokeWidth={1.5} aria-hidden="true" />
            Approve
          </button>
          <button
            type="button"
            onClick={() => {
              sendBack.reset()
              setReturning(id)
            }}
            className="rv-btn h-11 justify-center max-sm:w-full md:h-10"
          >
            <RotateCcw size={20} strokeWidth={1.5} aria-hidden="true" />
            Send back
          </button>
        </div>
      )}

      <ConfirmDialog
        title={`Approve “${name}”?`}
        open={approving}
        onClose={() => setApproving(false)}
        onConfirm={() => approve.mutate(id, { onSuccess: () => setApproving(false) })}
        confirmLabel={approve.isPending ? 'Approving…' : 'Approve'}
        cancelLabel="Not yet"
        tone="primary"
        busy={approve.isPending}
        error={approve.error}
      >
        You can’t undo this, and no money moves.{' '}
        {last ? `It’s the last milestone, so ${other} can then start letting the building.` : `${other} then goes on to the next milestone.`}
      </ConfirmDialog>
      <NoteDialog
        title={`Send back “${name}”?`}
        version={returning}
        onClose={() => setReturning(null)}
        answer={sendBack}
        label="What has to be put right?"
        placeholder="The photos don’t show the back of the building."
        hint={`${other} will see this, and submits it again when it’s done.`}
        required="Say what to put right, so they know what to do."
        submitLabel="Send back"
      />
    </>
  )
}

function Approved({ milestone: { approved_at, auto_approved, evidence, note }, viewer, other }: { milestone: Milestone; viewer: Viewer; other: string }) {
  const when = formatDate(approved_at!)
  const how = auto_approved
    ? `Counted as approved on ${when}, after ${viewer === 'owner' ? 'your' : `${other}’s`} time to answer ran out.`
    : `${viewer === 'owner' ? 'You' : other} approved this on ${when}.`

  return (
    <details className="group flex flex-col gap-3">
      <summary className="flex min-h-11 cursor-pointer list-none items-center justify-between gap-3 text-ink-muted hover:text-primary md:min-h-0 [&::-webkit-details-marker]:hidden">
        <span>{how}</span>
        <span className="flex shrink-0 items-center gap-1">
          <span className="sr-only sm:not-sr-only">Evidence</span>
          <ChevronDown size={20} strokeWidth={1.5} aria-hidden="true" className="transition-transform group-open:rotate-180" />
        </span>
      </summary>
      <div className="flex flex-col gap-3 pt-3">
        {note && <blockquote className="border-l-2 border-line pl-3 text-body whitespace-pre-line wrap-anywhere">{note}</blockquote>}
        <Evidence files={evidence} />
      </div>
    </details>
  )
}

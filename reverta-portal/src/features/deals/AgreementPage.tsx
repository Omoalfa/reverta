import { ArrowLeft, ArrowRight, Check, FilePen, ScrollText } from 'lucide-react'
import { useState } from 'react'
import { Link, useParams } from 'react-router'

import type { Deal, DealSide } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Notice } from '../../components/Notice'
import { formatDay, formatNaira, plural } from '../../lib/format'
import { NoteDialog } from '../proposals/NoteDialog'
import type { Viewer } from '../proposals/proposal'
import { TermsList } from '../proposals/TermsList'
import { UnitsCard } from '../units/UnitsCard'
import { canEndTalks, endOfTalks, stageOf, type Stage } from './agreement'
import { AgreementBadge } from './AgreementBadge'
import { AgreementDetail } from './AgreementDetail'
import { AgreementHistory } from './AgreementHistory'
import { useApproveAgreement, useEndTalks } from './api'
import { EscrowCard } from './EscrowCard'
import { LoadedDeal } from './LoadedDeal'
import { ProgressCard } from './ProgressCard'
import { SigningCard } from './SigningCard'

export function AgreementPage() {
  return (
    <LoadedDeal id={Number(useParams().id)}>
      {(deal, viewer, other) => <Agreement deal={deal} viewer={viewer} other={other} />}
    </LoadedDeal>
  )
}

function Agreement({ deal, viewer, other }: { deal: Deal; viewer: Viewer; other: string }) {
  const { agreement, property, proposal } = deal
  const stage = stageOf(deal, viewer)
  const back =
    viewer === 'owner'
      ? { to: `/owner/properties/${deal.property_id}`, label: 'Back to the property' }
      : { to: `/dev/proposals/${deal.proposal_id}`, label: 'Back to your proposal' }

  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={back.to} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          {back.label}
        </Link>
        <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-4">
          <div className="flex min-w-0 flex-col gap-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <h2 className="text-h3 wrap-anywhere md:text-h2">{property.title}</h2>
              <AgreementBadge deal={deal} stage={stage} other={other} />
            </div>
            <p className="text-body-sm text-ink-muted wrap-anywhere">
              Agreement with {other}, version {agreement.version}
            </p>
          </div>
          {deal.status === 'agreement' && <Actions deal={deal} stage={stage} viewer={viewer} other={other} />}
        </div>
      </header>

      <Standing deal={deal} stage={stage} viewer={viewer} other={other} />
      <UnitsCard deal={deal} viewer={viewer} other={other} />
      <ProgressCard deal={deal} viewer={viewer} other={other} />
      <EscrowCard deal={deal} stage={stage} viewer={viewer} other={other} />
      <SigningCard deal={deal} viewer={viewer} other={other} />

      <div className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <div className="flex min-w-0 flex-col gap-8">
          <Link
            to={`/deals/${deal.id}/document`}
            className="flex items-center gap-4 rounded-md border border-line bg-surface p-4 transition-colors hover:border-primary"
          >
            <span className="grid size-10 shrink-0 place-items-center rounded-sm bg-primary-soft text-primary">
              <ScrollText size={20} strokeWidth={1.5} aria-hidden="true" />
            </span>
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="text-label">Read the full agreement</span>
              <span className="text-body-sm text-ink-muted">{stage === 'signed' ? 'Every clause, exactly as you both signed it.' : 'Every clause you’ll both sign, with what you settle below filled in.'}</span>
            </span>
            <ArrowRight size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-ink-muted" />
          </Link>
          <AgreementDetail terms={agreement} leaseYears={proposal.lease_years} viewer={viewer} other={other} plan={stage !== 'signed'} />
          <AgreementHistory deal={deal} viewer={viewer} other={other} />
        </div>
        <aside aria-label="Accepted terms" className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:sticky md:top-22">
          <div className="flex flex-col gap-1">
            <h3 className="text-h4">Accepted terms</h3>
            <p className="text-body-sm text-ink-muted">Fixed when {viewer === 'owner' ? 'you' : 'the owner'} accepted the proposal.</p>
          </div>
          <TermsList
            terms={proposal}
            // Until a start date is chosen, the year is an estimate from when talks opened.
            from={new Date(agreement.commencement_date ?? agreement.history[0].at)}
            viewer={viewer}
          />
          <Contact side={viewer === 'owner' ? deal.developer : deal.owner} />
        </aside>
      </div>
    </article>
  )
}

// Only a binding deal shares these.
function Contact({ side }: { side: DealSide }) {
  if (!side.phone && !side.email) return null

  return (
    <div className="flex flex-col gap-1 border-t border-line pt-5 text-body-sm wrap-anywhere">
      <h3 className="text-label">Contact {side.name}</h3>
      {side.phone && (
        <a href={`tel:${side.phone}`} className="flex min-h-11 items-center text-primary hover:underline md:min-h-0">
          {side.phone}
        </a>
      )}
      {side.email && (
        <a href={`mailto:${side.email}`} className="flex min-h-11 items-center text-primary hover:underline md:min-h-0">
          {side.email}
        </a>
      )}
    </div>
  )
}

function Actions({ deal, stage, viewer, other }: { deal: Deal; stage: Stage; viewer: Viewer; other: string }) {
  const { agreement } = deal
  // Each dialog keeps the version on screen when it opened, so nobody agrees to one that arrived behind it.
  const [agreeing, setAgreeing] = useState<number | null>(null)
  const [ending, setEnding] = useState<number | null>(null)
  const approve = useApproveAgreement(deal.id)
  const end = useEndTalks(deal.id)

  return (
    <div className="flex flex-wrap gap-3 max-sm:w-full">
      {canEndTalks(deal, viewer) && (
        <button
          type="button"
          onClick={() => {
            end.reset()
            setEnding(agreement.version)
          }}
          className="rv-btn rv-btn-danger h-11 justify-center max-sm:flex-1 md:h-10"
        >
          End talks
        </button>
      )}
      {deal.documents.length === 0 && (
        <Link
          to={`/deals/${deal.id}/edit`}
          className={`rv-btn h-11 justify-center max-sm:flex-1 md:h-10 ${stage === 'undated' ? 'rv-btn-primary' : ''}`}
        >
          <FilePen size={20} strokeWidth={1.5} aria-hidden="true" />
          {stage === 'undated' ? 'Start the agreement' : 'Make changes'}
        </Link>
      )}
      {stage === 'mine' && (
        <button
          type="button"
          onClick={() => {
            approve.reset()
            setAgreeing(agreement.version)
          }}
          className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10"
        >
          <Check size={20} strokeWidth={1.5} aria-hidden="true" />
          Agree
        </button>
      )}

      <ConfirmDialog
        title={`Agree to version ${agreeing ?? agreement.version}?`}
        open={agreeing !== null}
        onClose={() => setAgreeing(null)}
        onConfirm={() => agreeing !== null && approve.mutate(agreeing, { onSuccess: () => setAgreeing(null) })}
        confirmLabel={approve.isPending ? 'Agreeing…' : 'Agree'}
        cancelLabel="Not yet"
        tone="primary"
        busy={approve.isPending}
        error={approve.error}
      >
        {agreement.commencement_date && (
          <span className="block text-ink">
            The lease starts on {formatDay(agreement.commencement_date)}, with {plural(agreement.milestones.length, 'milestone')} and{' '}
            {plural(agreement.responsibilities.length, 'responsibility', 'responsibilities')}.
          </span>
        )}
        <span className="mt-2 block">This isn’t signing. Nothing is binding until you and {other} sign the agreement.</span>
      </ConfirmDialog>

      <NoteDialog
        title={`End talks with ${other}?`}
        version={ending}
        onClose={() => setEnding(null)}
        answer={end}
        label="Why are you ending them?"
        placeholder="We can’t agree on a commencement date."
        hint={`${other} will see this. You can’t undo it: the proposal closes, and the property opens to developers again.${
          deal.escrow?.status === 'held' ? ` The ${formatNaira(deal.escrow.amount_kobo)} in escrow goes back to ${viewer === 'owner' ? other : 'your wallet'}.` : ''
        }`}
        required="Say why, so they know where things stand."
        submitLabel="End talks"
        danger
      />
    </div>
  )
}

// Where the agreement has got to and what happens next.
function Standing({ deal, stage, viewer, other }: { deal: Deal; stage: Stage; viewer: Viewer; other: string }) {
  switch (stage) {
    case 'undated':
      return (
        <Notice tone="info">
          Reverta has drafted a neutral starting point. Choose a commencement date, change anything you need to, and send it to {other}. They
          can do the same.
        </Notice>
      )
    case 'mine':
      return <Notice tone="info">{other} sent this version. Agree to it, or make your own changes and send it back.</Notice>
    case 'theirs':
      return <Notice tone="info">You’ve agreed to this version. You’ll get a notification when {other} agrees or sends changes.</Notice>
    case 'settled': {
      // Once a signed copy is here, the signing card says what happens next.
      if (deal.documents.length > 0) return null
      const unpaid = deal.proposal.upfront_payment_kobo > 0 && deal.escrow?.status !== 'held'
      const next = unpaid ? `${viewer === 'developer' ? 'you pay' : `${other} pays`} the upfront amount into escrow` : 'you both sign it on paper, with witnesses'
      return (
        <Notice tone="success">
          You’ve both agreed to this version. Next, {next}. Nothing is binding until you both sign. A change now needs you both to agree again.
        </Notice>
      )
    }
    case 'ended': {
      const ended = endOfTalks(deal, viewer, other)
      return (
        <Notice tone="info">
          {ended?.by ?? 'One side'} ended the talks. {ended?.reason}
        </Notice>
      )
    }
    case 'signed':
      return (
        <Notice tone="success">
          {deal.status === 'leasing'
            ? 'Every milestone is approved, so the building is ready to let.'
            : deal.status === 'construction'
              ? 'Construction is under way.'
              : 'You’ve both signed, so the deal is binding.'}
          {deal.lease_start && deal.lease_end && ` The lease runs from ${formatDay(deal.lease_start)} to ${formatDay(deal.lease_end)}.`}
        </Notice>
      )
  }
}

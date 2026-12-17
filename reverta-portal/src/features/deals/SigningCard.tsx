import { Check, Flag, PenLine, Undo2 } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'

import { firstError } from '../../api/client'
import type { Deal } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Notice } from '../../components/Notice'
import { RemoveButton } from '../../components/RemoveButton'
import { UploadButton } from '../../components/UploadButton'
import { formatDate, formatNaira } from '../../lib/format'
import { DocumentRow } from '../properties/DocumentRow'
import { NoteDialog } from '../proposals/NoteDialog'
import type { Viewer } from '../proposals/proposal'
import { isReadyToSign } from './agreement'
import { useConfirmOwnerSigning, useRemoveSignedCopy, useReportSignedCopy, useTakeBackSigning, useUploadSignedCopy } from './api'
import { ReleaseDialog } from './ReleaseDialog'

// Signing happens on paper. Here the owner uploads the signed copy and confirms, then the developer checks it and confirms too.
export function SigningCard({ deal, viewer, other }: { deal: Deal; viewer: Viewer; other: string }) {
  const { agreement, documents, status } = deal
  const ready = isReadyToSign(deal)

  if (status !== 'agreement') {
    if (status === 'cancelled' || documents.length === 0) return null
    return (
      <Card title="Signed agreement" intro="The signed copy both of you confirmed. Keep the paper original somewhere safe.">
        <Copies deal={deal} />
      </Card>
    )
  }
  // Files can outlast the moment, if the bank disputes the payment after the owner uploaded them.
  if (!ready && documents.length === 0) return null
  if (viewer === 'developer') return <DeveloperSide deal={deal} other={other} ready={ready} />

  return agreement.owner_signed_at ? <OwnerWaits deal={deal} other={other} /> : <OwnerSigns deal={deal} other={other} ready={ready} />
}

function OwnerSigns({ deal, other, ready }: { deal: Deal; other: string; ready: boolean }) {
  const { agreement, documents, id, proposal } = deal
  const [problem, setProblem] = useState<string | null>(null)
  const [confirming, setConfirming] = useState<number | null>(null)
  const upload = useUploadSignedCopy(id)
  const remove = useRemoveSignedCopy(id)
  const confirm = useConfirmOwnerSigning(id)

  return (
    <Card title="Sign the agreement" intro="Signing happens on paper. Then show it here.">
      {agreement.copy_problem && (
        <Notice tone="danger">
          Reverta cancelled your confirmation because the signed copy is wrong. {other} said: “{agreement.copy_problem}” Replace the copy and
          confirm again.
        </Notice>
      )}
      <ol className="flex flex-col gap-5">
        <Step number={1} title="Print it and sign">
          <p>
            <Link to={`/deals/${id}/document`} className="text-primary underline underline-offset-2">
              Print version {agreement.version}
            </Link>
            . You and {other} both sign, each in front of a witness who signs too.
          </p>
        </Step>
        <Step
          number={2}
          title="Upload the signed copy"
          action={
            ready && (
              <UploadButton
                label={documents.length ? 'Add another file' : 'Upload'}
                about="of the signed agreement"
                multiple
                upload={(file, onProgress) => upload.mutateAsync({ file, onProgress })}
                onError={setProblem}
                className="h-11 justify-center max-sm:w-full md:h-10"
              />
            )
          }
        >
          <p>One PDF, or a clear photo of every page. While a copy is here, the terms can’t change.</p>
          {(problem ?? remove.error) && (
            <p role="alert" className="text-danger">
              {problem ?? firstError(remove.error)}
            </p>
          )}
          <Copies deal={deal} remove={remove} />
        </Step>
        <Step
          number={3}
          title="Confirm that everyone signed"
          action={
            <button
              type="button"
              disabled={!ready || documents.length === 0}
              onClick={() => {
                confirm.reset()
                setConfirming(agreement.version)
              }}
              className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10"
            >
              <Check size={20} strokeWidth={1.5} aria-hidden="true" />
              Confirm signed
            </button>
          }
        >
          <p>
            {documents.length === 0 ? 'Upload the signed copy first. ' : ''}
            {other} then checks the copy and confirms last, which makes the deal binding.
          </p>
        </Step>
      </ol>

      <ConfirmDialog
        title="Has everyone signed?"
        open={confirming !== null}
        onClose={() => setConfirming(null)}
        onConfirm={() => confirming !== null && confirm.mutate(confirming, { onSuccess: () => setConfirming(null) })}
        confirmLabel={confirm.isPending ? 'Confirming…' : 'Yes, everyone signed'}
        cancelLabel="Not yet"
        tone="primary"
        busy={confirm.isPending}
        error={confirm.error}
      >
        <span className="block text-ink">
          You confirm that you, {other} and the witnesses signed version {confirming ?? agreement.version}, and that the copy shows every page.
        </span>
        <span className="mt-2 block">
          {other} is asked to check it and confirm.
          {proposal.upfront_payment_kobo > 0 && ` When they do, ${formatNaira(proposal.upfront_payment_kobo)} goes to your wallet.`} You can take this
          back until then.
        </span>
      </ConfirmDialog>
    </Card>
  )
}

function OwnerWaits({ deal, other }: { deal: Deal; other: string }) {
  const { agreement, id } = deal
  const [asking, setAsking] = useState(false)
  const takeBack = useTakeBackSigning(id)

  return (
    <Card
      title="You’ve confirmed the signing"
      intro={`Confirmed on ${formatDate(agreement.owner_signed_at!)}. ${other} checks the copy and confirms last, which makes the deal binding.`}
      action={
        <button
          type="button"
          onClick={() => {
            takeBack.reset()
            setAsking(true)
          }}
          className="rv-btn h-11 justify-center max-sm:w-full md:h-10"
        >
          <Undo2 size={20} strokeWidth={1.5} aria-hidden="true" />
          Take it back
        </button>
      }
    >
      {agreement.copy_reported_at && (
        <Notice tone="danger">
          {other} says something is wrong with the copy: “{agreement.copy_problem}” Reverta is looking into it. If they’re right, take your
          confirmation back and replace the copy.
        </Notice>
      )}
      <Copies deal={deal} />
      <ConfirmDialog
        title="Take back your confirmation?"
        open={asking}
        onClose={() => setAsking(false)}
        onConfirm={() => takeBack.mutate(undefined, { onSuccess: () => setAsking(false) })}
        confirmLabel={takeBack.isPending ? 'Taking it back…' : 'Take it back'}
        cancelLabel="Keep it"
        busy={takeBack.isPending}
        error={takeBack.error}
      >
        You can then replace the signed copy and confirm again. {other} will be told, and can’t confirm until you do.
      </ConfirmDialog>
    </Card>
  )
}

function DeveloperSide({ deal, other, ready }: { deal: Deal; other: string; ready: boolean }) {
  const { agreement, documents, id } = deal
  const [releasing, setReleasing] = useState<Deal | null>(null)
  const [reporting, setReporting] = useState<number | null>(null)
  const report = useReportSignedCopy(id)

  if (!agreement.owner_signed_at) {
    return (
      <Card title="Sign the agreement" intro={`Signing happens on paper. ${other} uploads the signed copy and confirms first, then you check it.`}>
        {agreement.copy_problem ? (
          <Notice tone="info">Reverta agreed that the signed copy is wrong. {other} has to replace it and confirm again.</Notice>
        ) : (
          <p className="text-body-sm text-ink-muted">
            <Link to={`/deals/${id}/document`} className="text-primary underline underline-offset-2">
              Print version {agreement.version}
            </Link>{' '}
            if you’re the one bringing it. You both sign, each in front of a witness who signs too.
          </p>
        )}
        {documents.length > 0 && <Copies deal={deal} />}
      </Card>
    )
  }

  return (
    <Card title="Check the signed copy" intro={`${other} confirmed the signing on ${formatDate(agreement.owner_signed_at)}. Your confirmation is the last step.`}>
      {agreement.copy_reported_at && (
        <Notice tone="info">
          You said: “{agreement.copy_problem}” Reverta is looking into it and will tell you what they find. If you’ve sorted it out since, you can
          still confirm.
        </Notice>
      )}
      <Copies deal={deal} />
      <div className="flex flex-col gap-2 text-body-sm text-ink-muted">
        <p>Open every file and make sure that:</p>
        <ul className="flex list-disc flex-col gap-1 pl-5">
          <li>every page is there and readable</li>
          <li>
            it’s{' '}
            <Link to={`/deals/${id}/document`} className="text-primary underline underline-offset-2">
              version {agreement.version}
            </Link>
            , with nothing changed by hand
          </li>
          <li>you, {other} and both witnesses signed it</li>
        </ul>
      </div>
      <div className="flex flex-wrap gap-3">
        <button type="button" disabled={!ready} onClick={() => setReleasing(deal)} className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10">
          <PenLine size={20} strokeWidth={1.5} aria-hidden="true" />
          Confirm the signing
        </button>
        {!agreement.copy_reported_at && (
          <button
            type="button"
            onClick={() => {
              report.reset()
              setReporting(agreement.version)
            }}
            className="rv-btn h-11 justify-center max-sm:w-full md:h-10"
          >
            <Flag size={20} strokeWidth={1.5} aria-hidden="true" />
            Something is wrong with it
          </button>
        )}
      </div>

      {releasing && <ReleaseDialog deal={releasing} other={other} onClose={() => setReleasing(null)} />}
      <NoteDialog
        title="What’s wrong with the signed copy?"
        version={reporting}
        onClose={() => setReporting(null)}
        answer={report}
        label="Tell Reverta what to look at"
        placeholder="Page 3 is missing."
        hint={`Reverta checks the copy, and ${other} sees what you write. If it’s wrong, their confirmation is cancelled and they have a limited time to replace it.`}
        required="Say what’s wrong, so Reverta knows where to look."
        submitLabel="Send to Reverta"
      />
    </Card>
  )
}

function Copies({ deal: { documents }, remove }: { deal: Deal; remove?: ReturnType<typeof useRemoveSignedCopy> }) {
  if (documents.length === 0) return null

  return (
    <ul className="flex flex-col gap-2 text-ink">
      {documents.map((document) => {
        const removing = remove?.isPending === true && remove.variables === document.key
        return (
          <DocumentRow key={document.key} document={document} busy={removing}>
            {remove && (
              <RemoveButton name={document.original_name} busy={removing} disabled={remove.isPending} onClick={() => remove.mutate(document.key)} />
            )}
          </DocumentRow>
        )
      })}
    </ul>
  )
}

function Step({ number, title, action, children }: { number: number; title: string; action?: ReactNode; children: ReactNode }) {
  return (
    <li className="grid grid-cols-[2rem_minmax(0,1fr)] gap-x-3 gap-y-3">
      <span aria-hidden="true" className="grid size-8 place-items-center rounded-pill bg-primary-soft text-label text-primary rv-figure">
        {number}
      </span>
      <div className="flex min-w-0 flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <h4 className="text-label">{title}</h4>
        {action}
      </div>
      {/* On a phone, files need the whole width. */}
      <div className="col-span-2 flex min-w-0 flex-col gap-3 text-body-sm text-ink-muted wrap-anywhere sm:col-span-1 sm:col-start-2">{children}</div>
    </li>
  )
}

function Card({ title, intro, action, children }: { title: string; intro: string; action?: ReactNode; children: ReactNode }) {
  return (
    <section aria-label="Signing" className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:p-6">
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div className="flex min-w-0 flex-1 basis-72 flex-col gap-1">
          <h3 className="text-h4">{title}</h3>
          <p className="text-body-sm text-ink-muted wrap-anywhere">{intro}</p>
        </div>
        {action}
      </div>
      {children}
    </section>
  )
}

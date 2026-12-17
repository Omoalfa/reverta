import { ArrowLeft, Printer, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'

import type { Deal, AgreementDocument } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { Notice } from '../../components/Notice'
import { Skeleton } from '../../components/Skeleton'
import { stageOf, type Stage } from './agreement'
import { useAgreementDocument } from './api'
import { LoadedDeal } from './LoadedDeal'

// The agreement written out in full, to read, take to a lawyer and print.
export function DocumentPage() {
  return <LoadedDeal id={Number(useParams().id)}>{(deal, viewer) => <FullAgreement deal={deal} stage={stageOf(deal, viewer)} />}</LoadedDeal>
}

function FullAgreement({ deal, stage }: { deal: Deal; stage: Stage }) {
  const { version } = deal.agreement
  const signed = stage === 'signed'
  const settled = stage === 'settled'
  const document = useAgreementDocument(deal.id, version)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 print:hidden">
        <Link to={`/deals/${deal.id}`} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Back to the agreement
        </Link>
        <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-4">
          <div className="flex min-w-0 flex-col gap-1">
            <h2 className="text-h3 wrap-anywhere">{deal.property.title}</h2>
            <p className="text-body-sm text-ink-muted">{signed ? `Version ${version}, the text you both signed.` : `Written from version ${version}. Changes to the agreement show here.`}</p>
          </div>
          <button type="button" onClick={() => window.print()} disabled={!document.data} className="rv-btn h-11 justify-center max-sm:w-full md:h-10">
            <Printer size={20} strokeWidth={1.5} aria-hidden="true" />
            Print or save as PDF
          </button>
        </div>
        {!signed && (
          <Notice tone="info">
            This is Reverta’s standard wording, not legal advice. Have your own lawyer read it before you sign.
            {!settled && ' You haven’t both agreed to this version, so it’s a draft.'}
          </Notice>
        )}
      </header>

      {document.data ? (
        <Paper document={document.data} status={signed ? `Version ${version}, signed by both Parties` : settled ? `Version ${version}, agreed by both Parties` : `Draft, version ${version}. Not for signing.`} />
      ) : document.isPending ? (
        <Skeleton className="h-[70vh] rounded-md" />
      ) : (
        <EmptyState
          icon={WifiOff}
          title="The document didn’t load"
          action={
            <button type="button" className="rv-btn" onClick={() => document.refetch()}>
              Try again
            </button>
          }
        >
          Check your connection and try again.
        </EmptyState>
      )}
    </div>
  )
}

function Paper({ document: { title, property, owner, developer, recitals, clauses, schedules }, status }: { document: AgreementDocument; status: string }) {
  return (
    <article className="mx-auto flex w-full max-w-[800px] flex-col gap-8 rounded-md border border-line bg-surface px-5 py-8 text-body wrap-anywhere sm:px-12 sm:py-12 print:max-w-none print:border-0 print:p-0 print:text-[11pt]">
      <header className="flex flex-col items-center gap-4 border-b border-line pb-8 text-center">
        <p className="text-body-sm text-ink-muted">{status}</p>
        <h3 className="text-h3 sm:text-h2">{title}</h3>
        <p>between</p>
        <Side name={owner} role="the Owner" />
        <p>and</p>
        <Side name={developer} role="the Developer" />
        <p className="max-w-prose">in respect of the property at {property}</p>
      </header>

      <section className="flex flex-col gap-3">
        <p>This Agreement is made on the ………… day of ……………………… 20……, between:</p>
        <p>
          <strong>{owner}</strong> of ……………………………………………………………… (the “Owner”, which includes their legal and personal representatives, assigns and
          successors in title) of the one part; and
        </p>
        <p>
          <strong>{developer}</strong> of ……………………………………………………………… (the “Developer”, which includes their legal and personal representatives, assigns
          and successors in title) of the other part.
        </p>
        <p>The Owner and the Developer are each a “Party” and together the “Parties”.</p>
      </section>

      <section className="flex flex-col gap-3">
        <Heading>Background</Heading>
        <Lettered items={recitals} />
      </section>

      <p>It is agreed as follows:</p>

      {clauses.map((clause, i) => (
        <section key={clause.title} className="flex flex-col gap-3">
          <Heading>
            {i + 1}. {clause.title}
          </Heading>
          {clause.paragraphs.map(({ text, points }, j) => (
            <div key={j} className="grid grid-cols-[2.75rem_minmax(0,1fr)]">
              <span className="rv-figure">
                {i + 1}.{j + 1}
              </span>
              <div className="flex flex-col gap-2">
                <p>{text}</p>
                {points && <Lettered items={points} />}
              </div>
            </div>
          ))}
        </section>
      ))}

      {schedules.map(({ title: name, rows }, i) => (
        <section key={name} className="flex flex-col gap-3">
          <Heading>
            Schedule {i + 1}: {name}
          </Heading>
          <dl className="divide-y divide-line border-y border-line">
            {rows.map((row, j) => (
              <div key={j} className="grid gap-x-6 gap-y-1 py-2.5 break-inside-avoid sm:grid-cols-2 print:grid-cols-2">
                <dt>{row.name}</dt>
                <dd className="text-label rv-figure print:text-[11pt]">{row.value}</dd>
              </div>
            ))}
          </dl>
        </section>
      ))}

      <section className="flex flex-col gap-8">
        <div className="flex flex-col gap-3">
          <Heading>Execution</Heading>
          <p>In witness of which the Parties have executed this Agreement on the day and year first written above.</p>
        </div>
        <Signatures name={owner} role="Owner" />
        <Signatures name={developer} role="Developer" />
      </section>
    </article>
  )
}

function Side({ name, role }: { name: string; role: string }) {
  return (
    <p>
      <span className="block text-h4">{name}</span>
      <span className="text-body-sm text-ink-muted">({role})</span>
    </p>
  )
}

function Heading({ children }: { children: ReactNode }) {
  return <h4 className="text-h4 break-after-avoid">{children}</h4>
}

function Lettered({ items }: { items: string[] }) {
  return (
    <ol className="flex list-[lower-alpha] flex-col gap-2 pl-6">
      {items.map((item) => (
        <li key={item} className="pl-1">
          {item}
        </li>
      ))}
    </ol>
  )
}

// The named person and room for one more, since a family or a partnership may sign together, then their witness.
function Signatures({ name, role }: { name: string; role: string }) {
  return (
    <div className="flex flex-col gap-6 break-inside-avoid">
      <p>
        Signed, sealed and delivered by the within-named <strong>{role}</strong>
      </p>
      <div className="grid gap-x-8 gap-y-8 sm:grid-cols-2 print:grid-cols-2">
        <Line label="Name" value={name} />
        <Line label="Signature and date" />
        <Line label="Name (if more than one signs)" />
        <Line label="Signature and date" />
      </div>
      <p>In the presence of:</p>
      <div className="grid gap-x-8 gap-y-8 sm:grid-cols-2 print:grid-cols-2">
        <Line label="Witness’s name" />
        <Line label="Occupation" />
        <Line label="Address" />
        <Line label="Signature and date" />
      </div>
    </div>
  )
}

function Line({ label, value }: { label: string; value?: string }) {
  return (
    <div className="flex flex-col gap-1">
      <span className="flex h-8 items-end border-b border-ink-muted pb-1">{value}</span>
      <span className="text-body-sm text-ink-muted">{label}</span>
    </div>
  )
}

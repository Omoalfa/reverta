import { Building2, CircleAlert, CircleCheck, Clock, FileWarning, Handshake, ImagePlus, Inbox, Pencil, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'

import { ApiError } from '../../api/client'
import type { Property } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { formatDate, plural } from '../../lib/format'
import { useProperty } from './api'
import { DocumentRow } from './DocumentRow'
import { isOpenToDevelopers } from './property'
import { FactsCard, PropertyDetail, PropertyDetailSkeleton, Section } from './PropertyDetail'

// The owner's view of their own listing: where it stands, what to do next, and everything they entered.
export function OwnerPropertyPage() {
  const property = useProperty(Number(useParams().id))

  if (property.isPending) return <PropertyDetailSkeleton />
  if (!property.data) {
    const missing = property.error instanceof ApiError && property.error.status < 500
    return (
      <EmptyState
        icon={Building2}
        title={missing ? 'We couldn’t find that listing' : 'The listing didn’t load'}
        action={
          missing ? (
            <Link to="/owner/properties" className="rv-btn">
              Back to my properties
            </Link>
          ) : (
            <button type="button" className="rv-btn" onClick={() => property.refetch()}>
              Try again
            </button>
          )
        }
      >
        {missing ? 'It may have been removed, or the link is wrong.' : 'Check your connection and try again.'}
      </EmptyState>
    )
  }

  return <OwnerProperty property={property.data} />
}

function OwnerProperty({ property }: { property: Property }) {
  const editable = property.status === 'listed'
  const edit = `/owner/properties/${property.id}/edit`
  const documents = property.documents ?? []

  return (
    <PropertyDetail
      property={property}
      back={{ to: '/owner/properties', label: 'My properties' }}
      action={
        editable && (
          <Link to={edit} className="rv-btn min-h-11 md:min-h-0">
            <Pencil size={20} strokeWidth={1.5} aria-hidden="true" />
            Edit listing
          </Link>
        )
      }
      notice={<Standing property={property} edit={edit} />}
      noPhotos={
        editable && (
          <Link to={`${edit}?step=photos`} className="rv-btn">
            <ImagePlus size={20} strokeWidth={1.5} aria-hidden="true" />
            Add photos
          </Link>
        )
      }
      aside={
        <FactsCard property={property} viewer="owner">
          {/* With proposals waiting, the notice above has the button. */}
          {isOpenToDevelopers(property) && !property.proposals_count && (
            <Link to={`/owner/properties/${property.id}/proposals`} className="rv-btn h-11 justify-center">
              See proposals
            </Link>
          )}
        </FactsCard>
      }
      terms={{ title: 'Your desired terms', empty: 'You haven’t named any terms. Developers will propose their own.' }}
    >
      <Section title="Title documents">
        <p className="text-body-sm text-ink-muted">Only you and Reverta’s reviewers can open these.</p>
        {documents.length > 0 ? (
          <ul className="mt-1 flex flex-col gap-2">
            {documents.map((document) => (
              <DocumentRow key={document.key} document={document} showType />
            ))}
          </ul>
        ) : (
          <p className="text-body">No documents yet.</p>
        )}
      </Section>
    </PropertyDetail>
  )
}

// Where the listing stands and the one thing to do next, if there is one.
function Standing({ property, edit }: { property: Property; edit: string }) {
  const toDocuments = (text: string) => (
    <Link to={`${edit}?step=documents`} className="rv-btn rv-btn-primary min-h-11 shrink-0 justify-center md:min-h-0">
      {text}
    </Link>
  )

  if (property.status === 'in_talks') {
    return (
      <Notice
        icon={Handshake}
        tone="info"
        title="You’ve accepted a proposal"
        action={
          <Link to={`/deals/${property.deal_id}`} className="rv-btn rv-btn-primary min-h-11 shrink-0 justify-center md:min-h-0">
            Open the agreement
          </Link>
        }
      >
        Nothing is binding until you and the developer sign the agreement. Developers no longer see the listing, and other
        proposals are on hold.
      </Notice>
    )
  }
  if (property.status === 'in_deal') {
    return (
      <Notice
        icon={Handshake}
        tone="info"
        title="In a deal"
        action={
          <Link to={`/deals/${property.deal_id}`} className="rv-btn rv-btn-primary min-h-11 shrink-0 justify-center md:min-h-0">
            Open the agreement
          </Link>
        }
      >
        The listing is fixed for the length of the agreement and developers no longer see it.
      </Notice>
    )
  }
  if (property.status === 'developed') {
    return (
      <Notice
        icon={Building2}
        tone="info"
        title="The development is complete"
        action={
          <Link to={`/deals/${property.deal_id}`} className="rv-btn min-h-11 shrink-0 justify-center md:min-h-0">
            Open the agreement
          </Link>
        }
      >
        The developer runs the property until the lease term ends, then hands it back to you.
      </Notice>
    )
  }
  if (property.status === 'handed_back') {
    return (
      <Notice icon={CircleCheck} tone="success" title="Handed back to you">
        The agreement has ended and the property is yours to run.
      </Notice>
    )
  }

  if (property.title_status === 'rejected') {
    return (
      <Notice icon={CircleAlert} tone="danger" title="The title needs a fix" action={toDocuments('Update documents')}>
        {property.title_note && <span className="block text-ink wrap-anywhere">“{property.title_note}”</span>}
        Developers can’t see the listing until this is fixed. Changing a document sends it back to Reverta.
      </Notice>
    )
  }
  if (property.title_status === 'pending') {
    return property.documents?.length ? (
      <Notice icon={Clock} tone="warning" title="Reverta is checking the title">
        You’ll get a notification when it’s done. Developers see the listing once the title is verified.
      </Notice>
    ) : (
      <Notice icon={FileWarning} tone="warning" title="Add your title documents" action={toDocuments('Add documents')}>
        Reverta needs them to check the title. Developers see the listing once it’s verified.
      </Notice>
    )
  }

  const waiting = property.proposals_count ?? 0
  if (waiting > 0) {
    return (
      <Notice icon={Inbox} tone="success" title={`${plural(waiting, 'proposal')} waiting for you`}
        action={
          <Link
            to={`/owner/properties/${property.id}/proposals`}
            className="rv-btn rv-btn-primary min-h-11 shrink-0 justify-center md:min-h-0"
          >
            {waiting === 1 ? 'Read it' : 'Compare them'}
          </Link>
        }
      >
        {waiting === 1 ? 'See what the developer offers.' : 'See what each developer offers, side by side.'}
      </Notice>
    )
  }

  return (
    <Notice icon={CircleCheck} tone="success" title="Open to developers">
      The title was verified{property.title_reviewed_at && ` on ${formatDate(property.title_reviewed_at)}`}. Proposals
      will show here as they come in.
    </Notice>
  )
}

const tones = {
  success: { box: 'bg-success-soft', icon: 'text-success' },
  warning: { box: 'bg-warning-soft', icon: 'text-warning' },
  danger: { box: 'bg-danger-soft', icon: 'text-danger' },
  info: { box: 'bg-info-soft', icon: 'text-info' },
}

function Notice({
  icon: Icon,
  tone,
  title,
  action,
  children,
}: {
  icon: LucideIcon
  tone: keyof typeof tones
  title: string
  action?: ReactNode
  children: ReactNode
}) {
  return (
    <section aria-label="Where it stands" className={`flex flex-col gap-4 rounded-md p-4 sm:flex-row sm:items-center md:p-5 ${tones[tone].box}`}>
      <div className="flex min-w-0 flex-1 gap-3">
        <Icon size={24} strokeWidth={1.5} aria-hidden="true" className={`shrink-0 ${tones[tone].icon}`} />
        <div className="flex min-w-0 flex-col gap-1">
          <h3 className="text-h4">{title}</h3>
          <p className="max-w-prose text-body-sm text-ink">{children}</p>
        </div>
      </div>
      {action}
    </section>
  )
}

import { CircleAlert, Lock, TriangleAlert } from 'lucide-react'
import { useState } from 'react'

import { firstError } from '../../../api/client'
import type { FileLink, Property } from '../../../api/types'
import { RemoveButton } from '../../../components/RemoveButton'
import { UploadButton } from '../../../components/UploadButton'
import { label } from '../../../lib/format'
import { useRemoveFile, useUploadFile } from '../api'
import { DocumentRow } from '../DocumentRow'

const kinds = [
  { type: 'c_of_o', hint: 'From the state government, or a Governor’s Consent.' },
  { type: 'survey', hint: 'Shows the plot’s boundaries and size.' },
  { type: 'deed', hint: 'A deed of assignment or conveyance, if the land changed hands.' },
  { type: 'other', hint: 'A gazette, receipts, or anything else that supports the title.' },
]

export function DocumentsStep({ property, editing }: { property: Property; editing: boolean }) {
  const documents = property.documents ?? []

  return (
    <>
      <p className="flex gap-3 rounded-sm bg-bg p-3 text-body-sm text-ink-muted">
        <Lock size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-primary" />
        Only you and Reverta’s reviewers can open these files. Developers see which kinds of document you added and
        whether the title is verified, never the documents themselves.
      </p>

      {property.title_status === 'rejected' && property.title_note && (
        <p className="flex gap-3 rounded-sm bg-danger-soft p-3 text-body-sm text-ink">
          <CircleAlert size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-danger" />
          <span>
            <span className="text-label">What to fix: </span>
            {property.title_note}
          </span>
        </p>
      )}
      {editing && property.title_status === 'verified' && (
        <p className="flex gap-3 rounded-sm bg-warning-soft p-3 text-body-sm text-ink">
          <TriangleAlert size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-warning" />
          The title is verified. Adding or removing a document sends it back to Reverta for review.
        </p>
      )}

      <ul className="flex flex-col divide-y divide-line rounded-md border border-line">
        {kinds.map((kind) => (
          <DocumentKind
            key={kind.type}
            property={property}
            type={kind.type}
            hint={kind.hint}
            documents={documents.filter((document) => document.type === kind.type)}
          />
        ))}
      </ul>
    </>
  )
}

function DocumentKind({ property, type, hint, documents }: { property: Property; type: string; hint: string; documents: FileLink[] }) {
  const uploadDocument = useUploadFile(property.id, 'documents')
  const removeDocument = useRemoveFile(property.id, 'documents')
  const [error, setError] = useState<string | null>(null)

  return (
    <li className="flex flex-col gap-3 p-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <h3 className="flex items-center gap-2 text-label">
            {label(type)}
            {documents.length > 0 && <span className="rv-badge rv-badge-success">Added</span>}
          </h3>
          <p className="text-body-sm text-ink-muted">{hint}</p>
        </div>
        <UploadButton
          label={documents.length ? 'Add another' : 'Upload'}
          about={label(type).toLowerCase()}
          upload={(file, onProgress) => uploadDocument.mutateAsync({ file, type, onProgress })}
          onError={setError}
          className="shrink-0"
        />
      </div>

      {error && (
        <p role="alert" className="text-body-sm text-danger">
          {error}
        </p>
      )}
      {removeDocument.error && (
        <p role="alert" className="text-body-sm text-danger">
          {firstError(removeDocument.error)}
        </p>
      )}

      {documents.length > 0 && (
        <ul className="flex flex-col gap-2">
          {documents.map((document) => {
            const removing = removeDocument.isPending && removeDocument.variables === document.key
            return (
              <DocumentRow key={document.key} document={document} busy={removing}>
                <RemoveButton
                  name={document.original_name}
                  busy={removing}
                  disabled={removeDocument.isPending}
                  onClick={() => removeDocument.mutate(document.key)}
                />
              </DocumentRow>
            )
          })}
        </ul>
      )}
    </li>
  )
}

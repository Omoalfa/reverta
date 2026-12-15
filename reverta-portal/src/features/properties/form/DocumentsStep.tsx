import { CircleAlert, LoaderCircle, Lock, Trash2, TriangleAlert, Upload } from 'lucide-react'
import { useRef, useState } from 'react'

import { firstError } from '../../../api/client'
import type { FileLink, Property } from '../../../api/types'
import { label } from '../../../lib/format'
import { useRemoveFile, useUploadFile } from '../api'
import { DocumentRow } from '../DocumentRow'

const maxBytes = 20 * 1024 * 1024
const accepted = ['application/pdf', 'image/jpeg', 'image/png']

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
  const [progress, setProgress] = useState<number | null>(null)
  const [error, setError] = useState<string | null>(null)
  const input = useRef<HTMLInputElement>(null)
  const name = label(type)

  async function add(file: File | undefined) {
    if (!file) return
    setError(null)
    if (!accepted.includes(file.type)) return setError('Upload a PDF, JPG or PNG.')
    if (file.size > maxBytes) return setError('That file is over 20 MB. Upload a smaller scan.')

    setProgress(0)
    try {
      await uploadDocument.mutateAsync({ file, type, onProgress: setProgress })
    } catch (err) {
      setError(firstError(err as Error) ?? 'The upload failed.')
    } finally {
      setProgress(null)
    }
  }

  return (
    <li className="flex flex-col gap-3 p-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <h3 className="flex items-center gap-2 text-label">
            {name}
            {documents.length > 0 && <span className="rv-badge rv-badge-success">Added</span>}
          </h3>
          <p className="text-body-sm text-ink-muted">{hint}</p>
        </div>
        <button type="button" className="rv-btn shrink-0" onClick={() => input.current?.click()} disabled={progress !== null}>
          {progress !== null ? (
            <LoaderCircle size={20} strokeWidth={1.5} aria-hidden="true" className="animate-spin" />
          ) : (
            <Upload size={20} strokeWidth={1.5} aria-hidden="true" />
          )}
          {progress !== null ? `Uploading ${Math.round(progress * 100)}%` : documents.length ? 'Add another' : 'Upload'}
          <span className="sr-only"> {name.toLowerCase()}</span>
        </button>
        <input
          ref={input}
          type="file"
          accept={accepted.join(',')}
          className="sr-only"
          tabIndex={-1}
          aria-hidden="true"
          onChange={(event) => {
            add(event.target.files?.[0])
            event.target.value = ''
          }}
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
                <button
                  type="button"
                  onClick={() => removeDocument.mutate(document.key)}
                  disabled={removeDocument.isPending}
                  aria-label={`Remove ${document.original_name}`}
                  className="flex size-10 shrink-0 items-center justify-center rounded-sm text-ink-muted hover:bg-danger-soft hover:text-danger disabled:opacity-50"
                >
                  {removing ? (
                    <LoaderCircle size={20} strokeWidth={1.5} aria-hidden="true" className="animate-spin" />
                  ) : (
                    <Trash2 size={20} strokeWidth={1.5} aria-hidden="true" />
                  )}
                </button>
              </DocumentRow>
            )
          })}
        </ul>
      )}
    </li>
  )
}

import { ExternalLink, FileText } from 'lucide-react'
import type { ReactNode } from 'react'

import type { FileLink } from '../../api/types'
import { formatBytes, formatDate, label } from '../../lib/format'

// One title document: what it is, when it came, and a link to open it. `children` are further actions.
export function DocumentRow({
  document,
  showType = false,
  busy = false,
  children,
}: {
  document: FileLink
  showType?: boolean
  busy?: boolean
  children?: ReactNode
}) {
  return (
    <li className={`flex items-center gap-3 rounded-sm border border-line bg-bg p-3 ${busy ? 'opacity-50' : ''}`}>
      <span className="flex size-10 shrink-0 items-center justify-center rounded-sm bg-primary-soft text-primary max-[380px]:hidden">
        <FileText size={20} strokeWidth={1.5} aria-hidden="true" />
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        {showType && <span className="text-label">{label(document.type)}</span>}
        <span className={`truncate ${showType ? 'text-body-sm' : 'text-label'}`} title={document.original_name}>
          {document.original_name}
        </span>
        <span className="text-caption text-ink-muted rv-figure">
          {document.mime === 'application/pdf' ? 'PDF' : 'Image'} · {formatBytes(document.size)} ·{' '}
          <span className="hidden sm:inline">Uploaded </span>
          {formatDate(document.uploaded_at)}
        </span>
      </span>
      <a
        href={document.url}
        target="_blank"
        rel="noreferrer"
        className="rv-btn rv-btn-ghost shrink-0 px-2 sm:px-3"
        aria-label={`View ${document.original_name}`}
      >
        <ExternalLink size={20} strokeWidth={1.5} aria-hidden="true" />
        <span className="hidden sm:inline">View</span>
      </a>
      {children}
    </li>
  )
}

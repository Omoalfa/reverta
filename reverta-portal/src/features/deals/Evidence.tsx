import { FileText } from 'lucide-react'

import type { FileLink } from '../../api/types'
import { RemoveButton } from '../../components/RemoveButton'

// Photos as pictures and documents as tiles, each opening in a new tab. `remove` is there while the developer may still change them.
export function Evidence({ files, remove }: { files: FileLink[]; remove?: { isPending: boolean; variables?: string; mutate: (key: string) => void } }) {
  if (files.length === 0) return null

  return (
    <ul aria-label="Evidence" className="grid grid-cols-2 gap-3 sm:grid-cols-3">
      {files.map((file) => {
        const removing = remove?.isPending === true && remove.variables === file.key
        return (
          <li key={file.key} className={`flex min-w-0 flex-col overflow-hidden rounded-sm border border-line bg-bg ${removing ? 'opacity-50' : ''}`}>
            <a href={file.url} target="_blank" rel="noreferrer" aria-label={`View ${file.original_name}`} className="grid aspect-4/3 place-items-center bg-primary-soft text-primary">
              {file.mime.startsWith('image/') ? (
                <img src={file.url} alt="" loading="lazy" className="size-full object-cover" />
              ) : (
                <FileText size={32} strokeWidth={1.5} aria-hidden="true" />
              )}
            </a>
            <span className="flex min-h-11 items-center gap-1 pl-3">
              <span className="min-w-0 flex-1 truncate text-caption" title={file.original_name}>
                {file.original_name}
              </span>
              {remove && <RemoveButton name={file.original_name} busy={removing} disabled={remove.isPending} onClick={() => remove.mutate(file.key)} />}
            </span>
          </li>
        )
      })}
    </ul>
  )
}

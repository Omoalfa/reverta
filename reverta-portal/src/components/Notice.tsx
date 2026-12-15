import { CircleAlert, CircleCheck, Info } from 'lucide-react'
import type { ReactNode } from 'react'

const tones = {
  info: { icon: Info, box: 'bg-info-soft', ink: 'text-info' },
  success: { icon: CircleCheck, box: 'bg-success-soft', ink: 'text-success' },
  danger: { icon: CircleAlert, box: 'bg-danger-soft', ink: 'text-danger' },
}

// A line or two about where something stands.
export function Notice({ tone, children }: { tone: keyof typeof tones; children: ReactNode }) {
  const { icon: Icon, box, ink } = tones[tone]

  return (
    <div className={`flex gap-3 rounded-md p-4 text-body-sm md:px-6 ${box}`}>
      <Icon size={20} strokeWidth={1.5} aria-hidden="true" className={`shrink-0 ${ink}`} />
      <p className="min-w-0 wrap-anywhere">{children}</p>
    </div>
  )
}

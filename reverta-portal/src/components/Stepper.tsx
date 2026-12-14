import { Check } from 'lucide-react'

export type Step = { key: string; label: string }

// Where a stepped form stands. A vertical list beside the form on desktop; "Step 2 of 5" and a bar on mobile.
// A step is a button only when `canOpen` allows it.
export function Stepper({
  steps,
  current,
  done,
  canOpen,
  onOpen,
}: {
  steps: Step[]
  current: string
  done: (key: string) => boolean
  canOpen: (key: string) => boolean
  onOpen: (key: string) => void
}) {
  const index = steps.findIndex((step) => step.key === current)

  return (
    <nav aria-label="Form steps" className="md:sticky md:top-24 md:self-start">
      <div className="flex flex-col gap-2 md:hidden">
        <p className="flex justify-between text-body-sm">
          <span className="text-label">{steps[index]?.label}</span>
          <span className="text-ink-muted rv-figure">
            Step {index + 1} of {steps.length}
          </span>
        </p>
        <div className="h-1.5 overflow-hidden rounded-pill bg-line">
          <div className="h-full rounded-pill bg-primary transition-[width]" style={{ width: `${((index + 1) / steps.length) * 100}%` }} />
        </div>
      </div>

      <ol className="hidden flex-col md:flex">
        {steps.map((step, i) => {
          const isCurrent = step.key === current
          const isDone = !isCurrent && done(step.key)
          const content = (
            <>
              <span
                className={`relative z-10 flex size-8 shrink-0 items-center justify-center rounded-pill border-2 text-label rv-figure ${
                  isCurrent
                    ? 'border-primary bg-primary text-on-primary'
                    : isDone
                      ? 'border-primary bg-primary-soft text-primary'
                      : 'border-line bg-surface text-ink-muted'
                }`}
              >
                {isDone ? <Check size={16} strokeWidth={2.5} aria-hidden="true" /> : i + 1}
              </span>
              <span className={`text-label ${isCurrent ? 'text-ink' : 'text-ink-muted'}`}>
                {step.label}
                {isDone && <span className="sr-only"> (done)</span>}
              </span>
            </>
          )

          return (
            <li key={step.key} className="relative pb-6 last:pb-0">
              {i < steps.length - 1 && (
                <span aria-hidden="true" className={`absolute top-8 bottom-0 left-[15px] w-0.5 ${isDone ? 'bg-primary' : 'bg-line'}`} />
              )}
              {canOpen(step.key) && !isCurrent ? (
                <button type="button" onClick={() => onOpen(step.key)} className="flex items-center gap-3 rounded-sm text-left hover:[&>span:last-child]:text-ink">
                  {content}
                </button>
              ) : (
                <span aria-current={isCurrent ? 'step' : undefined} className="flex items-center gap-3">
                  {content}
                </span>
              )}
            </li>
          )
        })}
      </ol>
    </nav>
  )
}

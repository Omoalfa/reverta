import type { ReactNode } from 'react'

import logo from '../../assets/reverta-logo.svg'

export function AuthLayout({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="flex min-h-svh items-center justify-center px-6 py-12">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <img src={logo} alt="Reverta" className="w-32" />
        <h1 className="font-display text-2xl font-bold tracking-[-0.02em]">{title}</h1>
        {children}
      </div>
    </main>
  )
}

import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import logo from '../assets/reverta-logo.svg';
import type { SharedProps } from '../types';

// Sections land here as they're built; the rest show the admin what's coming.
const nav: { label: string; href?: string }[] = [
    { label: 'Overview', href: '/admin' },
    { label: 'Properties', href: '/admin/properties' },
    { label: 'Deals' },
    { label: 'Escrow' },
    { label: 'Notifications' },
];

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { url, props, flash } = usePage<SharedProps>();
    const admin = props.admin;
    const toast = flash.toast;
    const isCurrent = (href: string) => url === href || (href !== '/admin' && url.startsWith(href));

    return (
        <div className="flex min-h-screen flex-col bg-bg text-ink md:flex-row">
            <aside className="flex shrink-0 flex-col gap-6 border-line bg-surface p-4 md:w-60 md:border-r md:p-6">
                <div className="flex flex-col gap-1">
                    <img src={logo} alt="Reverta" className="w-28" />
                    <span className="text-xs font-medium tracking-wide text-ink-muted uppercase">Admin</span>
                </div>

                <nav aria-label="Admin" className="flex gap-1 overflow-x-auto md:flex-col">
                    {nav.map((item) =>
                        item.href ? (
                            <Link
                                key={item.label}
                                href={item.href}
                                aria-current={isCurrent(item.href) ? 'page' : undefined}
                                className="rounded-sm px-3 py-2 text-sm font-medium whitespace-nowrap hover:bg-primary-soft aria-[current=page]:bg-primary-soft aria-[current=page]:text-primary"
                            >
                                {item.label}
                            </Link>
                        ) : (
                            <span
                                key={item.label}
                                aria-disabled="true"
                                className="flex items-center justify-between gap-2 rounded-sm px-3 py-2 text-sm whitespace-nowrap text-ink-muted"
                            >
                                {item.label}
                                <span className="text-xs">Soon</span>
                            </span>
                        ),
                    )}
                </nav>

                {admin && (
                    <div className="mt-auto hidden flex-col gap-2 border-t border-line pt-4 md:flex">
                        <span className="text-sm font-medium">{admin.name}</span>
                        <span className="truncate text-xs text-ink-muted">{admin.email}</span>
                        <Form action="/admin/logout" method="post">
                            <button type="submit" className="rv-btn rv-btn-ghost -ml-4">
                                Log out
                            </button>
                        </Form>
                    </div>
                )}
            </aside>

            <main className="flex flex-1 flex-col gap-6 p-6 md:p-10">
                {typeof toast === 'string' && (
                    <p role="status" className="rounded-sm bg-success-soft p-3 text-sm text-success">
                        {toast}
                    </p>
                )}
                {children}
            </main>
        </div>
    );
}

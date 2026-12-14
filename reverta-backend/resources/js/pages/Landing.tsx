import { Head } from '@inertiajs/react';

import logo from '../assets/reverta-logo.svg';

interface Props {
    portalUrl: string;
}

const steps = [
    {
        title: 'Owners list a property',
        body: 'Bare land, or a building to refurbish or replace. Add the title documents; Reverta checks them before any developer sees it.',
    },
    {
        title: 'Developers propose a build',
        body: 'They fund the work, offer an upfront payment and a share of the rent, and name a lease term.',
    },
    {
        title: 'The building comes back to you',
        body: 'The developer manages it for the lease term to recover their money, then hands the finished building back.',
    },
];

export default function Landing({ portalUrl }: Props) {
    return (
        <>
            <Head title="Build on it. Hand it back." />

            <div className="mx-auto flex min-h-screen max-w-[1200px] flex-col gap-16 px-6 py-6 text-ink">
                <header className="flex items-center justify-between">
                    <img src={logo} alt="Reverta" className="w-28" />
                    <nav className="flex items-center gap-2">
                        <a href={`${portalUrl}/login`} className="rv-btn rv-btn-ghost">
                            Log in
                        </a>
                        <a href={`${portalUrl}/signup`} className="rv-btn rv-btn-primary">
                            Get started
                        </a>
                    </nav>
                </header>

                <main className="flex flex-col gap-16">
                    <section className="flex max-w-2xl flex-col gap-4">
                        <h1 className="font-display text-[38px] leading-[44px] font-bold tracking-[-0.02em] md:text-5xl md:leading-[56px]">
                            Build on it. Hand it back.
                        </h1>
                        <p className="text-lg text-ink-muted">
                            Reverta pairs property owners with developers. On bare land or an existing building, the
                            developer builds or refurbishes at their own cost, runs the building for an agreed number of
                            years, then returns it to the owner. Upfront payments and first rents wait in escrow until
                            both sides agree.
                        </p>
                        <div className="flex flex-wrap gap-2">
                            <a href={`${portalUrl}/signup`} className="rv-btn rv-btn-primary">
                                List your property
                            </a>
                            <a href={`${portalUrl}/signup`} className="rv-btn">
                                Find a site to develop
                            </a>
                        </div>
                    </section>

                    <section aria-labelledby="how" className="flex flex-col gap-6">
                        <h2 id="how" className="font-display text-2xl font-bold tracking-[-0.02em]">
                            How it works
                        </h2>
                        <ol className="grid gap-4 md:grid-cols-3">
                            {steps.map((step, i) => (
                                <li key={step.title} className="rv-card flex flex-col gap-2">
                                    <span className="text-sm font-medium text-primary">Step {i + 1}</span>
                                    <h3 className="font-medium">{step.title}</h3>
                                    <p className="text-sm text-ink-muted">{step.body}</p>
                                </li>
                            ))}
                        </ol>
                    </section>
                </main>

                <footer className="mt-auto border-t border-line pt-6 text-sm text-ink-muted">
                    © {new Date().getFullYear()} Reverta
                </footer>
            </div>
        </>
    );
}

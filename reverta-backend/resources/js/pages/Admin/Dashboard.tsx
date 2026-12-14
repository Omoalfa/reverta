import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AdminLayout from '../../layouts/AdminLayout';

interface Props {
    stats: { awaiting_review: number; live_deals: number; awaiting_deposit: number };
}

export default function Dashboard({ stats }: Props) {
    return (
        <>
            <Head title="Admin overview" />

            <div className="flex flex-col gap-6">
                <h1 className="font-display text-2xl font-bold tracking-[-0.02em]">Overview</h1>

                <div className="flex flex-wrap gap-4">
                    <Stat
                        label="Titles to review"
                        value={stats.awaiting_review}
                        sub="Properties waiting on a title check"
                    />
                    <Stat label="Live deals" value={stats.live_deals} sub="Not yet handed back to the owner" />
                    <Stat
                        label="Awaiting deposit"
                        value={stats.awaiting_deposit}
                        sub="Escrow holds with no money in yet"
                    />
                </div>
            </div>
        </>
    );
}

Dashboard.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

function Stat({ label, value, sub }: { label: string; value: number; sub: string }) {
    return (
        <section className="rv-card rv-stat">
            <p className="rv-stat-label">{label}</p>
            <p className="rv-stat-value">{value.toLocaleString('en-NG')}</p>
            <p className="rv-stat-sub">{sub}</p>
        </section>
    );
}

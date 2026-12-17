import { Form, Head, Link } from '@inertiajs/react';
import { useId, useState, type ReactNode } from 'react';

import AdminLayout from '../../layouts/AdminLayout';
import { formatDate, formatNaira } from '../../lib/labels';
import type { Page } from '../../types';

interface Books {
    in_escrow_kobo: number;
    in_users_kobo: number;
    received_kobo: number;
    held_kobo: number;
    balanced: boolean;
}

interface DealMoney {
    deal_id: number;
    property_id: number;
    property: string;
    owner: string;
    developer: string;
    amount_kobo: number;
    hold_id: number;
    is_disputed: boolean;
    hold_status: string;
    held_until: string | null;
}

interface Dispute extends DealMoney {
    payment_id: number;
    gateway: string;
    reference: string;
    disputed_at: string;
    resolved_at: string | null;
}

interface CopyReport {
    deal_id: number;
    property_id: number;
    property: string;
    owner: string;
    developer: string;
    problem: string;
    reported_at: string;
    files: { key: string; original_name: string; url: string }[];
}

interface Entry {
    id: number;
    type: string;
    amount_kobo: number;
    deal_id: number;
    property: string;
    created_at: string;
}

interface Props {
    books: Books;
    escrow_days: number;
    copy_reports: CopyReport[];
    disputes: Dispute[];
    holds: DealMoney[];
    entries: Page<Entry>;
}

export default function Escrow({ books, escrow_days, copy_reports, disputes, holds, entries }: Props) {
    return (
        <>
            <Head title="Escrow" />
            <h1 className="font-display text-2xl font-bold tracking-[-0.02em]">Escrow</h1>

            <Balance books={books} />

            {copy_reports.length > 0 && (
                <Section
                    title="Reported signed copies"
                    intro="The developer says the owner’s signed copy is wrong, so the deal is on hold."
                >
                    <ul className="flex flex-col gap-3">
                        {copy_reports.map((report) => (
                            <ReportCard key={report.deal_id} report={report} escrowDays={escrow_days} />
                        ))}
                    </ul>
                </Section>
            )}

            {disputes.length > 0 && (
                <Section title="Disputed payments" intro="The payer asked their bank for the money back.">
                    <ul className="flex flex-col gap-3">
                        {disputes.map((dispute) => (
                            <DisputeCard key={dispute.payment_id} dispute={dispute} />
                        ))}
                    </ul>
                </Section>
            )}

            <Section title="Held for deals" intro="The next deadline comes first.">
                {holds.length === 0 ? (
                    <p className="rv-card text-ink-muted">No deal has money in escrow right now.</p>
                ) : (
                    <ul className="flex flex-col gap-2">
                        {holds.map((hold) => (
                            <li
                                key={hold.hold_id}
                                className="rv-card flex flex-wrap items-center justify-between gap-x-6 gap-y-2"
                            >
                                <DealLine money={hold} />
                                <span className="flex flex-wrap items-center gap-x-4 gap-y-2">
                                    <Deadline hold={hold} />
                                    <span className="rv-figure font-medium">{formatNaira(hold.amount_kobo)}</span>
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
            </Section>

            <Section title="Every movement" intro="Money into and out of Reverta’s escrow wallet, newest first.">
                {entries.data.length === 0 ? (
                    <p className="rv-card text-ink-muted">Nothing has been paid yet.</p>
                ) : (
                    <ul className="rv-card flex flex-col divide-y divide-line py-1">
                        {entries.data.map((entry) => (
                            <li
                                key={entry.id}
                                className="flex flex-wrap items-start justify-between gap-x-4 gap-y-1 py-3"
                            >
                                <span className="flex min-w-0 flex-col">
                                    <span className="text-sm font-medium">{entryNames[entry.type] ?? entry.type}</span>
                                    <span className="text-sm wrap-anywhere text-ink-muted">
                                        {entry.property} · deal {entry.deal_id} · {formatDate(entry.created_at)}
                                    </span>
                                </span>
                                <span
                                    className={`rv-figure text-sm font-medium whitespace-nowrap ${entry.amount_kobo > 0 ? 'text-success' : ''}`}
                                >
                                    {entry.amount_kobo > 0 ? '+' : '−'}
                                    {formatNaira(Math.abs(entry.amount_kobo))}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}

                {entries.last_page > 1 && (
                    <nav className="flex items-center gap-2" aria-label="Pages">
                        {entries.prev_page_url && (
                            <Link href={entries.prev_page_url} className="rv-btn">
                                Previous
                            </Link>
                        )}
                        <span className="text-sm text-ink-muted">
                            Page {entries.current_page} of {entries.last_page}
                        </span>
                        {entries.next_page_url && (
                            <Link href={entries.next_page_url} className="rv-btn">
                                Next
                            </Link>
                        )}
                    </nav>
                )}
            </Section>
        </>
    );
}

Escrow.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

const entryNames: Record<string, string> = {
    deposit: 'Paid into escrow',
    release: 'Released to the owner',
    refund: 'Returned to the developer',
    reversed: 'Taken back by the bank',
};

// Reverta's balance, and the sum that proves no naira is missing.
function Balance({ books }: { books: Books }) {
    const { in_escrow_kobo, in_users_kobo, received_kobo, held_kobo, balanced } = books;

    return (
        <section
            aria-label="Balance"
            className="flex flex-col gap-5 rounded-md border border-line bg-escrow-soft p-5 md:p-6"
        >
            <div className="flex flex-col gap-1">
                <p className="flex flex-wrap items-center gap-x-3 gap-y-2 text-sm font-medium">
                    Held by Reverta
                    <span className={`rv-badge ${balanced ? 'rv-badge-success' : 'rv-badge-danger'}`}>
                        {balanced ? 'Books balance' : 'Books don’t balance'}
                    </span>
                </p>
                <p className="rv-figure font-display text-3xl font-bold tracking-[-0.02em] wrap-anywhere">
                    {formatNaira(in_escrow_kobo)}
                </p>
            </div>
            <dl className="grid gap-x-8 gap-y-3 text-sm sm:grid-cols-3">
                <Figure name="Received from developers" value={received_kobo} />
                <Figure name="Still in escrow" value={in_escrow_kobo} />
                <Figure name="In users’ wallets" value={in_users_kobo} />
            </dl>
            {!balanced && (
                <p role="alert" className="text-sm text-danger">
                    Escrow and users’ wallets should add up to what was received, and escrow should match the{' '}
                    {formatNaira(held_kobo)} held for deals below. Stop any payouts and have this checked.
                </p>
            )}
        </section>
    );
}

function Figure({ name, value }: { name: string; value: number }) {
    return (
        <div className="flex flex-col">
            <dt className="text-ink-muted">{name}</dt>
            <dd className="rv-figure font-medium">{formatNaira(value)}</dd>
        </div>
    );
}

function Section({ title, intro, children }: { title: string; intro: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-3">
            <div>
                <h2 className="font-display text-lg font-semibold">{title}</h2>
                <p className="text-sm text-ink-muted">{intro}</p>
            </div>
            {children}
        </section>
    );
}

function DealLine({
    money,
}: {
    money: Pick<DealMoney, 'deal_id' | 'property_id' | 'property' | 'owner' | 'developer'>;
}) {
    return (
        <span className="flex min-w-0 flex-col">
            <Link
                href={`/admin/properties/${money.property_id}`}
                className="font-medium wrap-anywhere hover:text-primary hover:underline"
            >
                {money.property}
            </Link>
            <span className="text-sm wrap-anywhere text-ink-muted">
                {money.developer} pays {money.owner} · deal {money.deal_id}
            </span>
        </span>
    );
}

function Deadline({ hold }: { hold: DealMoney }) {
    if (hold.is_disputed) return <span className="rv-badge rv-badge-danger">Frozen</span>;
    if (!hold.held_until) return null;
    const late = new Date(hold.held_until) < new Date();

    return (
        <span className={`rv-badge ${late ? 'rv-badge-warning' : ''}`}>
            {late ? 'Was due' : 'Sign by'} {formatDate(hold.held_until)}
        </span>
    );
}

function DisputeCard({ dispute }: { dispute: Dispute }) {
    const held = dispute.hold_status === 'held';

    return (
        <li className="rv-card flex flex-col gap-4">
            <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-2">
                <DealLine money={dispute} />
                <span className="flex flex-wrap items-center gap-x-4 gap-y-2">
                    <span className={`rv-badge ${dispute.resolved_at ? 'rv-badge-warning' : 'rv-badge-danger'}`}>
                        {dispute.resolved_at ? 'Bank has decided' : 'With the bank'}
                    </span>
                    <span className="rv-figure font-medium">{formatNaira(dispute.amount_kobo)}</span>
                </span>
            </div>
            <p className="text-sm wrap-anywhere text-ink-muted">
                Disputed {formatDate(dispute.disputed_at)}. Look up payment{' '}
                <span className="text-ink">{dispute.reference}</span> on {dispute.gateway} to see who kept the money.
            </p>

            <DecisionForm
                action={`/admin/payments/${dispute.payment_id}/dispute-outcome`}
                question="How did it end?"
                reason="How do you know?"
                submit="Close the dispute"
                choices={[
                    {
                        value: 'kept',
                        name: 'Reverta kept the money',
                        effect: held
                            ? 'The money unfreezes, and the owner gets back the days they lost to sign.'
                            : 'The dispute closes and nothing moves.',
                        submit: 'Close and unfreeze',
                    },
                    {
                        value: 'lost',
                        name: 'The bank took the money back',
                        effect: lostEffects[dispute.hold_status] ?? 'The money comes off the developer’s wallet.',
                        submit: 'Close and take it off the books',
                        danger: true,
                    },
                ]}
            />
        </li>
    );
}

const lostEffects: Record<string, string> = {
    held: 'The money leaves escrow, and the developer has to pay again before anyone signs.',
    released:
        'The owner keeps what they were paid. The developer’s wallet goes below zero until they pay Reverta back.',
};

function ReportCard({ report, escrowDays }: { report: CopyReport; escrowDays: number }) {
    return (
        <li className="rv-card flex flex-col gap-4">
            <DealLine money={report} />
            <div className="flex flex-col gap-1 text-sm">
                <p className="text-ink-muted">
                    {report.developer} reported this on {formatDate(report.reported_at)}:
                </p>
                <p className="wrap-anywhere whitespace-pre-line">{report.problem}</p>
            </div>
            <ul className="flex flex-col gap-1 text-sm">
                {report.files.map((file) => (
                    <li key={file.key}>
                        <a
                            href={file.url}
                            target="_blank"
                            rel="noreferrer"
                            className="font-medium wrap-anywhere text-primary hover:underline"
                        >
                            Open {file.original_name}
                        </a>
                    </li>
                ))}
            </ul>

            <DecisionForm
                action={`/admin/deals/${report.deal_id}/signed-copy-review`}
                question="Is the developer right?"
                reason="What did you find?"
                submit="Close the report"
                choices={[
                    {
                        value: 'wrong',
                        name: 'Yes, the copy is wrong',
                        effect: `${report.owner}’s confirmation is cancelled, and they get ${escrowDays / 2} days to put it right. After that, ${report.developer} can end the talks and take back any money in escrow.`,
                        submit: 'Cancel the confirmation',
                        danger: true,
                    },
                    {
                        value: 'fine',
                        name: 'No, the copy is fine',
                        effect: `The confirmation stands, and ${report.developer} can confirm the signing.`,
                        submit: 'Keep the confirmation',
                    },
                ]}
            />
        </li>
    );
}

interface Choice {
    value: string;
    name: string;
    effect: string;
    submit: string;
    danger?: boolean;
}

// A decision that can't be undone, with what each answer does and the reason to keep on record.
function DecisionForm(props: { action: string; question: string; reason: string; submit: string; choices: Choice[] }) {
    const [value, setValue] = useState('');
    const note = useId();
    const chosen = props.choices.find((choice) => choice.value === value);

    return (
        <Form action={props.action} method="post" className="flex flex-col gap-4 border-t border-line pt-4">
            {({ errors, processing }) => (
                <>
                    <fieldset className="flex flex-col gap-3">
                        <legend className="mb-2 text-sm font-medium">{props.question}</legend>
                        {props.choices.map((choice) => (
                            <label key={choice.value} className="flex items-start gap-2 text-sm">
                                <input
                                    type="radio"
                                    name="outcome"
                                    value={choice.value}
                                    required
                                    checked={value === choice.value}
                                    onChange={() => setValue(choice.value)}
                                    className="mt-0.5 accent-primary"
                                />
                                <span className="flex min-w-0 flex-col wrap-anywhere">
                                    {choice.name}
                                    <span className="text-ink-muted">{choice.effect}</span>
                                </span>
                            </label>
                        ))}
                        {errors.outcome && <p className="text-sm text-danger">{errors.outcome}</p>}
                    </fieldset>

                    <div className="flex flex-col gap-1">
                        <label htmlFor={note} className="text-sm font-medium">
                            {props.reason}
                        </label>
                        <textarea
                            id={note}
                            name="note"
                            rows={2}
                            required
                            maxLength={2000}
                            aria-invalid={errors.note ? true : undefined}
                            className="rounded-sm border border-line bg-surface p-3 text-sm aria-invalid:border-danger"
                        />
                        {errors.note ? (
                            <p className="text-sm text-danger">{errors.note}</p>
                        ) : (
                            <p className="text-sm text-ink-muted">Kept on the deal’s record. This can’t be undone.</p>
                        )}
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className={`rv-btn self-start ${chosen?.danger ? 'rv-btn-danger' : 'rv-btn-primary'}`}
                    >
                        {chosen?.submit ?? props.submit}
                    </button>
                </>
            )}
        </Form>
    );
}

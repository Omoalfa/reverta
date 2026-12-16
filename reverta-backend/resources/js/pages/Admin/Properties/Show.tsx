import { Form, Head, Link } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { StatusBadge } from '../../../components/StatusBadge';
import AdminLayout from '../../../layouts/AdminLayout';
import { formatDate, label } from '../../../lib/labels';
import type { FileLink, Person, Property } from '../../../types';

interface Props {
    property: Property & { photos: FileLink[]; documents: FileLink[] };
    owner: Person;
}

export default function Show({ property, owner }: Props) {
    const [verdict, setVerdict] = useState<'verified' | 'rejected'>('verified');

    return (
        <>
            <Head title={property.title} />

            <div className="flex flex-col gap-1">
                <Link href="/admin/properties" className="text-sm text-primary">
                    ← Properties
                </Link>
                <h1 className="font-display text-2xl font-bold tracking-[-0.02em]">{property.title}</h1>
                <p className="text-sm text-ink-muted">
                    {property.area}, {property.city}, {property.state} · listed {formatDate(property.created_at)}
                </p>
                <div className="flex gap-2">
                    <StatusBadge value={property.title_status} prefix="Title" />
                    <StatusBadge value={property.status} />
                </div>
            </div>

            <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
                <div className="flex flex-col gap-6">
                    <section className="rv-card flex flex-col gap-3">
                        <h2 className="font-medium">Title documents</h2>
                        {property.documents.length === 0 ? (
                            <p className="text-sm text-ink-muted">The owner hasn’t uploaded any documents yet.</p>
                        ) : (
                            <ul className="flex flex-col gap-2">
                                {property.documents.map((doc) => (
                                    <li key={doc.key} className="flex items-center justify-between gap-4">
                                        <span className="flex flex-col">
                                            <span className="text-sm font-medium">{label(doc.type)}</span>
                                            <span className="text-xs text-ink-muted">{doc.original_name}</span>
                                        </span>
                                        <a href={doc.url} target="_blank" rel="noreferrer" className="rv-btn">
                                            Open
                                        </a>
                                    </li>
                                ))}
                            </ul>
                        )}
                        <p className="text-xs text-ink-muted">
                            Links work for 15 minutes. Reload the page for new ones.
                        </p>
                    </section>

                    <section className="rv-card flex flex-col gap-3">
                        <h2 className="font-medium">Property</h2>
                        <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm">
                            <dt className="text-ink-muted">Address</dt>
                            <dd>{property.address ?? 'Not given yet'}</dd>
                            <dt className="text-ink-muted">Plot size</dt>
                            <dd className="rv-figure">{property.plot_size_sqm.toLocaleString('en-NG')} m²</dd>
                            <dt className="text-ink-muted">Use</dt>
                            <dd>{label(property.intended_use)}</dd>
                            <dt className="text-ink-muted">On the site</dt>
                            <dd>{label(property.site_condition)}</dd>
                            <dt className="text-ink-muted">Owner wants</dt>
                            <dd>{label(property.development_type)}</dd>
                            {property.existing_structure && (
                                <>
                                    <dt className="text-ink-muted">Existing building</dt>
                                    <dd>{property.existing_structure}</dd>
                                </>
                            )}
                        </dl>
                        <p className="text-sm whitespace-pre-line">{property.description}</p>
                    </section>

                    {property.photos.length > 0 && (
                        <section className="rv-card flex flex-col gap-3">
                            <h2 className="font-medium">Photos</h2>
                            <div className="grid grid-cols-2 gap-2 md:grid-cols-3">
                                {property.photos.map((photo) => (
                                    <a key={photo.key} href={photo.url} target="_blank" rel="noreferrer">
                                        <img
                                            src={photo.url}
                                            alt={photo.original_name}
                                            className="aspect-[4/3] w-full rounded-sm object-cover"
                                        />
                                    </a>
                                ))}
                            </div>
                        </section>
                    )}
                </div>

                <aside className="flex flex-col gap-6">
                    <section className="rv-card flex flex-col gap-1 text-sm">
                        <h2 className="mb-1 font-medium">Owner</h2>
                        <span>{owner.name}</span>
                        <span className="text-ink-muted">{owner.email}</span>
                        <span className="text-ink-muted">{owner.phone}</span>
                    </section>

                    {property.title_status === 'pending' ? (
                        <Form
                            action={`/admin/properties/${property.id}/title-review`}
                            method="post"
                            className="rv-card flex flex-col gap-4"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <h2 className="font-medium">Your verdict</h2>
                                    <fieldset className="flex flex-col gap-2">
                                        <legend className="sr-only">Verdict</legend>
                                        {(['verified', 'rejected'] as const).map((value) => (
                                            <label key={value} className="flex items-center gap-2 text-sm">
                                                <input
                                                    type="radio"
                                                    name="verdict"
                                                    value={value}
                                                    checked={verdict === value}
                                                    onChange={() => setVerdict(value)}
                                                    className="accent-primary"
                                                />
                                                {value === 'verified'
                                                    ? 'Verify: documents match the listing'
                                                    : 'Reject: the owner must fix something'}
                                            </label>
                                        ))}
                                        {errors.verdict && <p className="text-sm text-danger">{errors.verdict}</p>}
                                    </fieldset>

                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="note" className="text-sm font-medium">
                                            Note to the owner{verdict === 'rejected' ? '' : ' (optional)'}
                                        </label>
                                        <textarea
                                            id="note"
                                            name="note"
                                            rows={4}
                                            required={verdict === 'rejected'}
                                            aria-invalid={errors.note ? true : undefined}
                                            className="rounded-sm border border-line bg-surface p-3 text-sm aria-invalid:border-danger"
                                        />
                                        {errors.note && <p className="text-sm text-danger">{errors.note}</p>}
                                    </div>

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className={`rv-btn justify-center ${verdict === 'rejected' ? 'rv-btn-danger' : 'rv-btn-primary'}`}
                                    >
                                        {verdict === 'rejected' ? 'Reject title' : 'Verify title'}
                                    </button>
                                </>
                            )}
                        </Form>
                    ) : (
                        <section className="rv-card flex flex-col gap-2 text-sm">
                            <h2 className="font-medium">Title review</h2>
                            <StatusBadge value={property.title_status} prefix="Title" />
                            {property.title_note && <p className="text-ink-muted">{property.title_note}</p>}
                            <p className="text-xs text-ink-muted">
                                New or removed title documents send it back for review.
                            </p>
                        </section>
                    )}
                </aside>
            </div>
        </>
    );
}

Show.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

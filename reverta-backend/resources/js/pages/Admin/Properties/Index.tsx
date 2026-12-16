import { Form, Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { StatusBadge } from '../../../components/StatusBadge';
import AdminLayout from '../../../layouts/AdminLayout';
import { formatDate, label } from '../../../lib/labels';
import type { Page, Property } from '../../../types';

interface Filters {
    q: string;
    title_status: string;
    status: string;
    state: string;
    city: string;
    site_condition: string;
    development_type: string;
    intended_use: string;
    min_sqm: number;
    max_sqm: number;
}

interface Props {
    properties: Page<Property>;
    filters: Filters;
    states: string[];
    awaiting_review: number;
}

const selects: { name: Exclude<keyof Filters, 'min_sqm' | 'max_sqm'>; label: string; options: string[] }[] = [
    { name: 'title_status', label: 'Title', options: ['pending', 'verified', 'rejected'] },
    { name: 'status', label: 'Listing', options: ['listed', 'in_talks', 'in_deal', 'developed', 'handed_back'] },
    { name: 'site_condition', label: 'On the site', options: ['bare_land', 'existing_building'] },
    { name: 'development_type', label: 'Wanted', options: ['new_build', 'renovation', 'rebuild'] },
    { name: 'intended_use', label: 'Use', options: ['residential', 'commercial', 'mixed_use', 'industrial'] },
];

export default function Index({ properties, filters, states, awaiting_review }: Props) {
    const reviewing = filters.title_status === 'pending';
    const active = Object.values(filters).filter(Boolean).length;
    const filtered = active > 0;

    return (
        <>
            <Head title="Properties" />

            <div className="flex flex-col gap-3">
                <h1 className="font-display text-2xl font-bold tracking-[-0.02em]">Properties</h1>
                <nav className="flex gap-2" aria-label="Presets">
                    <Link
                        href="/admin/properties"
                        aria-current={!filtered ? 'page' : undefined}
                        className="rv-btn aria-[current=page]:border-primary aria-[current=page]:text-primary"
                    >
                        All listings
                    </Link>
                    <Link
                        href="/admin/properties?title_status=pending"
                        aria-current={reviewing && active === 1 ? 'page' : undefined}
                        className="rv-btn aria-[current=page]:border-primary aria-[current=page]:text-primary"
                    >
                        Awaiting review
                        <span className="rv-badge rv-badge-warning">{awaiting_review}</span>
                    </Link>
                </nav>
            </div>

            <Form
                action="/admin/properties"
                method="get"
                className="rv-card grid grid-cols-2 items-end gap-3 md:flex md:flex-wrap"
            >
                <div className="col-span-2 flex min-w-48 flex-1 flex-col gap-1">
                    <label htmlFor="q" className="text-sm font-medium">
                        Search
                    </label>
                    <input
                        id="q"
                        name="q"
                        type="search"
                        defaultValue={filters.q}
                        placeholder="Title, area or city"
                        className="h-10 rounded-sm border border-line bg-surface px-3"
                    />
                </div>

                {selects.map((select) => (
                    <FilterSelect
                        key={select.name}
                        name={select.name}
                        label={select.label}
                        value={filters[select.name]}
                        options={select.options.map((value) => [value, label(value)])}
                    />
                ))}
                <FilterSelect
                    name="state"
                    label="State"
                    value={filters.state}
                    options={states.map((state) => [state, state])}
                />

                <div className="col-span-2 flex min-w-0 flex-col gap-1 md:w-36">
                    <label htmlFor="city" className="text-sm font-medium">
                        City
                    </label>
                    <input
                        id="city"
                        name="city"
                        defaultValue={filters.city}
                        className="h-10 w-full rounded-sm border border-line bg-surface px-3"
                    />
                </div>

                <fieldset className="col-span-2 min-w-0">
                    <legend className="mb-1 text-sm font-medium">Plot size (m²)</legend>
                    <div className="flex gap-2">
                        {(['min_sqm', 'max_sqm'] as const).map((name) => (
                            <input
                                key={name}
                                name={name}
                                type="number"
                                min={1}
                                defaultValue={filters[name] || ''}
                                placeholder={name === 'min_sqm' ? 'Min' : 'Max'}
                                aria-label={name === 'min_sqm' ? 'Smallest plot size' : 'Largest plot size'}
                                className="h-10 w-full min-w-0 rounded-sm md:w-24 border border-line bg-surface px-3"
                            />
                        ))}
                    </div>
                </fieldset>

                <div className="col-span-2 flex gap-2">
                    <button type="submit" className="rv-btn rv-btn-primary">
                        Filter
                    </button>
                    {filtered && (
                        <Link href="/admin/properties" className="rv-btn rv-btn-ghost">
                            Clear
                        </Link>
                    )}
                </div>
            </Form>

            <p className="text-sm text-ink-muted">
                {properties.total === 1 ? '1 listing' : `${properties.total} listings`}
                {reviewing && ', oldest first'}
            </p>

            {properties.data.length === 0 ? (
                <p className="rv-card text-ink-muted">No listings match these filters.</p>
            ) : (
                <ul className="flex flex-col gap-2">
                    {properties.data.map((property) => (
                        <li key={property.id}>
                            <Link
                                href={`/admin/properties/${property.id}`}
                                className="rv-card flex flex-col gap-2 hover:border-ink-muted md:flex-row md:items-center md:justify-between"
                            >
                                <span className="flex flex-col">
                                    <span className="font-medium">{property.title}</span>
                                    <span className="text-sm text-ink-muted">
                                        {property.area}, {property.city}, {property.state} ·{' '}
                                        {label(property.site_condition)} · {property.owner?.name} · listed{' '}
                                        {formatDate(property.created_at)}
                                    </span>
                                </span>
                                <span className="flex shrink-0 gap-2">
                                    <StatusBadge value={property.title_status} prefix="Title" />
                                    <StatusBadge value={property.status} />
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}

            {properties.last_page > 1 && (
                <nav className="flex items-center gap-2" aria-label="Pages">
                    {properties.prev_page_url && (
                        <Link href={properties.prev_page_url} className="rv-btn">
                            Previous
                        </Link>
                    )}
                    <span className="text-sm text-ink-muted">
                        Page {properties.current_page} of {properties.last_page}
                    </span>
                    {properties.next_page_url && (
                        <Link href={properties.next_page_url} className="rv-btn">
                            Next
                        </Link>
                    )}
                </nav>
            )}
        </>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

function FilterSelect({
    name,
    label: text,
    value,
    options,
}: {
    name: string;
    label: string;
    value: string;
    options: [string, string][];
}) {
    return (
        <div className="flex min-w-0 flex-col gap-1">
            <label htmlFor={name} className="text-sm font-medium">
                {text}
            </label>
            <select
                id={name}
                name={name}
                defaultValue={value}
                className="h-10 rounded-sm border border-line bg-surface px-3"
            >
                <option value="">Any</option>
                {options.map(([optionValue, optionLabel]) => (
                    <option key={optionValue} value={optionValue}>
                        {optionLabel}
                    </option>
                ))}
            </select>
        </div>
    );
}

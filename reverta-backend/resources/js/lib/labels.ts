// Readable names for the values the backend stores.
export const labels: Record<string, string> = {
    residential: 'Residential',
    commercial: 'Commercial',
    mixed_use: 'Mixed use',
    industrial: 'Industrial',
    bare_land: 'Bare land',
    existing_building: 'Existing building',
    new_build: 'New build',
    renovation: 'Renovation',
    rebuild: 'Demolish and rebuild',
    c_of_o: 'Certificate of Occupancy',
    survey: 'Survey plan',
    deed: 'Deed',
    other: 'Other document',
    pending: 'Pending',
    verified: 'Verified',
    rejected: 'Rejected',
    listed: 'Listed',
    in_talks: 'In talks',
    in_deal: 'In deal',
    developed: 'Developed',
    handed_back: 'Handed back',
};

export function label(value: string | null | undefined) {
    return value ? (labels[value] ?? value) : '';
}

export function formatDate(iso: string) {
    return new Date(iso).toLocaleDateString('en-NG', { day: 'numeric', month: 'short', year: 'numeric' });
}

export function formatNaira(kobo: number) {
    return `₦${(kobo / 100).toLocaleString('en-NG')}`;
}

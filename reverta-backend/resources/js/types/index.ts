// Props that bootstrap/app.go shares with every page.
export interface SharedProps {
    name: string;
    status: string | null;
    admin: { name: string; email: string } | null;
    [key: string]: unknown;
}

export interface FileLink {
    key: string;
    type?: string;
    original_name: string;
    mime: string;
    size: number;
    uploaded_at: string;
    url: string;
}

export interface Person {
    id: number;
    name: string;
    email: string;
    phone: string;
}

export interface Property {
    id: number;
    owner_id: number;
    title: string;
    state: string;
    city: string;
    area: string;
    address?: string;
    plot_size_sqm: number;
    intended_use: string;
    site_condition: string;
    development_type: string;
    existing_structure: string | null;
    description: string;
    desired_terms: string | null;
    title_status: 'pending' | 'verified' | 'rejected';
    title_note: string | null;
    status: string;
    created_at: string;
    owner?: Person;
}

export interface Page<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

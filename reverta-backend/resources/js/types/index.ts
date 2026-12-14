// Props that bootstrap/app.go shares with every page.
export interface SharedProps {
    name: string;
    status: string | null;
    admin: { name: string; email: string } | null;
    [key: string]: unknown;
}

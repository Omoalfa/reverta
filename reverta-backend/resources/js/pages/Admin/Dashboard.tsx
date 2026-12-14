import { Form, Head } from '@inertiajs/react';

interface Props {
    admin: { name: string; email: string };
}

export default function Dashboard({ admin }: Props) {
    return (
        <>
            <Head title="Admin" />

            <main className="flex min-h-screen flex-col gap-4 bg-zinc-50 p-8 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
                <header className="flex items-center justify-between">
                    <h1 className="text-lg font-semibold">Reverta admin</h1>

                    <Form action="/admin/logout" method="post">
                        <button type="submit" className="text-sm underline underline-offset-4">
                            Log out
                        </button>
                    </Form>
                </header>

                <p className="text-sm text-zinc-600 dark:text-zinc-400">
                    Signed in as {admin.name} ({admin.email})
                </p>
            </main>
        </>
    );
}

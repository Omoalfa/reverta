import { Head } from '@inertiajs/react';

import logo from '../assets/reverta-logo.svg';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={error.message} />

            <main className="flex min-h-screen flex-col items-center justify-center gap-6 bg-bg px-6 text-center text-ink">
                <img src={logo} alt="Reverta" className="w-28" />
                <div className="flex flex-col gap-2">
                    <p className="rv-figure text-5xl font-bold text-primary">{error.status}</p>
                    <p className="text-ink-muted">{error.message}</p>
                </div>
                <a href="/" className="rv-btn">
                    Go to the home page
                </a>
            </main>
        </>
    );
}

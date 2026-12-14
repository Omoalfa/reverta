import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · Reverta` : 'Reverta'),
    progress: {
        // Canopy Green, the --primary token.
        color: '#0E5E4A',
    },
});

import { Form, Head } from '@inertiajs/react';

import logo from '../../assets/reverta-logo.svg';

export default function Login() {
    return (
        <>
            <Head title="Admin login" />

            <main className="flex min-h-screen items-center justify-center bg-bg px-6 py-12 text-ink">
                <div className="flex w-full max-w-sm flex-col gap-6">
                    <div className="flex flex-col gap-1">
                        <img src={logo} alt="Reverta" className="w-32" />
                        <span className="text-xs font-medium tracking-wide text-ink-muted uppercase">Admin</span>
                    </div>

                    <h1 className="font-display text-2xl font-bold tracking-[-0.02em]">Log in</h1>

                    <Form
                        action="/admin/login"
                        method="post"
                        resetOnError={['password']}
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field
                                    label="Email"
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    error={errors.email}
                                    autoFocus
                                />
                                <Field
                                    label="Password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    error={errors.password}
                                />

                                <label className="flex items-center gap-2 text-sm">
                                    <input type="checkbox" name="remember" value="1" className="accent-primary" />
                                    Remember me
                                </label>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rv-btn rv-btn-primary justify-center"
                                >
                                    {processing ? 'Logging in…' : 'Log in'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </main>
        </>
    );
}

function Field({ label, error, ...input }: { label: string; error?: string } & React.ComponentProps<'input'>) {
    const id = `admin-${input.name}`;

    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={id} className="text-sm font-medium">
                {label}
            </label>
            <input
                id={id}
                required
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? `${id}-error` : undefined}
                className="h-10 rounded-sm border border-line bg-surface px-3 text-ink aria-invalid:border-danger"
                {...input}
            />
            {error && (
                <p id={`${id}-error`} className="text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}

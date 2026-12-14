import { Form, Head } from '@inertiajs/react';

export default function Login() {
    return (
        <>
            <Head title="Admin login" />

            <main className="flex min-h-screen items-center justify-center bg-zinc-50 p-6 dark:bg-zinc-950">
                <Form
                    action="/admin/login"
                    method="post"
                    resetOnError={['password']}
                    className="flex w-full max-w-sm flex-col gap-4 rounded-lg bg-white p-8 shadow-sm dark:bg-zinc-900"
                >
                    {({ errors, processing }) => (
                        <>
                            <h1 className="text-lg font-semibold text-zinc-900 dark:text-zinc-100">Reverta admin</h1>

                            <label className="flex flex-col gap-1 text-sm text-zinc-700 dark:text-zinc-300">
                                Email
                                <input
                                    type="email"
                                    name="email"
                                    autoComplete="username"
                                    required
                                    autoFocus
                                    className="rounded-md border border-zinc-300 px-3 py-2 dark:border-zinc-700 dark:bg-zinc-800"
                                />
                                {errors.email && <span className="text-red-600">{errors.email}</span>}
                            </label>

                            <label className="flex flex-col gap-1 text-sm text-zinc-700 dark:text-zinc-300">
                                Password
                                <input
                                    type="password"
                                    name="password"
                                    autoComplete="current-password"
                                    required
                                    className="rounded-md border border-zinc-300 px-3 py-2 dark:border-zinc-700 dark:bg-zinc-800"
                                />
                                {errors.password && <span className="text-red-600">{errors.password}</span>}
                            </label>

                            <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                <input type="checkbox" name="remember" value="1" />
                                Remember me
                            </label>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900"
                            >
                                Log in
                            </button>
                        </>
                    )}
                </Form>
            </main>
        </>
    );
}

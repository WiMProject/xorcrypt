import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { AuthShell } from '@/components/AuthShell';
import { HttpError, http } from '@/lib/http';

export default function Login() {
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [remember, setRemember] = useState(false);
    const [pending, setPending] = useState(false);
    const [status, setStatus] = useState<string | null>(null);
    const [errors, setErrors] = useState<Record<string, string[]>>({});

    async function submit(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setPending(true);
        setStatus('Checking credentials…');
        setErrors({});

        try {
            await http.post('/login', { email, password, remember });
            window.location.assign('/dashboard');
        } catch (err) {
            const failure = err instanceof HttpError ? err : null;
            setErrors(failure?.errors ?? {});
            setStatus(failure?.firstError() ?? 'Could not sign in.');
            setPending(false);
        }
    }

    return (
        <AuthShell title="Sign in" meta="Sign in to the XORCIST encoder.">
            <h1 className="page-title">Sign in</h1>
            <p className="mt-3 text-[15px] leading-relaxed text-muted">
                Use the email on your account. New here?{' '}
                <Link href="/register" className="link">
                    Create one
                </Link>
                .
            </p>

            <form className="mt-8 flex flex-col gap-5" onSubmit={submit} noValidate>
                <div>
                    <label htmlFor="email" className="label mb-2 block text-ink">
                        Email
                    </label>
                    <input
                        id="email"
                        name="email"
                        type="email"
                        autoComplete="email"
                        required
                        className="field"
                        value={email}
                        onChange={(event) => setEmail(event.target.value)}
                        aria-invalid={errors.email ? 'true' : undefined}
                        aria-describedby={errors.email ? 'email-error' : undefined}
                    />
                    {errors.email ? (
                        <p id="email-error" className="field-error">
                            {errors.email[0]}
                        </p>
                    ) : null}
                </div>

                <div>
                    <label htmlFor="password" className="label mb-2 block text-ink">
                        Password
                    </label>
                    <input
                        id="password"
                        name="password"
                        type="password"
                        autoComplete="current-password"
                        required
                        className="field"
                        value={password}
                        onChange={(event) => setPassword(event.target.value)}
                        aria-invalid={errors.password ? 'true' : undefined}
                        aria-describedby={errors.password ? 'password-error' : undefined}
                    />
                    {errors.password ? (
                        <p id="password-error" className="field-error">
                            {errors.password[0]}
                        </p>
                    ) : null}
                </div>

                <label className="flex items-center gap-3 text-[14px] text-muted">
                    <input
                        type="checkbox"
                        className="h-4 w-4 accent-accent"
                        checked={remember}
                        onChange={(event) => setRemember(event.target.checked)}
                    />
                    Keep me signed in
                </label>

                <button type="submit" className="btn btn--primary w-full" disabled={pending}>
                    {pending ? 'Signing in…' : 'Sign in'}
                </button>

                <p className="min-h-[20px] text-[13px] text-muted" role="status" aria-live="polite">
                    {status}
                </p>
            </form>
        </AuthShell>
    );
}

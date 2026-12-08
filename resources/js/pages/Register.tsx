import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { AuthShell } from '@/components/AuthShell';
import { HttpError, http } from '@/lib/http';

export default function Register() {
    const [form, setForm] = useState({ name: '', email: '', phone: '', password: '', password_confirmation: '' });
    const [pending, setPending] = useState(false);
    const [status, setStatus] = useState<string | null>(null);
    const [errors, setErrors] = useState<Record<string, string[]>>({});

    function set(field: keyof typeof form, value: string) {
        setForm((current) => ({ ...current, [field]: value }));
    }

    async function submit(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setPending(true);
        setStatus('Creating the account…');
        setErrors({});

        try {
            await http.post('/register', form);
            window.location.assign('/dashboard');
        } catch (err) {
            const failure = err instanceof HttpError ? err : null;
            setErrors(failure?.errors ?? {});
            setStatus(failure?.firstError() ?? 'Could not create the account.');
            setPending(false);
        }
    }

    return (
        <AuthShell title="Create an account" meta="Create a XORCIST account and start a trial.">
            <h1 className="page-title">Create an account</h1>
            <p className="mt-3 text-[15px] leading-relaxed text-muted">
                The trial opens the encoder for 3 or 7 days. Already registered?{' '}
                <Link href="/login" className="link">
                    Sign in
                </Link>
                .
            </p>

            <form className="mt-8 flex flex-col gap-5" onSubmit={submit} noValidate>
                <div>
                    <label htmlFor="name" className="label mb-2 block text-ink">
                        Name
                    </label>
                    <input
                        id="name"
                        name="name"
                        autoComplete="name"
                        required
                        className="field"
                        value={form.name}
                        onChange={(event) => set('name', event.target.value)}
                        aria-invalid={errors.name ? 'true' : undefined}
                        aria-describedby={errors.name ? 'name-error' : undefined}
                    />
                    {errors.name ? (
                        <p id="name-error" className="field-error">
                            {errors.name[0]}
                        </p>
                    ) : null}
                </div>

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
                        value={form.email}
                        onChange={(event) => set('email', event.target.value)}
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
                    <label htmlFor="phone" className="label mb-2 block text-ink">
                        WhatsApp number
                    </label>
                    <input
                        id="phone"
                        name="phone"
                        type="tel"
                        autoComplete="tel"
                        inputMode="tel"
                        placeholder="0878 1947 1008"
                        className="field"
                        value={form.phone}
                        onChange={(event) => set('phone', event.target.value)}
                        aria-invalid={errors.phone ? 'true' : undefined}
                        aria-describedby={errors.phone ? 'phone-error' : 'phone-hint'}
                    />
                    {errors.phone ? (
                        <p id="phone-error" className="field-error">
                            {errors.phone[0]}
                        </p>
                    ) : (
                        <p id="phone-hint" className="mt-1.5 text-[12px] text-faint">
                            Optional. Used for key and expiry notices.
                        </p>
                    )}
                </div>

                <div className="grid gap-5 sm:grid-cols-2">
                    <div>
                        <label htmlFor="password" className="label mb-2 block text-ink">
                            Password
                        </label>
                        <input
                            id="password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            required
                            className="field"
                            value={form.password}
                            onChange={(event) => set('password', event.target.value)}
                            aria-invalid={errors.password ? 'true' : undefined}
                            aria-describedby={errors.password ? 'password-error' : undefined}
                        />
                        {errors.password ? (
                            <p id="password-error" className="field-error">
                                {errors.password[0]}
                            </p>
                        ) : null}
                    </div>
                    <div>
                        <label htmlFor="password_confirmation" className="label mb-2 block text-ink">
                            Repeat password
                        </label>
                        <input
                            id="password_confirmation"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                            className="field"
                            value={form.password_confirmation}
                            onChange={(event) => set('password_confirmation', event.target.value)}
                        />
                    </div>
                </div>

                <button type="submit" className="btn btn--primary w-full" disabled={pending}>
                    {pending ? 'Creating…' : 'Create account'}
                </button>

                <p className="min-h-[20px] text-[13px] text-muted" role="status" aria-live="polite">
                    {status}
                </p>
            </form>
        </AuthShell>
    );
}

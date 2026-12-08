import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatDate } from '@/lib/format';
import type { User } from '@/lib/types';

type Props = {
    account: User;
};

export default function Profile({ account }: Props) {
    const [name, setName] = useState(account.name);
    const [phone, setPhone] = useState(account.phone ?? '');
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [status, setStatus] = useState<string | null>(null);

    async function save(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        setError(null);
        setStatus(null);

        try {
            await http.patch('/profile', { name: name.trim(), phone: phone.trim() });
            setStatus('Saved.');
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not save the profile.');
        } finally {
            setSaving(false);
        }
    }

    return (
        <AppShell
            title="Profile"
            description="Your XORCIST display name and WhatsApp number."
            lead="The name shows in the header. The WhatsApp number receives key and expiry notices when a provider is configured."
        >
            <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
                <section className="card p-7">
                    <h2 className="card-title">Account details</h2>

                    <form className="mt-6 flex flex-col gap-5" onSubmit={save} noValidate>
                        <div>
                            <label htmlFor="name" className="label mb-2 block text-ink">
                                Display name
                            </label>
                            <input
                                id="name"
                                className="field"
                                autoComplete="name"
                                maxLength={120}
                                value={name}
                                onChange={(event) => setName(event.target.value)}
                            />
                        </div>

                        <div>
                            <label htmlFor="phone" className="label mb-2 block text-ink">
                                WhatsApp number
                            </label>
                            <input
                                id="phone"
                                className="field"
                                type="tel"
                                inputMode="tel"
                                autoComplete="tel"
                                placeholder="0878 1947 1008"
                                maxLength={20}
                                value={phone}
                                onChange={(event) => setPhone(event.target.value)}
                            />
                            <p className="mt-1.5 text-[12px] text-faint">
                                Local or international format. Stored as one normalized value.
                            </p>
                        </div>

                        <div>
                            <label htmlFor="email" className="label mb-2 block text-ink">
                                Email
                            </label>
                            <input id="email" className="field" value={account.email} readOnly disabled />
                            <p className="mt-1.5 text-[12px] text-faint">Email changes are not open yet.</p>
                        </div>

                        <div className="flex items-center gap-3">
                            <button type="submit" className="btn btn--primary" disabled={saving}>
                                {saving ? 'Saving…' : 'Save changes'}
                            </button>
                            <span className="min-h-[20px] text-[13px]" role="status" aria-live="polite">
                                {error ? (
                                    <span className="text-bad">{error}</span>
                                ) : status ? (
                                    <span className="text-ok">{status}</span>
                                ) : null}
                            </span>
                        </div>
                    </form>
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-6">
                        <h2 className="card-title">On this account</h2>
                        <dl className="mt-4 flex flex-col gap-3 text-[14px]">
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Role</dt>
                                <dd>
                                    <span className="tag">{account.role}</span>
                                </dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Joined</dt>
                                <dd className="mono text-ink">{formatDate(account.created_at)}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Account</dt>
                                <dd className="mono text-ink">#{account.id}</dd>
                            </div>
                        </dl>
                    </section>

                    <section className="card p-6">
                        <h2 className="card-title">Security</h2>
                        <p className="mt-3 text-[14px] leading-relaxed text-muted">
                            Signing out everywhere else is not available yet. Change the password from a future
                            settings page, or contact an admin.
                        </p>
                    </section>
                </aside>
            </div>
        </AppShell>
    );
}

import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatBytes, formatPrice } from '@/lib/format';
import type { Plan, SharedProps } from '@/lib/types';

type Props = {
    plans: Plan[];
    has_trial: boolean;
};

export default function Plans({ plans, has_trial }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const [pending, setPending] = useState<number | null>(null);
    const [error, setError] = useState<string | null>(null);

    const paid = plans.filter((plan) => !plan.is_trial);
    const trials = plans.filter((plan) => plan.is_trial);

    async function startTrial(days: number) {
        setError(null);
        setPending(days);
        try {
            await http.post('/trial', { days });
            window.location.assign('/dashboard');
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not start the trial.');
        } finally {
            setPending(null);
        }
    }

    return (
        <AppShell
            title="Plans"
            description="XORCIST plan windows, payload caps and the profile each one unlocks."
            lead="Every plan runs the same engine. The window sets how long it stays open, the cap sets the largest file, and the profile sets how many layers run."
        >
            {auth && !has_trial && trials.length > 0 ? (
                <div className="mb-10 flex flex-col gap-4 border border-line bg-surface p-6 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="card-title">Your trial is still unused</h2>
                        <p className="mt-1 text-[14px] text-muted">
                            Pick three or seven days. One trial per account, no card.
                        </p>
                    </div>
                    <div className="flex gap-3">
                        <button
                            type="button"
                            className="btn btn--secondary btn--sm"
                            disabled={pending !== null}
                            onClick={() => startTrial(3)}
                        >
                            {pending === 3 ? 'Opening…' : '3 days'}
                        </button>
                        <button
                            type="button"
                            className="btn btn--primary btn--sm"
                            disabled={pending !== null}
                            onClick={() => startTrial(7)}
                        >
                            {pending === 7 ? 'Opening…' : '7 days'}
                        </button>
                    </div>
                </div>
            ) : null}

            {error ? <p className="field-error mb-6">{error}</p> : null}

            <div className="grid gap-6 lg:grid-cols-3">
                {paid.map((plan) => (
                    <article key={plan.id} className="card flex flex-col p-7">
                        <div className="flex items-center justify-between gap-3">
                            <h2 className="card-title">{plan.name}</h2>
                            {plan.profile === 'max' ? <span className="tag tag--accent">max</span> : <span className="tag">standard</span>}
                        </div>
                        <p className="mt-5 flex items-baseline gap-2">
                            <span className="text-[40px] leading-none tracking-[-0.035em]">
                                {formatPrice(plan.price_cents, plan.currency)}
                            </span>
                            <span className="text-[13px] text-faint">/ {plan.duration_days} days</span>
                        </p>
                        <p className="mt-3 text-[14px] leading-relaxed text-muted">
                            {plan.duration_days} days of encoder access, {formatBytes(plan.max_bytes)} per file.
                        </p>

                        <dl className="mt-6 flex flex-col gap-2 border-t border-line pt-5 text-[14px]">
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Profile</dt>
                                <dd className="mono text-ink">{plan.profile}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Max payload</dt>
                                <dd className="mono text-ink">{formatBytes(plan.max_bytes)}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Window</dt>
                                <dd className="mono text-ink">{plan.duration_days} days</dd>
                            </div>
                        </dl>

                        <div className="mt-auto pt-8">
                            {auth ? (
                                <Link href="/keys" className="btn btn--primary w-full">
                                    Redeem a key
                                </Link>
                            ) : (
                                <Link href="/register" className="btn btn--primary w-full">
                                    Create an account
                                </Link>
                            )}
                            <p className="mt-3 text-center text-[12px] text-faint">
                                Paid keys are issued by resellers.
                            </p>
                        </div>
                    </article>
                ))}
            </div>

            <div className="mt-10 grid gap-6 border-t border-line pt-8 md:grid-cols-[1.2fr_1fr]">
                <div>
                    <h2 className="card-title">How a paid window opens</h2>
                    <ol className="mt-4 flex flex-col gap-3 text-[15px] leading-relaxed text-muted">
                        <li>
                            <span className="mono text-[13px] text-faint">01</span> Buy a key from a reseller. You get a
                            code in the form <span className="mono text-ink">XXXX-XXXX-XXXX-XXXX</span>.
                        </li>
                        <li>
                            <span className="mono text-[13px] text-faint">02</span> Open{' '}
                            <Link href="/keys" className="link">
                                API keys
                            </Link>{' '}
                            and paste it under “Redeem a license key”.
                        </li>
                        <li>
                            <span className="mono text-[13px] text-faint">03</span> The window opens at once. Your
                            WhatsApp number gets a confirmation when one is on file.
                        </li>
                    </ol>
                </div>
                <div className="card p-6">
                    <h2 className="card-title">What every plan includes</h2>
                    <ul className="mt-4 flex flex-col gap-2 text-[14px] text-muted">
                        <li>The full encoder, not a cut-down build.</li>
                        <li>Lua 5.1 output that runs unchanged on Luau.</li>
                        <li>Job history with the protected file kept for 30 days.</li>
                        <li>API tokens for the same endpoints the dashboard uses.</li>
                    </ul>
                </div>
            </div>
        </AppShell>
    );
}

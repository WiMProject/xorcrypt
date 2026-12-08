import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { daysLeft, formatBytes, formatDate, formatDateTime } from '@/lib/format';
import type { Access, Job } from '@/lib/types';

type Props = {
    access: Access;
    usage: {
        jobs: number;
        jobs_30d: number;
        bytes_in: number;
        bytes_out: number;
    };
    recent: Job[];
    has_trial: boolean;
};

export default function Dashboard({ access, usage, recent, has_trial }: Props) {
    const [pending, setPending] = useState<number | null>(null);
    const [error, setError] = useState<string | null>(null);

    const plan = access.plan;
    const open = access.unlimited || plan !== null;
    const remaining = daysLeft(access.expires_at);

    async function startTrial(days: number) {
        setError(null);
        setPending(days);
        try {
            await http.post('/trial', { days });
            window.location.reload();
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not start the trial.');
            setPending(null);
        }
    }

    return (
        <AppShell
            title="Dashboard"
            lead="Your window, what you have spent of it, and the last files through the engine."
            actions={
                <Link href="/encode" className="btn btn--primary">
                    Protect a script
                </Link>
            }
        >
            {!open ? (
                <div className="mb-8 flex flex-col gap-5 border border-line bg-surface p-6 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="card-title">No open window</h2>
                        <p className="mt-1 max-w-[56ch] text-[14px] leading-relaxed text-muted">
                            Redeem a license key from a reseller, or use the one trial this account has.
                        </p>
                        {error ? <p className="field-error mt-2">{error}</p> : null}
                    </div>
                    <div className="flex flex-wrap gap-3">
                        <Link href="/keys" className="btn btn--secondary btn--sm">
                            Redeem a key
                        </Link>
                        {has_trial ? (
                            <>
                                <button
                                    type="button"
                                    className="btn btn--secondary btn--sm"
                                    disabled={pending !== null}
                                    onClick={() => startTrial(3)}
                                >
                                    {pending === 3 ? 'Opening…' : '3 day trial'}
                                </button>
                                <button
                                    type="button"
                                    className="btn btn--primary btn--sm"
                                    disabled={pending !== null}
                                    onClick={() => startTrial(7)}
                                >
                                    {pending === 7 ? 'Opening…' : '7 day trial'}
                                </button>
                            </>
                        ) : null}
                    </div>
                </div>
            ) : null}

            <div className="grid gap-6 lg:grid-cols-[1.35fr_1fr]">
                <section className="card p-7">
                    <div className="flex items-start justify-between gap-4">
                        <div>
                            <p className="label">Current plan</p>
                            <h2 className="mt-2 text-[30px] leading-none tracking-[-0.03em]">
                                {access.unlimited ? 'Administrator' : plan ? plan.name : 'No plan'}
                            </h2>
                        </div>
                        <span className={open ? 'tag tag--ok' : 'tag'}>{open ? 'active' : 'inactive'}</span>
                    </div>

                    <dl className="mt-8 grid grid-cols-2 gap-x-6 gap-y-5 border-t border-line pt-6 text-[14px]">
                        <div>
                            <dt className="text-muted">Ends</dt>
                            <dd className="mono mt-1 text-ink">{formatDate(access.expires_at)}</dd>
                        </div>
                        <div>
                            <dt className="text-muted">Days left</dt>
                            <dd className="mono mt-1 text-ink">{remaining === null ? 'Unlimited' : remaining}</dd>
                        </div>
                        <div>
                            <dt className="text-muted">Profile ceiling</dt>
                            <dd className="mono mt-1 text-ink">{access.profile || 'none'}</dd>
                        </div>
                        <div>
                            <dt className="text-muted">Max payload</dt>
                            <dd className="mono mt-1 text-ink">
                                {access.max_bytes === 0 ? 'Unlimited' : formatBytes(access.max_bytes)}
                            </dd>
                        </div>
                    </dl>

                    <div className="mt-7 flex flex-wrap gap-3">
                        <Link href="/keys" className="btn btn--secondary btn--sm">
                            Redeem a key
                        </Link>
                        <Link href="/plans" className="btn btn--quiet btn--sm">
                            Compare plans
                        </Link>
                    </div>
                </section>

                <section className="grid gap-6 sm:grid-cols-2 lg:grid-cols-1">
                    <div className="card p-7">
                        <p className="label">Jobs protected</p>
                        <p className="mt-2 text-[38px] leading-none tracking-[-0.03em]">{usage.jobs}</p>
                        <p className="mt-2 text-[13px] text-faint">{usage.jobs_30d} in the last 30 days</p>
                    </div>
                    <div className="card p-7">
                        <p className="label">Through the engine</p>
                        <p className="mt-2 text-[38px] leading-none tracking-[-0.03em]">{formatBytes(usage.bytes_in)}</p>
                        <p className="mt-2 text-[13px] text-faint">
                            {formatBytes(usage.bytes_out)} written back
                        </p>
                    </div>
                </section>
            </div>

            <section className="mt-10">
                <div className="mb-4 flex items-center justify-between">
                    <h2 className="card-title">Recent jobs</h2>
                    <Link href="/jobs" className="link text-[14px]">
                        All jobs
                    </Link>
                </div>

                <div className="card overflow-hidden">
                    {recent.length === 0 ? (
                        <div className="flex flex-col items-start gap-3 p-8">
                            <p className="text-[15px] text-muted">Nothing has been through the engine yet.</p>
                            <Link href="/encode" className="btn btn--secondary btn--sm">
                                Open the encoder
                            </Link>
                        </div>
                    ) : (
                        <table className="table">
                            <thead>
                                <tr>
                                    <th>Name</th>
                                    <th>Profile</th>
                                    <th>Size</th>
                                    <th>Created</th>
                                    <th />
                                </tr>
                            </thead>
                            <tbody>
                                {recent.map((job) => (
                                    <tr key={job.id}>
                                        <td>
                                            <Link href={`/jobs/${job.id}`} className="text-ink no-underline hover:underline">
                                                {job.name}
                                            </Link>
                                        </td>
                                        <td className="mono text-muted">{job.profile}</td>
                                        <td className="mono text-muted">
                                            {formatBytes(job.bytes_in)} → {formatBytes(job.bytes_out)}
                                        </td>
                                        <td className="text-muted">{formatDateTime(job.created_at)}</td>
                                        <td className="text-right">
                                            <Link href={`/jobs/${job.id}`} className="link text-[13px]">
                                                Open
                                            </Link>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            </section>
        </AppShell>
    );
}

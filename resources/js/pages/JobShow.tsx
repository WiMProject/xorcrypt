import { Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatBytes, formatDateTime } from '@/lib/format';

type Stats = {
    strings: number;
    numbers: number;
    flattened?: number;
    states?: number;
    dead: number;
    layers: number;
};

type Job = {
    id: number;
    name: string;
    profile: string;
    status: string;
    bytes_in: number;
    bytes_out: number;
    stats: string | null;
    output: string | null;
    created_at: string;
};

type Props = {
    job: Job;
};

function parseStats(raw: string | null): Stats | null {
    if (!raw) {
        return null;
    }
    try {
        return JSON.parse(raw) as Stats;
    } catch {
        return null;
    }
}

export default function JobShow({ job }: Props) {
    const stats = useMemo(() => parseStats(job.stats), [job.stats]);
    const [copied, setCopied] = useState(false);
    const [pending, setPending] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function copy() {
        if (!job.output) {
            return;
        }
        await navigator.clipboard.writeText(job.output);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1600);
    }

    function download() {
        if (!job.output) {
            return;
        }
        const blob = new Blob([job.output], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const anchor = document.createElement('a');
        anchor.href = url;
        anchor.download = `${job.name.replace(/\.lua$/i, '')}.protected.lua`;
        anchor.click();
        URL.revokeObjectURL(url);
    }

    async function remove() {
        const ok = window.confirm(`Delete ${job.name}? The protected file goes with it.`);
        if (!ok) {
            return;
        }

        setError(null);
        setPending(true);

        try {
            await http.delete(`/jobs/${job.id}`);
            window.location.assign('/jobs');
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not delete the job.');
            setPending(false);
        }
    }

    return (
        <AppShell
            title={job.name}
            description={`Protected Lua output for ${job.name}.`}
            lead={`${job.profile} profile · ${formatDateTime(job.created_at)}`}
            actions={
                <>
                    <Link href="/jobs" className="btn btn--secondary">
                        All jobs
                    </Link>
                    <button type="button" className="btn btn--danger" disabled={pending} onClick={remove}>
                        {pending ? 'Deleting…' : 'Delete'}
                    </button>
                </>
            }
        >
            {error ? <p className="field-error mb-4">{error}</p> : null}

            <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
                <section className="card overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-3">
                        <div className="flex items-center gap-2 text-[13px] text-muted">
                            <span className="h-1.5 w-1.5 rounded-full bg-ok" />
                            protected output
                        </div>
                        <div className="flex gap-2">
                            <button type="button" className="btn btn--secondary btn--sm" onClick={copy}>
                                {copied ? 'Copied' : 'Copy'}
                            </button>
                            <button type="button" className="btn btn--primary btn--sm" onClick={download}>
                                Download
                            </button>
                        </div>
                    </div>

                    <pre className="code max-h-[560px] overflow-auto p-5 text-[12px] leading-[1.7] text-panel-muted">
                        <code>{job.output ?? 'The output was removed.'}</code>
                    </pre>

                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line px-5 py-3 text-[12px] text-faint">
                        <span>Lua 5.1 target, runs on Luau</span>
                        <span className="mono">{formatBytes(job.bytes_out)} written</span>
                    </div>
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-6">
                        <h2 className="card-title">Stats</h2>
                        <dl className="mt-5 flex flex-col gap-3 text-[14px]">
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Profile</dt>
                                <dd className="mono text-ink">{job.profile}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Status</dt>
                                <dd>
                                    <span className={job.status === 'done' ? 'tag tag--ok' : 'tag tag--warn'}>
                                        {job.status}
                                    </span>
                                </dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Bytes in</dt>
                                <dd className="mono text-ink">{formatBytes(job.bytes_in)}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Bytes out</dt>
                                <dd className="mono text-ink">{formatBytes(job.bytes_out)}</dd>
                            </div>
                            {stats ? (
                                <>
                                    <div className="mt-1 h-px bg-line" />
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-muted">Strings</dt>
                                        <dd className="mono text-ink">{stats.strings}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-muted">Numbers</dt>
                                        <dd className="mono text-ink">{stats.numbers}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-muted">Flattened</dt>
                                        <dd className="mono text-ink">{stats.flattened ?? stats.states ?? 0}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-muted">Dead paths</dt>
                                        <dd className="mono text-ink">{stats.dead}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-muted">Layers</dt>
                                        <dd className="mono text-ink">{stats.layers}</dd>
                                    </div>
                                </>
                            ) : null}
                        </dl>
                    </section>

                    <section className="card p-6">
                        <h2 className="card-title">Keeping it</h2>
                        <p className="mt-3 text-[14px] leading-relaxed text-muted">
                            Output is kept for 30 days, then pruned. Download anything you still need before then.
                        </p>
                        <Link href="/encode" className="btn btn--secondary btn--sm mt-4 w-full">
                            Protect another
                        </Link>
                    </section>
                </aside>
            </div>
        </AppShell>
    );
}

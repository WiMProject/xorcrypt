import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatBytes, formatDateTime } from '@/lib/format';
import type { Job } from '@/lib/types';

type Props = {
    jobs: Job[];
};

export default function Jobs({ jobs: initial }: Props) {
    const [jobs, setJobs] = useState(initial);
    const [pending, setPending] = useState<number | null>(null);
    const [error, setError] = useState<string | null>(null);

    async function remove(job: Job) {
        const ok = window.confirm(`Delete ${job.name}? The protected file goes with it.`);
        if (!ok) {
            return;
        }

        setError(null);
        setPending(job.id);

        try {
            await http.delete(`/jobs/${job.id}`);
            setJobs((current) => current.filter((item) => item.id !== job.id));
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not delete the job.');
        } finally {
            setPending(null);
        }
    }

    return (
        <AppShell
            title="Jobs"
            description="Every file that has been through the XORCIST engine."
            lead="Each job keeps its protected output for 30 days. Open one to copy it or download the file."
            actions={
                <Link href="/encode" className="btn btn--primary">
                    Protect a script
                </Link>
            }
        >
            {error ? <p className="field-error mb-4">{error}</p> : null}

            <div className="card overflow-hidden">
                {jobs.length === 0 ? (
                    <div className="flex flex-col items-start gap-4 p-8">
                        <div>
                            <h2 className="card-title">Nothing here yet</h2>
                            <p className="mt-1 max-w-[52ch] text-[14px] leading-relaxed text-muted">
                                Put a chunk through the encoder and it shows up here with its size, profile and
                                output.
                            </p>
                        </div>
                        <Link href="/encode" className="btn btn--secondary btn--sm">
                            Open the encoder
                        </Link>
                    </div>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="table">
                            <thead>
                                <tr>
                                    <th>Name</th>
                                    <th>Profile</th>
                                    <th>Status</th>
                                    <th>Size</th>
                                    <th>Created</th>
                                    <th />
                                </tr>
                            </thead>
                            <tbody>
                                {jobs.map((job) => (
                                    <tr key={job.id}>
                                        <td>
                                            <Link
                                                href={`/jobs/${job.id}`}
                                                className="text-ink no-underline hover:underline"
                                            >
                                                {job.name}
                                            </Link>
                                        </td>
                                        <td className="mono text-muted">{job.profile}</td>
                                        <td>
                                            <span className={job.status === 'done' ? 'tag tag--ok' : 'tag tag--warn'}>
                                                {job.status}
                                            </span>
                                        </td>
                                        <td className="mono whitespace-nowrap text-muted">
                                            {formatBytes(job.bytes_in)} → {formatBytes(job.bytes_out)}
                                        </td>
                                        <td className="whitespace-nowrap text-muted">{formatDateTime(job.created_at)}</td>
                                        <td>
                                            <div className="flex items-center justify-end gap-1">
                                                <Link href={`/jobs/${job.id}`} className="btn btn--quiet btn--sm">
                                                    Open
                                                </Link>
                                                <button
                                                    type="button"
                                                    className="btn btn--danger btn--sm"
                                                    disabled={pending === job.id}
                                                    onClick={() => remove(job)}
                                                >
                                                    {pending === job.id ? 'Deleting…' : 'Delete'}
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            <p className="mt-4 text-[13px] text-faint">
                Output is removed automatically after 30 days. Delete a job early and it is gone for good.
            </p>
        </AppShell>
    );
}

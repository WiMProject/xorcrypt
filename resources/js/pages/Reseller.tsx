import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatDateTime, formatPrice } from '@/lib/format';
import type { LedgerRow, LicenseKey, Plan } from '@/lib/types';

type Props = {
    balance: number;
    unused: number;
    ledger: LedgerRow[];
    keys: LicenseKey[];
    plans: Plan[];
};

type Generated = {
    plan: string;
    keys: string[];
    count: number;
};

export default function Reseller({ balance, unused, ledger, keys: initial, plans }: Props) {
    const [keys, setKeys] = useState(initial);
    const [credits, setCredits] = useState(balance);
    const [open, setOpen] = useState(unused);
    const [rows, setRows] = useState(ledger);

    const [planId, setPlanId] = useState(plans[0]?.id ?? 0);
    const [quantity, setQuantity] = useState('1');
    const [generating, setGenerating] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [generated, setGenerated] = useState<Generated | null>(null);
    const [copied, setCopied] = useState(false);

    const [revoking, setRevoking] = useState<number | null>(null);

    async function generate(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setGenerating(true);
        setError(null);
        setGenerated(null);
        setCopied(false);

        try {
            const response = await http.post<Generated>('/reseller/keys', {
                plan_id: planId,
                quantity: Number(quantity),
            });
            setGenerated(response);
            setCredits((current) => Math.max(0, current - response.count));
            setOpen((current) => current + response.count);
            setRows((current) => [
                {
                    id: Date.now(),
                    amount: -response.count,
                    balance_after: Math.max(0, credits - response.count),
                    reason: 'license keys',
                    reference: response.plan,
                    created_at: new Date().toISOString(),
                },
                ...current,
            ]);

            const refreshed = await http.get<LicenseKey[]>('/reseller/keys').catch(() => null);
            if (refreshed) {
                setKeys(refreshed);
            }
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not generate the keys.');
        } finally {
            setGenerating(false);
        }
    }

    async function revoke(key: LicenseKey) {
        const ok = window.confirm(`Revoke ${key.key}? It cannot be used after this.`);
        if (!ok) {
            return;
        }

        setRevoking(key.id);
        try {
            await http.delete(`/reseller/keys/${key.id}`);
            setKeys((current) =>
                current.map((item) => (item.id === key.id ? { ...item, status: 'revoked' as const } : item)),
            );
            setOpen((current) => Math.max(0, current - 1));
        } finally {
            setRevoking(null);
        }
    }

    async function copyAll() {
        if (!generated) {
            return;
        }
        await navigator.clipboard.writeText(generated.keys.join('\n'));
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1600);
    }

    const planName = (id: number) => plans.find((plan) => plan.id === id)?.name ?? `Plan ${id}`;

    return (
        <AppShell
            title="Reseller"
            description="Generate XORCIST license keys and track your credit balance."
            lead="One credit issues one key. Keys are single use and open the plan's window when a buyer redeems them."
        >
            <div className="grid gap-6 sm:grid-cols-3">
                <div className="card p-6">
                    <p className="label">Credits</p>
                    <p className="mt-2 text-[38px] leading-none tracking-[-0.03em]">{credits}</p>
                    <p className="mt-2 text-[13px] text-faint">One credit, one key</p>
                </div>
                <div className="card p-6">
                    <p className="label">Keys unused</p>
                    <p className="mt-2 text-[38px] leading-none tracking-[-0.03em]">{open}</p>
                    <p className="mt-2 text-[13px] text-faint">Waiting for a buyer</p>
                </div>
                <div className="card p-6">
                    <p className="label">Keys issued</p>
                    <p className="mt-2 text-[38px] leading-none tracking-[-0.03em]">{keys.length}</p>
                    <p className="mt-2 text-[13px] text-faint">Across all plans</p>
                </div>
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                <section className="card overflow-hidden">
                    <div className="border-b border-line px-5 py-4">
                        <h2 className="card-title">Issued keys</h2>
                    </div>

                    {keys.length === 0 ? (
                        <div className="p-8">
                            <p className="text-[15px] text-muted">No keys yet. Generate a batch on the right.</p>
                        </div>
                    ) : (
                        <div className="max-h-[520px] overflow-auto">
                            <table className="table">
                                <thead>
                                    <tr>
                                        <th>Key</th>
                                        <th>Plan</th>
                                        <th>Status</th>
                                        <th>Issued</th>
                                        <th />
                                    </tr>
                                </thead>
                                <tbody>
                                    {keys.map((key) => (
                                        <tr key={key.id}>
                                            <td className="mono whitespace-nowrap text-ink">{key.key}</td>
                                            <td className="whitespace-nowrap text-muted">{planName(key.plan_id)}</td>
                                            <td>
                                                <span
                                                    className={
                                                        key.status === 'unused'
                                                            ? 'tag tag--ok'
                                                            : key.status === 'redeemed'
                                                              ? 'tag'
                                                              : 'tag tag--warn'
                                                    }
                                                >
                                                    {key.status}
                                                </span>
                                            </td>
                                            <td className="whitespace-nowrap text-muted">
                                                {formatDateTime(key.created_at)}
                                            </td>
                                            <td className="text-right">
                                                <button
                                                    type="button"
                                                    className="btn btn--danger btn--sm"
                                                    disabled={key.status !== 'unused' || revoking === key.id}
                                                    onClick={() => revoke(key)}
                                                >
                                                    {revoking === key.id ? 'Revoking…' : 'Revoke'}
                                                </button>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-6">
                        <h2 className="card-title">Generate</h2>

                        <form className="mt-5 flex flex-col gap-4" onSubmit={generate} noValidate>
                            <div>
                                <label htmlFor="plan" className="label mb-2 block text-ink">
                                    Plan
                                </label>
                                <select
                                    id="plan"
                                    className="field"
                                    value={planId}
                                    onChange={(event) => setPlanId(Number(event.target.value))}
                                >
                                    {plans.map((plan) => (
                                        <option key={plan.id} value={plan.id}>
                                            {plan.name} · {formatPrice(plan.price_cents, plan.currency)}
                                        </option>
                                    ))}
                                </select>
                            </div>

                            <div>
                                <label htmlFor="quantity" className="label mb-2 block text-ink">
                                    How many
                                </label>
                                <input
                                    id="quantity"
                                    className="field mono"
                                    inputMode="numeric"
                                    value={quantity}
                                    onChange={(event) => setQuantity(event.target.value)}
                                />
                                <p className="mt-1.5 text-[12px] text-faint">
                                    One credit each. Up to 100 in a batch.
                                </p>
                            </div>

                            <button type="submit" className="btn btn--primary w-full" disabled={generating}>
                                {generating ? 'Generating…' : 'Generate keys'}
                            </button>
                        </form>

                        {error ? <p className="field-error mt-3">{error}</p> : null}

                        {generated ? (
                            <div className="mt-5 border border-line bg-sunken p-4">
                                <div className="flex items-center justify-between gap-3">
                                    <span className="label">
                                        {generated.count} key{generated.count === 1 ? '' : 's'} ready
                                    </span>
                                    <button type="button" className="btn btn--quiet btn--sm" onClick={copyAll}>
                                        {copied ? 'Copied' : 'Copy all'}
                                    </button>
                                </div>
                                <ul className="mt-2 flex flex-col gap-1">
                                    {generated.keys.map((value) => (
                                        <li key={value} className="code text-[12px] text-panel-muted">
                                            {value}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        ) : null}
                    </section>

                    <section className="card p-6">
                        <h2 className="card-title">Ledger</h2>
                        {rows.length === 0 ? (
                            <p className="mt-3 text-[14px] text-muted">No credit movements yet.</p>
                        ) : (
                            <ul className="mt-4 flex flex-col divide-y divide-line-soft">
                                {rows.slice(0, 8).map((row) => (
                                    <li key={row.id} className="flex items-center justify-between gap-3 py-2.5 text-[13px]">
                                        <span className="min-w-0">
                                            <span className="block truncate text-ink">{row.reason}</span>
                                            <span className="block text-[12px] text-faint">
                                                {formatDateTime(row.created_at)}
                                            </span>
                                        </span>
                                        <span
                                            className={
                                                row.amount < 0 ? 'mono shrink-0 text-bad' : 'mono shrink-0 text-ok'
                                            }
                                        >
                                            {row.amount > 0 ? '+' : ''}
                                            {row.amount}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                </aside>
            </div>
        </AppShell>
    );
}

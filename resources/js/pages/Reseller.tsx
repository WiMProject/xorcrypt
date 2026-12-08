import { useMemo, useState } from 'react';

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
    balance: number;
    unused: number;
};

const presets = [1, 5, 10, 25];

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
    const [copied, setCopied] = useState<string | null>(null);

    const [revoking, setRevoking] = useState<number | null>(null);
    const [query, setQuery] = useState('');
    const [status, setStatus] = useState<'all' | 'unused' | 'redeemed' | 'revoked'>('all');

    const planName = (id: number) => plans.find((plan) => plan.id === id)?.name ?? `Plan ${id}`;
    const cost = Math.max(1, Number(quantity) || 1);

    const visible = useMemo(() => {
        const needle = query.trim().toLowerCase();
        return keys.filter((key) => {
            if (status !== 'all' && key.status !== status) {
                return false;
            }
            if (!needle) {
                return true;
            }
            return (
                key.key.toLowerCase().includes(needle) ||
                planName(key.plan_id).toLowerCase().includes(needle)
            );
        });
    }, [keys, query, status, plans]);

    async function copy(value: string, tag: string) {
        await navigator.clipboard.writeText(value);
        setCopied(tag);
        window.setTimeout(() => setCopied((current) => (current === tag ? null : current)), 1500);
    }

    async function generate(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setGenerating(true);
        setError(null);
        setGenerated(null);

        try {
            const response = await http.post<Generated>('/reseller/keys', {
                plan_id: planId,
                quantity: Number(quantity),
            });
            setGenerated(response);
            setCredits(response.balance);
            setOpen((current) => current + response.count);
            setRows((current) => [
                {
                    id: Date.now(),
                    amount: -response.count,
                    balance_after: response.balance,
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

    const plates = [
        { label: 'Credits', value: credits, meta: 'one credit, one key' },
        { label: 'Unused', value: open, meta: 'waiting for a buyer' },
        { label: 'Issued', value: keys.length, meta: 'across all plans' },
    ];

    return (
        <AppShell
            title="Reseller"
            description="Generate XORCIST license keys and track your credit balance."
            lead="One credit issues one key. Keys are single use and open the plan's window when a buyer redeems them."
        >
            <div className="deck">
                {plates.map((plate, index) => (
                    <article key={plate.label} className="plate plate--hover deck__plate">
                        <div className="flex items-start justify-between gap-3">
                            <p className="label">{plate.label}</p>
                            <span className="glyph-rail hidden sm:block" aria-hidden="true">
                                {['ᛝᛞᛟ', '⟁⟐⟑', '◈◉◊'][index]}
                            </span>
                        </div>
                        <p className="deck__value">{plate.value}</p>
                        <p className="text-[12px] leading-snug text-faint">{plate.meta}</p>
                    </article>
                ))}
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                <section className="card overflow-hidden">
                    <div className="flex flex-col gap-3 border-b border-line px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
                        <div>
                            <h2 className="card-title">Issued keys</h2>
                            <p className="mt-1 text-[12px] text-faint">
                                {visible.length} of {keys.length}
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <div className="seg" role="group" aria-label="Filter by status">
                                {(['all', 'unused', 'redeemed', 'revoked'] as const).map((value) => (
                                    <button
                                        key={value}
                                        type="button"
                                        aria-pressed={status === value}
                                        onClick={() => setStatus(value)}
                                    >
                                        {value}
                                    </button>
                                ))}
                            </div>
                            <input
                                aria-label="Search keys"
                                className="field h-9 w-[150px] text-[13px]"
                                placeholder="Search…"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                            />
                        </div>
                    </div>

                    {visible.length === 0 ? (
                        <div className="p-8">
                            <p className="text-[15px] text-muted">
                                {keys.length === 0
                                    ? 'No keys yet. Generate a batch on the right.'
                                    : 'Nothing matches that filter.'}
                            </p>
                        </div>
                    ) : (
                        <div className="max-h-[560px] overflow-auto">
                            <table className="table table--stack hidden md:table">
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
                                    {visible.map((key) => (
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
                                            <td>
                                                <div className="flex justify-end gap-2">
                                                    <button
                                                        type="button"
                                                        className="btn btn--quiet btn--sm"
                                                        onClick={() => copy(key.key, `k${key.id}`)}
                                                    >
                                                        {copied === `k${key.id}` ? 'Copied' : 'Copy'}
                                                    </button>
                                                    <button
                                                        type="button"
                                                        className="btn btn--danger btn--sm"
                                                        disabled={key.status !== 'unused' || revoking === key.id}
                                                        onClick={() => revoke(key)}
                                                    >
                                                        {revoking === key.id ? 'Revoking…' : 'Revoke'}
                                                    </button>
                                                </div>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>

                            <div className="md:hidden">
                                {visible.map((key) => (
                                    <div key={key.id} className="rec">
                                        <div className="flex items-center justify-between gap-3">
                                            <span className="mono text-[13px] text-ink">{key.key}</span>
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
                                        </div>
                                        <div className="flex items-center justify-between gap-3 text-[12px] text-faint">
                                            <span>{planName(key.plan_id)}</span>
                                            <span className="mono">{formatDateTime(key.created_at)}</span>
                                        </div>
                                        <div className="flex gap-2">
                                            <button
                                                type="button"
                                                className="btn btn--secondary btn--sm flex-1"
                                                onClick={() => copy(key.key, `k${key.id}`)}
                                            >
                                                {copied === `k${key.id}` ? 'Copied' : 'Copy'}
                                            </button>
                                            <button
                                                type="button"
                                                className="btn btn--danger btn--sm flex-1"
                                                disabled={key.status !== 'unused' || revoking === key.id}
                                                onClick={() => revoke(key)}
                                            >
                                                {revoking === key.id ? 'Revoking…' : 'Revoke'}
                                            </button>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        </div>
                    )}
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-5">
                        <div className="flex items-start justify-between gap-3">
                            <h2 className="card-title">Generate</h2>
                            <span className="tag">{cost} credit{cost === 1 ? '' : 's'}</span>
                        </div>

                        <form className="mt-4 flex flex-col gap-4" onSubmit={generate} noValidate>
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
                                            {plan.name} · {plan.duration_days}d ·{' '}
                                            {formatPrice(plan.price_cents, plan.currency)}
                                        </option>
                                    ))}
                                </select>
                            </div>

                            <div>
                                <label htmlFor="quantity" className="label mb-2 block text-ink">
                                    How many
                                </label>
                                <div className="seg mb-2 w-full" role="group" aria-label="Quantity presets">
                                    {presets.map((preset) => (
                                        <button
                                            key={preset}
                                            type="button"
                                            className="flex-1"
                                            aria-pressed={quantity === String(preset)}
                                            onClick={() => setQuantity(String(preset))}
                                        >
                                            {preset}
                                        </button>
                                    ))}
                                </div>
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
                            <div className="mt-5 border border-line bg-raised p-4">
                                <div className="flex items-center justify-between gap-3">
                                    <span className="label">
                                        {generated.count} key{generated.count === 1 ? '' : 's'} ready
                                    </span>
                                    <button
                                        type="button"
                                        className="btn btn--quiet btn--sm"
                                        onClick={() => copy(generated.keys.join('\n'), 'batch')}
                                    >
                                        {copied === 'batch' ? 'Copied' : 'Copy all'}
                                    </button>
                                </div>
                                <ul className="mt-2 flex flex-col gap-1">
                                    {generated.keys.map((value) => (
                                        <li key={value} className="mono truncate text-[12px] text-ink">
                                            {value}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        ) : null}
                    </section>

                    <section className="card p-5">
                        <h2 className="card-title">Ledger</h2>
                        {rows.length === 0 ? (
                            <p className="mt-3 text-[14px] text-muted">No credit movements yet.</p>
                        ) : (
                            <ul className="mt-4 flex flex-col divide-y divide-line-soft">
                                {rows.slice(0, 8).map((row) => (
                                    <li
                                        key={row.id}
                                        className="flex items-center justify-between gap-3 py-2.5 text-[13px]"
                                    >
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

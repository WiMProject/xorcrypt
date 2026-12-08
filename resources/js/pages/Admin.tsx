import { useMemo, useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { Tilt } from '@/components/Tilt';
import { HttpError, http } from '@/lib/http';
import { formatDate, formatDateTime, formatBytes, initials } from '@/lib/format';
import type { Job, Plan, Role, SeriesPoint, User } from '@/lib/types';

type Counters = {
    users: number;
    jobs: number;
    subscriptions: number;
    license_keys: number;
    unused_keys: number;
    admins: number;
    resellers: number;
};

type Props = {
    counters: Counters;
    series: SeriesPoint[];
    shipping: Job[];
    users: User[];
    plans: Plan[];
};

const glyphs = '⟁⟐⟑⟒⟓⟔⟕⟖⟗ ⧉⧊⧋⧌⧍⧎ ⌀⌁⌃⌄⌅ ⌘⌙⌚ ⌖⌗ ✦✧✩ ✪✫✬ ◈◉◊○◌◍◎● ᚠᚢᚦᚨᚱᚲᚷᚹ ᛁᛃᛈᛉᛊ ᛏᛒᛖᛗᛚᛜᛞᛟ';

export default function Admin({ counters, series, shipping, users: initial, plans }: Props) {
    const [users, setUsers] = useState(initial);
    const [selected, setSelected] = useState<User | null>(null);
    const [query, setQuery] = useState('');
    const [filter, setFilter] = useState<'all' | Role>('all');
    const [tab, setTab] = useState<'window' | 'credit'>('window');

    const [savingRole, setSavingRole] = useState<number | null>(null);
    const [grantPlan, setGrantPlan] = useState(plans[0]?.id ?? 0);
    const [granting, setGranting] = useState(false);
    const [amount, setAmount] = useState('10');
    const [reason, setReason] = useState('top up');
    const [crediting, setCrediting] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [status, setStatus] = useState<string | null>(null);

    const peak = Math.max(1, ...series.map((point) => point.count));
    const week = series.slice(-7).reduce((sum, point) => sum + point.count, 0);

    const visible = useMemo(() => {
        const needle = query.trim().toLowerCase();
        return users.filter((user) => {
            if (filter !== 'all' && user.role !== filter) {
                return false;
            }
            if (!needle) {
                return true;
            }
            return user.name.toLowerCase().includes(needle) || user.email.toLowerCase().includes(needle);
        });
    }, [users, filter, query]);

    async function changeRole(user: User, role: Role) {
        setSavingRole(user.id);
        setError(null);
        try {
            await http.patch(`/admin/users/${user.id}/role`, { role });
            setUsers((current) => current.map((item) => (item.id === user.id ? { ...item, role } : item)));
            if (selected?.id === user.id) {
                setSelected({ ...selected, role });
            }
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not change the role.');
        } finally {
            setSavingRole(null);
        }
    }

    async function grant() {
        if (!selected) {
            return;
        }

        setGranting(true);
        setError(null);
        setStatus(null);

        try {
            await http.post('/admin/subscriptions', { user_id: selected.id, plan_id: grantPlan });
            setStatus(`Window opened for ${selected.name}.`);
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not open the subscription.');
        } finally {
            setGranting(false);
        }
    }

    async function adjustCredit(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (!selected) {
            return;
        }

        setCrediting(true);
        setError(null);
        setStatus(null);

        try {
            const response = await http.post<{ balance: number }>('/admin/credits', {
                user_id: selected.id,
                amount: Number(amount),
                reason: reason.trim(),
            });
            setStatus(`Balance is now ${response.balance}.`);
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not adjust the balance.');
        } finally {
            setCrediting(false);
        }
    }

    const plates: { label: string; value: number; meta: string }[] = [
        { label: 'Accounts', value: counters.users, meta: `${counters.resellers} resellers · ${counters.admins} admins` },
        { label: 'Runs', value: counters.jobs, meta: `${week} in the last 7 days` },
        { label: 'Windows', value: counters.subscriptions, meta: 'active subscriptions' },
        { label: 'Keys', value: counters.license_keys, meta: `${counters.unused_keys} waiting to be redeemed` },
    ];

    return (
        <AppShell
            title="Admin"
            description="Platform counters, accounts, roles and grants."
            lead="Every control here writes to the same tables the workspace reads. Role changes land on the next request; grants and credits land immediately."
        >
            <div className="depth">
                <Tilt className="deck depth__stack" max={3}>
                    {plates.map((plate, index) => (
                        <article key={plate.label} className="plate plate--hover deck__plate">
                            <div className="flex items-start justify-between gap-3">
                                <p className="label">{plate.label}</p>
                                <span className="glyph-rail hidden sm:block" aria-hidden="true">
                                    {['⟁⟐⟑', '⌁⌃⌄', '◈◉◊', 'ᛝᛞᛟ'][index]}
                                </span>
                            </div>
                            <p className="deck__value">{plate.value}</p>
                            <p className="text-[12px] leading-snug text-faint">{plate.meta}</p>
                            {index === 1 ? (
                                <div className="deck__spark" aria-hidden="true">
                                    {series.map((point) => (
                                        <span
                                            key={point.day}
                                            data-hot={point.count === peak && peak > 1}
                                            style={{ height: `${Math.max(6, (point.count / peak) * 100)}%` }}
                                        />
                                    ))}
                                </div>
                            ) : null}
                        </article>
                    ))}
                </Tilt>
            </div>

            {error ? <p className="field-error mt-6">{error}</p> : null}
            {status ? <p className="mt-6 text-[14px] text-ok">{status}</p> : null}

            <div className="mt-6 grid gap-6 xl:grid-cols-[minmax(0,1fr)_360px]">
                <section className="card overflow-hidden">
                    <div className="flex flex-col gap-3 border-b border-line px-5 py-4 lg:flex-row lg:items-center lg:justify-between">
                        <div>
                            <h2 className="card-title">Accounts</h2>
                            <p className="mt-1 text-[12px] text-faint">
                                {visible.length} of {users.length} newest
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-3">
                            <div className="seg" role="group" aria-label="Filter by role">
                                {(['all', 'user', 'reseller', 'admin'] as const).map((value) => (
                                    <button
                                        key={value}
                                        type="button"
                                        aria-pressed={filter === value}
                                        onClick={() => setFilter(value)}
                                    >
                                        {value}
                                    </button>
                                ))}
                            </div>
                            <input
                                aria-label="Search accounts"
                                className="field h-9 w-[180px] text-[13px]"
                                placeholder="Search…"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                            />
                        </div>
                    </div>

                    <div className="max-h-[600px] overflow-auto">
                        {visible.length === 0 ? (
                            <p className="p-8 text-[14px] text-muted">No account matches that filter.</p>
                        ) : (
                            <>
                                <table className="table table--stack hidden md:table">
                                    <thead>
                                        <tr>
                                            <th>Name</th>
                                            <th>Email</th>
                                            <th>Role</th>
                                            <th>Joined</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {visible.map((user) => (
                                            <tr
                                                key={user.id}
                                                onClick={() => {
                                                    setSelected(user);
                                                    setStatus(null);
                                                    setError(null);
                                                }}
                                                className={selected?.id === user.id ? 'bg-sunken' : undefined}
                                            >
                                                <td className="whitespace-nowrap">
                                                    <span className="flex items-center gap-2.5">
                                                        <span className="avatar">{initials(user.name)}</span>
                                                        <span className="text-ink">{user.name}</span>
                                                    </span>
                                                </td>
                                                <td className="max-w-[220px] truncate text-muted">{user.email}</td>
                                                <td>
                                                    <select
                                                        aria-label={`Role for ${user.name}`}
                                                        className="field h-8 w-[118px] px-2 text-[13px]"
                                                        value={user.role}
                                                        disabled={savingRole === user.id}
                                                        onClick={(event) => event.stopPropagation()}
                                                        onChange={(event) =>
                                                            changeRole(user, event.target.value as Role)
                                                        }
                                                    >
                                                        <option value="user">user</option>
                                                        <option value="reseller">reseller</option>
                                                        <option value="admin">admin</option>
                                                    </select>
                                                </td>
                                                <td className="whitespace-nowrap text-muted">
                                                    {formatDate(user.created_at)}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>

                                <table className="table table--stack md:hidden">
                                    <tbody>
                                        {visible.map((user) => (
                                            <tr
                                                key={user.id}
                                                onClick={() => {
                                                    setSelected(user);
                                                    setStatus(null);
                                                    setError(null);
                                                }}
                                                className={selected?.id === user.id ? 'bg-sunken' : undefined}
                                            >
                                                <td data-label="Name">
                                                    <span className="flex items-center gap-2.5">
                                                        <span className="avatar">{initials(user.name)}</span>
                                                        <span className="text-ink">{user.name}</span>
                                                    </span>
                                                </td>
                                                <td data-label="Email" className="truncate text-muted">
                                                    {user.email}
                                                </td>
                                                <td data-label="Role">
                                                    <span className="tag">{user.role}</span>
                                                </td>
                                                <td data-label="Joined" className="text-muted">
                                                    {formatDate(user.created_at)}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </>
                        )}
                    </div>
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card overflow-hidden">
                        <div className="border-b border-line px-5 py-4">
                            <h2 className="card-title">Inspector</h2>
                        </div>

                        {selected ? (
                            <>
                                <div className="flex items-start gap-4 px-5 py-4">
                                    <span className="avatar avatar--lg">{initials(selected.name)}</span>
                                    <div className="min-w-0">
                                        <p className="truncate text-[16px] font-medium text-ink">{selected.name}</p>
                                        <p className="truncate text-[13px] text-muted">{selected.email}</p>
                                        <p className="mt-1 text-[12px] text-faint">
                                            #{selected.id} · joined {formatDate(selected.created_at)}
                                        </p>
                                    </div>
                                </div>

                                <div className="border-t border-line px-5 py-4">
                                    <p className="label mb-2">Role</p>
                                    <div className="seg w-full" role="group" aria-label="Role">
                                        {(['user', 'reseller', 'admin'] as const).map((role) => (
                                            <button
                                                key={role}
                                                type="button"
                                                className="flex-1"
                                                aria-pressed={selected.role === role}
                                                disabled={savingRole === selected.id}
                                                onClick={() => changeRole(selected, role)}
                                            >
                                                {role}
                                            </button>
                                        ))}
                                    </div>
                                </div>

                                <div className="tabs tabs--tight px-3" role="tablist" aria-label="Account actions">
                                    <button
                                        type="button"
                                        role="tab"
                                        aria-selected={tab === 'window'}
                                        onClick={() => setTab('window')}
                                    >
                                        Window
                                    </button>
                                    <button
                                        type="button"
                                        role="tab"
                                        aria-selected={tab === 'credit'}
                                        onClick={() => setTab('credit')}
                                    >
                                        Credits
                                    </button>
                                </div>

                                <div className="px-5 py-4">
                                    {tab === 'window' ? (
                                        <div className="flex flex-col gap-3">
                                            <select
                                                aria-label="Plan"
                                                className="field"
                                                value={grantPlan}
                                                onChange={(event) => setGrantPlan(Number(event.target.value))}
                                            >
                                                {plans.map((plan) => (
                                                    <option key={plan.id} value={plan.id}>
                                                        {plan.name} · {plan.duration_days} days
                                                    </option>
                                                ))}
                                            </select>
                                            <button
                                                type="button"
                                                className="btn btn--primary w-full"
                                                disabled={granting}
                                                onClick={grant}
                                            >
                                                {granting ? 'Opening…' : 'Open window'}
                                            </button>
                                        </div>
                                    ) : (
                                        <form className="flex flex-col gap-3" onSubmit={adjustCredit} noValidate>
                                            <input
                                                aria-label="Amount"
                                                className="field mono"
                                                inputMode="numeric"
                                                value={amount}
                                                onChange={(event) => setAmount(event.target.value)}
                                            />
                                            <input
                                                aria-label="Reason"
                                                className="field"
                                                value={reason}
                                                maxLength={120}
                                                onChange={(event) => setReason(event.target.value)}
                                            />
                                            <button
                                                type="submit"
                                                className="btn btn--secondary w-full"
                                                disabled={crediting || reason.trim().length === 0}
                                            >
                                                {crediting ? 'Saving…' : 'Apply'}
                                            </button>
                                        </form>
                                    )}
                                </div>
                            </>
                        ) : (
                            <div className="px-5 py-10 text-center">
                                <p className="glyph-rail mx-auto max-w-[240px]">{glyphs}</p>
                                <p className="mt-4 text-[14px] text-muted">Pick an account to inspect it.</p>
                                <p className="mt-1 text-[12px] text-faint">
                                    Role, window and credit controls all live here.
                                </p>
                            </div>
                        )}
                    </section>

                    <section className="card p-5">
                        <div className="flex items-center justify-between gap-3">
                            <h2 className="card-title">Throughput</h2>
                            <span className="mono text-[11px] text-faint">14d</span>
                        </div>
                        <div className="mt-4 flex h-[96px] items-end gap-1.5" aria-hidden="true">
                            {series.map((point) => (
                                <div key={point.day} className="flex h-full flex-1 items-end">
                                    <span
                                        className="block w-full rounded-[1px]"
                                        style={{
                                            height: `${Math.max(point.count === 0 ? 3 : 8, (point.count / peak) * 100)}%`,
                                            background: point.count === 0 ? 'var(--color-line-soft)' : 'var(--color-ink)',
                                        }}
                                        title={`${point.day}: ${point.count}`}
                                    />
                                </div>
                            ))}
                        </div>
                        <div className="mt-2 flex justify-between font-mono text-[10px] text-faint">
                            <span>{series[0]?.day.slice(5)}</span>
                            <span>{series[series.length - 1]?.day.slice(5)}</span>
                        </div>
                    </section>
                </aside>
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                <section className="card overflow-hidden">
                    <div className="flex items-center justify-between border-b border-line px-5 py-4">
                        <h2 className="card-title">Latest runs</h2>
                        <span className="mono text-[11px] text-faint">{shipping.length}</span>
                    </div>
                    {shipping.length === 0 ? (
                        <p className="p-8 text-[14px] text-muted">No runs recorded yet.</p>
                    ) : (
                        <ul className="rows">
                            {shipping.map((job) => (
                                <li key={job.id} className="row cursor-default">
                                    <span className="flex h-8 w-8 flex-none items-center justify-center rounded-[3px] border border-line bg-raised font-mono text-[10px] text-faint">
                                        {job.profile.slice(0, 2).toUpperCase()}
                                    </span>
                                    <span className="min-w-0 flex-1">
                                        <span className="block truncate text-[14px] text-ink">{job.name}</span>
                                        <span className="block font-mono text-[11px] text-faint">
                                            {formatDateTime(job.created_at)}
                                        </span>
                                    </span>
                                    <span className="mono shrink-0 text-[12px] text-muted">
                                        {formatBytes(job.bytes_out)}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>

                <section className="card p-5">
                    <h2 className="card-title">Catalogue</h2>
                    <p className="mt-1 text-[12px] text-faint">Active plans and the profile each one unlocks.</p>
                    <ul className="mt-4 flex flex-col gap-3">
                        {plans.map((plan) => (
                            <li key={plan.id} className="flex items-center justify-between gap-3">
                                <span className="min-w-0">
                                    <span className="block truncate text-[13px] text-ink">{plan.name}</span>
                                    <span className="block font-mono text-[11px] text-faint">
                                        {plan.duration_days}d · {plan.profile}
                                    </span>
                                </span>
                                <span className="tag">{plan.slug}</span>
                            </li>
                        ))}
                    </ul>
                </section>
            </div>
        </AppShell>
    );
}

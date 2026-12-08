import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatDate } from '@/lib/format';
import type { Plan, Role, User } from '@/lib/types';

type Props = {
    counters: {
        users: number;
        jobs: number;
        subscriptions: number;
        license_keys: number;
    };
    users: User[];
    plans: Plan[];
};

export default function Admin({ counters, users: initial, plans }: Props) {
    const [users, setUsers] = useState(initial);
    const [selected, setSelected] = useState<User | null>(null);

    const [savingRole, setSavingRole] = useState<number | null>(null);
    const [grantPlan, setGrantPlan] = useState(plans[0]?.id ?? 0);
    const [granting, setGranting] = useState(false);
    const [amount, setAmount] = useState('10');
    const [reason, setReason] = useState('top up');
    const [crediting, setCrediting] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [status, setStatus] = useState<string | null>(null);

    async function changeRole(user: User, role: Role) {
        setSavingRole(user.id);
        setError(null);
        try {
            await http.patch(`/admin/users/${user.id}/role`, { role });
            setUsers((current) => current.map((item) => (item.id === user.id ? { ...item, role } : item)));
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

    return (
        <AppShell
            title="Admin"
            description="Platform counters, accounts, roles and grants."
            lead="Everything on this page writes to the same tables the rest of the app reads. Role changes take effect on the next request."
        >
            <div className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4">
                {[
                    ['Accounts', counters.users],
                    ['Jobs', counters.jobs],
                    ['Active windows', counters.subscriptions],
                    ['License keys', counters.license_keys],
                ].map(([label, value]) => (
                    <div key={label as string} className="card p-6">
                        <p className="label">{label as string}</p>
                        <p className="mt-2 text-[36px] leading-none tracking-[-0.03em]">{value as number}</p>
                    </div>
                ))}
            </div>

            {error ? <p className="field-error mt-6">{error}</p> : null}
            {status ? <p className="mt-6 text-[14px] text-ok">{status}</p> : null}

            <div className="mt-6 grid gap-6 xl:grid-cols-[minmax(0,1fr)_340px]">
                <section className="card overflow-hidden">
                    <div className="flex items-center justify-between border-b border-line px-5 py-4">
                        <h2 className="card-title">Accounts</h2>
                        <span className="mono text-[12px] text-faint">{users.length} newest</span>
                    </div>

                    <div className="max-h-[560px] overflow-auto">
                        <table className="table">
                            <thead>
                                <tr>
                                    <th>Name</th>
                                    <th>Email</th>
                                    <th>Role</th>
                                    <th>Joined</th>
                                </tr>
                            </thead>
                            <tbody>
                                {users.map((user) => (
                                    <tr
                                        key={user.id}
                                        onClick={() => {
                                            setSelected(user);
                                            setStatus(null);
                                            setError(null);
                                        }}
                                        className={selected?.id === user.id ? 'bg-sunken' : undefined}
                                    >
                                        <td className="whitespace-nowrap">{user.name}</td>
                                        <td className="text-muted">{user.email}</td>
                                        <td>
                                            <select
                                                aria-label={`Role for ${user.name}`}
                                                className="field h-8 w-[118px] px-2 text-[13px]"
                                                value={user.role}
                                                disabled={savingRole === user.id}
                                                onClick={(event) => event.stopPropagation()}
                                                onChange={(event) => changeRole(user, event.target.value as Role)}
                                            >
                                                <option value="user">user</option>
                                                <option value="reseller">reseller</option>
                                                <option value="admin">admin</option>
                                            </select>
                                        </td>
                                        <td className="whitespace-nowrap text-muted">{formatDate(user.created_at)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-6">
                        <h2 className="card-title">Grant a window</h2>
                        {selected ? (
                            <p className="mt-1 text-[13px] text-muted">
                                For <span className="text-ink">{selected.name}</span>
                            </p>
                        ) : (
                            <p className="mt-1 text-[13px] text-muted">Pick an account in the table.</p>
                        )}

                        <div className="mt-4 flex flex-col gap-3">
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
                                disabled={!selected || granting}
                                onClick={grant}
                            >
                                {granting ? 'Opening…' : 'Open window'}
                            </button>
                        </div>
                    </section>

                    <section className="card p-6">
                        <h2 className="card-title">Reseller credits</h2>
                        <p className="mt-1 text-[13px] text-muted">
                            Adds to the balance and writes a ledger row. Negative values take credits back.
                        </p>

                        <form className="mt-4 flex flex-col gap-3" onSubmit={adjustCredit} noValidate>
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
                                disabled={!selected || crediting || reason.trim().length === 0}
                            >
                                {crediting ? 'Saving…' : 'Apply'}
                            </button>
                        </form>
                    </section>
                </aside>
            </div>
        </AppShell>
    );
}

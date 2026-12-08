import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatDateTime } from '@/lib/format';
import type { APIKey } from '@/lib/types';

type Props = {
    keys: APIKey[];
};

type IssuedKey = {
    id: number;
    name: string;
    prefix: string;
    token: string;
};

export default function Keys({ keys: initial }: Props) {
    const [keys, setKeys] = useState(initial);

    const [license, setLicense] = useState('');
    const [redeeming, setRedeeming] = useState(false);
    const [redeemStatus, setRedeemStatus] = useState<string | null>(null);
    const [redeemError, setRedeemError] = useState<string | null>(null);

    const [keyName, setKeyName] = useState('');
    const [creating, setCreating] = useState(false);
    const [createError, setCreateError] = useState<string | null>(null);
    const [issued, setIssued] = useState<IssuedKey | null>(null);
    const [copied, setCopied] = useState(false);

    const [revoking, setRevoking] = useState<number | null>(null);

    async function redeem(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setRedeeming(true);
        setRedeemError(null);
        setRedeemStatus(null);

        try {
            await http.post('/redeem', { key: license.trim() });
            setLicense('');
            setRedeemStatus('Key accepted. Your window is open.');
        } catch (err) {
            setRedeemError(err instanceof HttpError ? err.firstError() : 'Could not redeem that key.');
        } finally {
            setRedeeming(false);
        }
    }

    async function createKey(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setCreating(true);
        setCreateError(null);
        setIssued(null);
        setCopied(false);

        try {
            const response = await http.post<IssuedKey>('/keys', { name: keyName.trim() });
            setIssued(response);
            setKeys((current) => [
                {
                    id: response.id,
                    name: response.name,
                    prefix: response.prefix,
                    last_used_at: null,
                    expires_at: null,
                    revoked_at: null,
                    created_at: new Date().toISOString(),
                },
                ...current,
            ]);
            setKeyName('');
        } catch (err) {
            setCreateError(err instanceof HttpError ? err.firstError() : 'Could not create the key.');
        } finally {
            setCreating(false);
        }
    }

    async function revoke(key: APIKey) {
        const ok = window.confirm(`Revoke ${key.name}? Anything using it stops working.`);
        if (!ok) {
            return;
        }

        setRevoking(key.id);
        try {
            await http.delete(`/keys/${key.id}`);
            setKeys((current) =>
                current.map((item) =>
                    item.id === key.id ? { ...item, revoked_at: new Date().toISOString() } : item,
                ),
            );
        } finally {
            setRevoking(null);
        }
    }

    async function copyToken() {
        if (!issued) {
            return;
        }
        await navigator.clipboard.writeText(issued.token);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1600);
    }

    return (
        <AppShell
            title="Keys"
            description="Redeem a license key or issue an API token for the XORCIST endpoints."
            lead="A license key opens your access window. An API token lets a script call the same endpoints the dashboard does."
        >
            <div className="grid gap-6 lg:grid-cols-2">
                <section className="card p-7">
                    <h2 className="card-title">Redeem a license key</h2>
                    <p className="mt-2 max-w-[46ch] text-[14px] leading-relaxed text-muted">
                        Keys come from resellers and look like{' '}
                        <span className="mono text-ink">XXXX-XXXX-XXXX-XXXX</span>. Redeeming one adds its days to
                        your account.
                    </p>

                    <form className="mt-6 flex flex-col gap-3 sm:flex-row" onSubmit={redeem} noValidate>
                        <input
                            aria-label="License key"
                            className="field mono flex-1 uppercase"
                            placeholder="XXXX-XXXX-XXXX-XXXX"
                            value={license}
                            onChange={(event) => setLicense(event.target.value)}
                            maxLength={32}
                        />
                        <button
                            type="submit"
                            className="btn btn--primary shrink-0"
                            disabled={redeeming || license.trim().length === 0}
                        >
                            {redeeming ? 'Redeeming…' : 'Redeem'}
                        </button>
                    </form>

                    <p className="mt-3 min-h-[20px] text-[13px]" role="status" aria-live="polite">
                        {redeemError ? (
                            <span className="text-bad">{redeemError}</span>
                        ) : redeemStatus ? (
                            <span className="text-ok">{redeemStatus}</span>
                        ) : null}
                    </p>
                </section>

                <section className="card p-7">
                    <h2 className="card-title">Create an API token</h2>
                    <p className="mt-2 max-w-[46ch] text-[14px] leading-relaxed text-muted">
                        The token is shown once. Send it as{' '}
                        <span className="mono text-ink">Authorization: Bearer …</span> to{' '}
                        <span className="mono text-ink">/api</span>.
                    </p>

                    <form className="mt-6 flex flex-col gap-3 sm:flex-row" onSubmit={createKey} noValidate>
                        <input
                            aria-label="Token name"
                            className="field flex-1"
                            placeholder="build server"
                            value={keyName}
                            onChange={(event) => setKeyName(event.target.value)}
                            maxLength={120}
                        />
                        <button
                            type="submit"
                            className="btn btn--secondary shrink-0"
                            disabled={creating || keyName.trim().length === 0}
                        >
                            {creating ? 'Creating…' : 'Create token'}
                        </button>
                    </form>

                    {createError ? <p className="field-error mt-3">{createError}</p> : null}

                    {issued ? (
                        <div className="mt-4 border border-line bg-sunken p-4">
                            <div className="flex items-center justify-between gap-3">
                                <span className="label">Copy it now</span>
                                <button type="button" className="btn btn--quiet btn--sm" onClick={copyToken}>
                                    {copied ? 'Copied' : 'Copy'}
                                </button>
                            </div>
                            <pre className="code mt-2 overflow-x-auto text-[12px] text-panel-muted">
                                <code>{issued.token}</code>
                            </pre>
                        </div>
                    ) : null}
                </section>
            </div>

            <section className="mt-10">
                <div className="mb-4 flex items-center justify-between">
                    <h2 className="card-title">API tokens</h2>
                    <span className="mono text-[12px] text-faint">{keys.length} total</span>
                </div>

                <div className="card overflow-hidden">
                    {keys.length === 0 ? (
                        <div className="p-8">
                            <p className="text-[15px] text-muted">No tokens yet. Create one above when you need it.</p>
                        </div>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="table">
                                <thead>
                                    <tr>
                                        <th>Name</th>
                                        <th>Prefix</th>
                                        <th>Last used</th>
                                        <th>Created</th>
                                        <th>Status</th>
                                        <th />
                                    </tr>
                                </thead>
                                <tbody>
                                    {keys.map((key) => {
                                        const revoked = key.revoked_at !== null;
                                        return (
                                            <tr key={key.id}>
                                                <td>{key.name}</td>
                                                <td className="mono text-muted">{key.prefix}…</td>
                                                <td className="whitespace-nowrap text-muted">
                                                    {formatDateTime(key.last_used_at)}
                                                </td>
                                                <td className="whitespace-nowrap text-muted">
                                                    {formatDateTime(key.created_at)}
                                                </td>
                                                <td>
                                                    <span className={revoked ? 'tag' : 'tag tag--ok'}>
                                                        {revoked ? 'revoked' : 'active'}
                                                    </span>
                                                </td>
                                                <td className="text-right">
                                                    <button
                                                        type="button"
                                                        className="btn btn--danger btn--sm"
                                                        disabled={revoked || revoking === key.id}
                                                        onClick={() => revoke(key)}
                                                    >
                                                        {revoking === key.id ? 'Revoking…' : 'Revoke'}
                                                    </button>
                                                </td>
                                            </tr>
                                        );
                                    })}
                                </tbody>
                            </table>
                        </div>
                    )}
                </div>
            </section>
        </AppShell>
    );
}

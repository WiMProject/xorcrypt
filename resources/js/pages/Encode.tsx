import { Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatBytes } from '@/lib/format';
import type { Access, EncodeResult } from '@/lib/types';

type Props = {
    access: Access;
};

const sample = `local Players = game:GetService("Players")
local Stats = require(script.Stats)

local function onJoin(player)
    local save = Stats.load(player)
    player:SetAttribute("coins", save.coins)
end

Players.PlayerAdded:Connect(onJoin)`;

const profiles = [
    { id: 'light', label: 'Light', rank: 1 },
    { id: 'standard', label: 'Standard', rank: 2 },
    { id: 'max', label: 'Max', rank: 3 },
];

export default function Encode({ access }: Props) {
    const ceiling = profiles.find((profile) => profile.id === (access.profile || 'light'))?.rank ?? 1;

    const [name, setName] = useState('player.lua');
    const [source, setSource] = useState(sample);
    const [profile, setProfile] = useState(access.profile || 'standard');
    const [watermark, setWatermark] = useState('');
    const [bind, setBind] = useState('');
    const [expires, setExpires] = useState('');
    const [seed, setSeed] = useState('');
    const [antiDebug, setAntiDebug] = useState(true);
    const [antiTamper, setAntiTamper] = useState(true);
    const [pack, setPack] = useState(true);

    const [pending, setPending] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [result, setResult] = useState<EncodeResult | null>(null);
    const [copied, setCopied] = useState(false);

    const bytes = useMemo(() => new TextEncoder().encode(source).length, [source]);
    const lines = useMemo(() => source.split('\n').length, [source]);

    const allowed = access.unlimited || access.plan !== null;

    async function submit(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setPending(true);
        setError(null);
        setCopied(false);

        const payload: Record<string, unknown> = {
            name: name.trim() || 'untitled.lua',
            source,
            profile,
            watermark: watermark.trim(),
            anti_debug: antiDebug,
            anti_tamper: antiTamper,
            pack,
        };

        if (bind.trim()) {
            payload.bind = bind.trim();
            if (expires) {
                payload.expires_at = Math.floor(new Date(`${expires}T23:59:59Z`).getTime() / 1000);
            }
        }
        if (seed.trim()) {
            const value = Number(seed);
            if (Number.isFinite(value)) {
                payload.seed = Math.trunc(value);
            }
        }

        try {
            const response = await http.post<EncodeResult>('/encode', payload);
            setResult(response);
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'The engine could not finish this file.');
        } finally {
            setPending(false);
        }
    }

    async function copy() {
        if (!result) {
            return;
        }
        await navigator.clipboard.writeText(result.output);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1600);
    }

    function download() {
        if (!result) {
            return;
        }
        const blob = new Blob([result.output], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const anchor = document.createElement('a');
        anchor.href = url;
        anchor.download = `${result.name.replace(/\.lua$/i, '')}.protected.lua`;
        anchor.click();
        URL.revokeObjectURL(url);
    }

    return (
        <AppShell
            title="Encode"
            lead="Paste the chunk, choose the profile, and the engine returns a file that runs the same."
            actions={
                <Link href="/jobs" className="btn btn--secondary">
                    Job history
                </Link>
            }
        >
            {!allowed ? (
                <div className="note mb-6">
                    An active window is required to protect code. Redeem a key on{' '}
                    <Link href="/keys" className="link">
                        API keys
                    </Link>{' '}
                    or start the trial from the dashboard.
                </div>
            ) : null}

            <form onSubmit={submit} className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_340px]">
                <section className="card overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-3">
                        <div className="flex items-center gap-3">
                            <span className="h-1.5 w-1.5 rounded-full bg-accent" />
                            <input
                                aria-label="File name"
                                value={name}
                                onChange={(event) => setName(event.target.value)}
                                className="w-[180px] border-0 bg-transparent p-0 text-[14px] text-ink"
                                placeholder="player.lua"
                            />
                        </div>
                        <div className="flex items-center gap-4 text-[12px] text-faint">
                            <span className="mono">{lines} lines</span>
                            <span className="mono">{formatBytes(bytes)}</span>
                            <button
                                type="button"
                                className="btn btn--quiet btn--sm"
                                onClick={() => setSource(sample)}
                            >
                                Load sample
                            </button>
                        </div>
                    </div>

                    <textarea
                        aria-label="Lua source"
                        className="field code min-h-[380px] w-full resize-y rounded-none border-0 bg-sunken p-5 text-[13px] leading-[1.7] focus:bg-sunken"
                        spellCheck={false}
                        value={source}
                        onChange={(event) => setSource(event.target.value)}
                    />

                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line px-5 py-3 text-[12px] text-faint">
                        <span>Target: Lua 5.1, runs on Luau</span>
                        <span className="mono">profile {profile}</span>
                    </div>
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-5">
                        <h2 className="card-title">Settings</h2>

                        <div className="mt-5">
                            <label htmlFor="profile" className="label mb-2 block text-ink">
                                Profile
                            </label>
                            <select
                                id="profile"
                                className="field"
                                value={profile}
                                onChange={(event) => setProfile(event.target.value)}
                            >
                                {profiles.map((item) => (
                                    <option key={item.id} value={item.id} disabled={item.rank > ceiling}>
                                        {item.label}
                                        {item.rank > ceiling ? ' (needs a higher plan)' : ''}
                                    </option>
                                ))}
                            </select>
                        </div>

                        <div className="mt-4">
                            <label htmlFor="watermark" className="label mb-2 block text-ink">
                                Watermark
                            </label>
                            <input
                                id="watermark"
                                className="field"
                                value={watermark}
                                onChange={(event) => setWatermark(event.target.value)}
                                placeholder="buyer or order id"
                                maxLength={120}
                            />
                        </div>

                        <div className="mt-4">
                            <label htmlFor="bind" className="label mb-2 block text-ink">
                                License bind
                            </label>
                            <input
                                id="bind"
                                className="field"
                                value={bind}
                                onChange={(event) => setBind(event.target.value)}
                                placeholder="place id, user id, or key"
                            />
                            <p className="mt-1.5 text-[12px] text-faint">
                                The output refuses to run unless this value matches.
                            </p>
                        </div>

                        {bind.trim() ? (
                            <div className="mt-4">
                                <label htmlFor="expires" className="label mb-2 block text-ink">
                                    Bind expiry
                                </label>
                                <input
                                    id="expires"
                                    type="date"
                                    className="field"
                                    value={expires}
                                    onChange={(event) => setExpires(event.target.value)}
                                />
                            </div>
                        ) : null}

                        <div className="mt-4">
                            <label htmlFor="seed" className="label mb-2 block text-ink">
                                Seed
                            </label>
                            <input
                                id="seed"
                                className="field mono"
                                value={seed}
                                onChange={(event) => setSeed(event.target.value)}
                                placeholder="random"
                                inputMode="numeric"
                            />
                        </div>

                        <div className="mt-5 flex flex-col gap-3 border-t border-line pt-5">
                            {[
                                ['Anti-debug', antiDebug, setAntiDebug],
                                ['Anti-tamper', antiTamper, setAntiTamper],
                                ['Pack output', pack, setPack],
                            ].map(([label, value, setter]) => (
                                <label key={label as string} className="flex items-center justify-between gap-3 text-[14px]">
                                    <span className="text-muted">{label as string}</span>
                                    <input
                                        type="checkbox"
                                        className="h-4 w-4 accent-accent"
                                        checked={value as boolean}
                                        onChange={(event) => (setter as (v: boolean) => void)(event.target.checked)}
                                    />
                                </label>
                            ))}
                        </div>
                    </section>

                    <button type="submit" className="btn btn--primary w-full" disabled={pending || !allowed || !source.trim()}>
                        {pending ? 'Running the engine…' : 'Protect script'}
                    </button>

                    {error ? <p className="field-error">{error}</p> : null}

                    <p className="text-[12px] leading-relaxed text-faint">
                        Six files a minute, sixty an hour. The job and its output are kept for 30 days.
                    </p>
                </aside>
            </form>

            {result ? (
                <section className="mt-8">
                    <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 className="card-title">Output</h2>
                            <p className="mt-1 text-[13px] text-muted">
                                {result.profile} profile · {formatBytes(result.bytes_in)} → {formatBytes(result.bytes_out)} ·{' '}
                                {result.stats.layers} layers
                            </p>
                        </div>
                        <div className="flex gap-3">
                            <button type="button" className="btn btn--secondary btn--sm" onClick={copy}>
                                {copied ? 'Copied' : 'Copy'}
                            </button>
                            <button type="button" className="btn btn--primary btn--sm" onClick={download}>
                                Download
                            </button>
                        </div>
                    </div>

                    <div className="card overflow-hidden">
                        <pre className="code max-h-[420px] overflow-auto p-5 text-[12px] leading-[1.7] text-panel-muted">
                            <code>{result.output}</code>
                        </pre>
                    </div>
                </section>
            ) : null}
        </AppShell>
    );
}

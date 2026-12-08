import { Link, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatBytes } from '@/lib/format';
import type { Access, EncodeResult, SharedProps } from '@/lib/types';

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
    { id: 'light', label: 'Light', rank: 1, note: 'fast, small' },
    { id: 'standard', label: 'Standard', rank: 2, note: 'balanced' },
    { id: 'max', label: 'Max', rank: 3, note: 'deepest' },
];

export default function Encode({ access }: Props) {
    const { auth } = usePage<SharedProps>().props;

    const ceiling = profiles.find((profile) => profile.id === (access.profile || 'light'))?.rank ?? 1;
    const maxLayers = Math.max(1, access.max_layers || 1);

    const [name, setName] = useState('player.lua');
    const [source, setSource] = useState(sample);
    const [profile, setProfile] = useState(auth?.default_profile || access.profile || 'standard');
    const [layers, setLayers] = useState(Math.min(maxLayers, Math.max(1, auth?.default_layers || 6)));
    const [watermark, setWatermark] = useState(auth?.default_watermark ?? '');
    const [bind, setBind] = useState(auth?.default_bind ?? '');
    const [expires, setExpires] = useState('');
    const [seed, setSeed] = useState('');
    const [antiDebug, setAntiDebug] = useState(true);
    const [antiTamper, setAntiTamper] = useState(true);
    const [pack, setPack] = useState(true);
    const [sigil, setSigil] = useState(true);

    const [pending, setPending] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [result, setResult] = useState<EncodeResult | null>(null);
    const [copied, setCopied] = useState(false);

    const bytes = useMemo(() => new TextEncoder().encode(source).length, [source]);
    const lines = useMemo(() => source.split('\n').length, [source]);
    const allowed = access.unlimited || access.plan !== null;

    function chooseProfile(next: string) {
        setProfile(next);
        setLayers((current) => Math.min(current, maxLayers));
    }

    async function submit(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setPending(true);
        setError(null);
        setCopied(false);

        const payload: Record<string, unknown> = {
            name: name.trim() || 'untitled.lua',
            source,
            profile,
            layers,
            sigil,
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

    function loadFile(file: File | undefined) {
        if (!file) {
            return;
        }
        const reader = new FileReader();
        reader.onload = () => {
            setSource(String(reader.result ?? ''));
            setName(file.name);
        };
        reader.readAsText(file);
    }

    return (
        <AppShell
            title="Encode"
            description="Protect a Lua chunk and tune how deep the stack runs."
            lead="Paste the chunk, pick a profile, then set how many layers the loader stacks. The engine clamps the dial to whatever your window unlocks."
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

            <form onSubmit={submit} className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_360px]">
                <section className="card overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-5 py-3">
                        <div className="flex min-w-0 items-center gap-3">
                            <span className="h-1.5 w-1.5 flex-none rounded-full bg-accent" />
                            <input
                                aria-label="File name"
                                value={name}
                                onChange={(event) => setName(event.target.value)}
                                className="w-[180px] min-w-0 border-0 bg-transparent p-0 text-[14px] text-ink"
                                placeholder="player.lua"
                            />
                        </div>
                        <div className="flex flex-wrap items-center gap-3 text-[12px] text-faint">
                            <span className="mono">{lines} lines</span>
                            <span className="mono">{formatBytes(bytes)}</span>
                            <label className="btn btn--quiet btn--sm cursor-pointer">
                                <input
                                    type="file"
                                    accept=".lua,.luau,.txt,text/plain"
                                    className="sr-only"
                                    onChange={(event) => loadFile(event.target.files?.[0])}
                                />
                                Load file
                            </label>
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
                        className="field code min-h-[360px] w-full resize-y rounded-none border-0 bg-sunken p-5 text-[13px] leading-[1.7] focus:bg-sunken"
                        spellCheck={false}
                        value={source}
                        onChange={(event) => setSource(event.target.value)}
                    />

                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line px-5 py-3 text-[12px] text-faint">
                        <span>Target: Lua 5.1, runs on Luau</span>
                        <span className="mono">
                            {profile} · {layers} layer{layers === 1 ? '' : 's'}
                        </span>
                    </div>
                </section>

                <aside className="flex flex-col gap-6">
                    <section className="card p-5">
                        <div className="flex items-start justify-between gap-3">
                            <h2 className="card-title">Settings</h2>
                            <span className="tag">{access.unlimited ? '∞' : `cap ${maxLayers}`}</span>
                        </div>

                        <div className="mt-5">
                            <p className="label mb-2 text-ink">Profile</p>
                            <div className="seg w-full" role="group" aria-label="Profile">
                                {profiles.map((item) => {
                                    const locked = item.rank > ceiling;
                                    return (
                                        <button
                                            key={item.id}
                                            type="button"
                                            className="flex-1"
                                            aria-pressed={profile === item.id}
                                            disabled={locked}
                                            title={locked ? 'Needs a higher plan' : item.note}
                                            onClick={() => chooseProfile(item.id)}
                                        >
                                            {item.label}
                                        </button>
                                    );
                                })}
                            </div>
                        </div>

                        <div className="mt-5">
                            <div className="flex items-end justify-between gap-3">
                                <label htmlFor="layers" className="label text-ink">
                                    Depth
                                </label>
                                <span className="mono text-[13px] text-ink">
                                    {layers} layer{layers === 1 ? '' : 's'}
                                </span>
                            </div>
                            <input
                                id="layers"
                                type="range"
                                className="dial mt-2"
                                min={1}
                                max={maxLayers}
                                step={1}
                                value={layers}
                                disabled={maxLayers <= 1}
                                onChange={(event) => setLayers(Number(event.target.value))}
                            />
                            <div className="ticks">
                                <span>1</span>
                                <span>{maxLayers}</span>
                            </div>
                            <p className="mt-2 text-[12px] leading-relaxed text-faint">
                                Each layer adds a stream pass inside the loader and a transform round. Deeper runs
                                slower on first load, never on repeat.
                            </p>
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
                            {(
                                [
                                    ['Anti-debug', antiDebug, setAntiDebug],
                                    ['Anti-tamper', antiTamper, setAntiTamper],
                                    ['Pack output', pack, setPack],
                                    ['Glyph seal', sigil, setSigil],
                                ] as const
                            ).map(([label, value, setter]) => (
                                <label key={label} className="flex items-center justify-between gap-3 text-[14px]">
                                    <span className="text-muted">{label}</span>
                                    <span className="switch">
                                        <input
                                            type="checkbox"
                                            checked={value}
                                            onChange={(event) => setter(event.target.checked)}
                                            aria-label={label}
                                        />
                                        <span />
                                    </span>
                                </label>
                            ))}
                        </div>
                    </section>

                    <button
                        type="submit"
                        className="btn btn--primary w-full"
                        disabled={pending || !allowed || !source.trim()}
                    >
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

                    <div className="console overflow-hidden">
                        <div className="console__bar">
                            <span className="mono text-[11px] tracking-[0.1em] text-panel-faint uppercase">
                                protected.lua
                            </span>
                            <span className="glyph-rail max-w-[55%] text-panel-faint" aria-hidden="true">
                                ⟁⟂⟃⟄⟅⟆ ⧉⧊⧋⧌ ⌀⌁⌃⌄ ᛝᛞᛟ ᚠᚢᚦᚨ ⚚⚛⚜ ⛢⛣ ✦✧✩ ⍣⍤ ↀↁ ⌬⍟
                            </span>
                        </div>
                        <pre className="code max-h-[420px] overflow-auto p-5 text-[12px] leading-[1.7] text-panel-muted">
                            <code>{result.output}</code>
                        </pre>
                    </div>
                </section>
            ) : null}
        </AppShell>
    );
}

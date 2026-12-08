import { useState } from 'react';

import { AppShell } from '@/components/AppShell';
import { HttpError, http } from '@/lib/http';
import { formatDate, initials } from '@/lib/format';
import type { Access, User } from '@/lib/types';

type Props = {
    account: User;
    access: Access;
};

type Tab = 'identity' | 'defaults' | 'security';

const profileChoices = [
    { id: 'light', label: 'Light', note: 'fast, small output' },
    { id: 'standard', label: 'Standard', note: 'the balanced default' },
    { id: 'max', label: 'Max', note: 'deepest transform stack' },
];

export default function Profile({ account, access }: Props) {
    const [tab, setTab] = useState<Tab>('identity');

    const [name, setName] = useState(account.name);
    const [phone, setPhone] = useState(account.phone ?? '');
    const [headline, setHeadline] = useState(account.headline ?? '');

    const [profile, setProfile] = useState(account.default_profile || 'standard');
    const [layers, setLayers] = useState(account.default_layers || 6);
    const [watermark, setWatermark] = useState(account.default_watermark ?? '');
    const [bind, setBind] = useState(account.default_bind ?? '');
    const [reduceMotion, setReduceMotion] = useState(Boolean(account.reduce_motion));

    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [status, setStatus] = useState<string | null>(null);

    const [current, setCurrent] = useState('');
    const [next, setNext] = useState('');
    const [rotating, setRotating] = useState(false);
    const [pwStatus, setPwStatus] = useState<string | null>(null);
    const [pwError, setPwError] = useState<string | null>(null);

    const ceiling = access?.max_layers ?? 12;

    async function save(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        setError(null);
        setStatus(null);

        try {
            await http.patch('/profile', {
                name: name.trim(),
                phone: phone.trim(),
                headline: headline.trim(),
                default_profile: profile,
                default_layers: layers,
                default_watermark: watermark.trim(),
                default_bind: bind.trim(),
                reduce_motion: reduceMotion,
            });
            setStatus('Saved. The encoder will open with these defaults.');
        } catch (err) {
            setError(err instanceof HttpError ? err.firstError() : 'Could not save the profile.');
        } finally {
            setSaving(false);
        }
    }

    async function rotatePassword(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setRotating(true);
        setPwError(null);
        setPwStatus(null);

        try {
            await http.patch('/profile/password', { current_password: current, password: next });
            setCurrent('');
            setNext('');
            setPwStatus('Password rotated.');
        } catch (err) {
            setPwError(err instanceof HttpError ? err.firstError() : 'Could not change the password.');
        } finally {
            setRotating(false);
        }
    }

    return (
        <AppShell
            title="Profile"
            description="Your display name, WhatsApp number and encoder defaults."
            lead="The name shows in the header. The encoder opens with the defaults you keep here, and the depth dial caps at what your plan unlocks."
        >
            <div className="grid gap-6 lg:grid-cols-[300px_minmax(0,1fr)]">
                <aside className="flex flex-col gap-6">
                    <section className="plate overflow-hidden">
                        <div className="flex items-start gap-4 px-5 pt-5">
                            <span className="avatar avatar--lg">{initials(name || account.name)}</span>
                            <div className="min-w-0">
                                <p className="truncate text-[16px] font-medium text-ink">{name || account.name}</p>
                                <p className="truncate text-[13px] text-muted">{account.email}</p>
                                <span className="tag mt-2">{account.role}</span>
                            </div>
                        </div>
                        <p className="mt-4 border-t border-line px-5 py-3 text-[13px] leading-relaxed text-muted">
                            {headline.trim() || 'No headline yet. One line is enough.'}
                        </p>
                        <div className="glyph-rail border-t border-line px-5 py-2" aria-hidden="true">
                            ᛝᛞᛟ ᚠᚢᚦᚨᚱ ⟁⟐⟑ ⧉⧊⧋ ◈◉◊ ✦✧✩
                        </div>
                    </section>

                    <section className="card p-5">
                        <h2 className="card-title">On this account</h2>
                        <dl className="mt-4 flex flex-col gap-3 text-[14px]">
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Joined</dt>
                                <dd className="mono text-ink">{formatDate(account.created_at)}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Number</dt>
                                <dd className="mono text-ink">#{account.id}</dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Ceiling</dt>
                                <dd className="mono text-ink">
                                    {access?.unlimited ? '∞' : `${ceiling} layers`}
                                </dd>
                            </div>
                            <div className="flex items-center justify-between gap-4">
                                <dt className="text-muted">Window</dt>
                                <dd className="mono text-[12px] text-ink">
                                    {access?.unlimited
                                        ? 'unlimited'
                                        : access?.expires_at
                                          ? formatDate(access.expires_at)
                                          : 'none'}
                                </dd>
                            </div>
                        </dl>
                    </section>
                </aside>

                <section className="card overflow-hidden">
                    <div className="tabs px-4" role="tablist" aria-label="Profile sections">
                        {(
                            [
                                ['identity', 'Identity'],
                                ['defaults', 'Encode defaults'],
                                ['security', 'Security'],
                            ] as const
                        ).map(([id, label]) => (
                            <button
                                key={id}
                                type="button"
                                role="tab"
                                aria-selected={tab === id}
                                onClick={() => {
                                    setTab(id);
                                    setError(null);
                                    setStatus(null);
                                }}
                            >
                                {label}
                            </button>
                        ))}
                    </div>

                    {tab === 'security' ? (
                        <form className="flex flex-col gap-5 p-6" onSubmit={rotatePassword} noValidate>
                            <div className="max-w-[440px]">
                                <h2 className="card-title">Password</h2>
                                <p className="mt-1 text-[13px] text-muted">
                                    Rotating this signs nothing out. Sessions stay valid until they end on their own.
                                </p>
                            </div>

                            <div className="max-w-[440px]">
                                <label htmlFor="current" className="label mb-2 block text-ink">
                                    Current password
                                </label>
                                <input
                                    id="current"
                                    type="password"
                                    className="field"
                                    autoComplete="current-password"
                                    value={current}
                                    onChange={(event) => setCurrent(event.target.value)}
                                />
                            </div>

                            <div className="max-w-[440px]">
                                <label htmlFor="next" className="label mb-2 block text-ink">
                                    New password
                                </label>
                                <input
                                    id="next"
                                    type="password"
                                    className="field"
                                    autoComplete="new-password"
                                    value={next}
                                    onChange={(event) => setNext(event.target.value)}
                                />
                                <p className="mt-1.5 text-[12px] text-faint">At least 8 characters.</p>
                            </div>

                            <div className="flex flex-wrap items-center gap-3">
                                <button type="submit" className="btn btn--primary" disabled={rotating}>
                                    {rotating ? 'Rotating…' : 'Rotate password'}
                                </button>
                                <span className="min-h-[20px] text-[13px]" role="status" aria-live="polite">
                                    {pwError ? (
                                        <span className="text-bad">{pwError}</span>
                                    ) : pwStatus ? (
                                        <span className="text-ok">{pwStatus}</span>
                                    ) : null}
                                </span>
                            </div>
                        </form>
                    ) : (
                        <form className="flex flex-col gap-5 p-6" onSubmit={save} noValidate>
                            {tab === 'identity' ? (
                                <>
                                    <div>
                                        <label htmlFor="name" className="label mb-2 block text-ink">
                                            Display name
                                        </label>
                                        <input
                                            id="name"
                                            className="field"
                                            autoComplete="name"
                                            maxLength={120}
                                            value={name}
                                            onChange={(event) => setName(event.target.value)}
                                        />
                                    </div>

                                    <div>
                                        <label htmlFor="headline" className="label mb-2 block text-ink">
                                            Headline
                                        </label>
                                        <input
                                            id="headline"
                                            className="field"
                                            maxLength={82}
                                            placeholder="one line under your name"
                                            value={headline}
                                            onChange={(event) => setHeadline(event.target.value)}
                                        />
                                    </div>

                                    <div>
                                        <label htmlFor="phone" className="label mb-2 block text-ink">
                                            WhatsApp number
                                        </label>
                                        <input
                                            id="phone"
                                            className="field"
                                            type="tel"
                                            inputMode="tel"
                                            autoComplete="tel"
                                            placeholder="0878 1947 1008"
                                            maxLength={20}
                                            value={phone}
                                            onChange={(event) => setPhone(event.target.value)}
                                        />
                                        <p className="mt-1.5 text-[12px] text-faint">
                                            Local or international format. Stored as one normalized value.
                                        </p>
                                    </div>

                                    <div>
                                        <label htmlFor="email" className="label mb-2 block text-ink">
                                            Email
                                        </label>
                                        <input id="email" className="field" value={account.email} readOnly disabled />
                                        <p className="mt-1.5 text-[12px] text-faint">Email changes are not open yet.</p>
                                    </div>
                                </>
                            ) : (
                                <>
                                    <div>
                                        <p className="label mb-2 text-ink">Default profile</p>
                                        <div className="grid gap-2 sm:grid-cols-3">
                                            {profileChoices.map((choice) => {
                                                const base = access?.unlimited
                                                    ? 'max'
                                                    : access?.profile || 'light';
                                                const locked =
                                                    profileChoices.findIndex((x) => x.id === choice.id) >
                                                    profileChoices.findIndex((x) => x.id === base);
                                                return (
                                                    <button
                                                        key={choice.id}
                                                        type="button"
                                                        disabled={locked}
                                                        onClick={() => setProfile(choice.id)}
                                                        aria-pressed={profile === choice.id}
                                                        className={
                                                            profile === choice.id
                                                                ? 'plate border-accent bg-raised px-3 py-3 text-left'
                                                                : 'plate px-3 py-3 text-left'
                                                        }
                                                    >
                                                        <span className="block text-[14px] text-ink">{choice.label}</span>
                                                        <span className="block text-[11px] text-faint">
                                                            {locked ? 'needs a higher plan' : choice.note}
                                                        </span>
                                                    </button>
                                                );
                                            })}
                                        </div>
                                    </div>

                                    <div>
                                        <div className="flex items-end justify-between gap-3">
                                            <label htmlFor="layers" className="label text-ink">
                                                Default depth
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
                                            max={Math.max(4, Math.min(12, ceiling))}
                                            step={1}
                                            value={layers}
                                            onChange={(event) => setLayers(Number(event.target.value))}
                                        />
                                        <div className="ticks">
                                            <span>1</span>
                                            <span>capped at {Math.max(4, Math.min(12, ceiling))}</span>
                                        </div>
                                        <p className="mt-2 text-[12px] leading-relaxed text-faint">
                                            Depth stacks stream passes and adds transform rounds. Higher is slower to load.
                                        </p>
                                    </div>

                                    <div>
                                        <label htmlFor="watermark" className="label mb-2 block text-ink">
                                            Default watermark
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

                                    <div>
                                        <label htmlFor="bind" className="label mb-2 block text-ink">
                                            Default license bind
                                        </label>
                                        <input
                                            id="bind"
                                            className="field"
                                            value={bind}
                                            onChange={(event) => setBind(event.target.value)}
                                            placeholder="place id, user id, or key"
                                            maxLength={120}
                                        />
                                    </div>

                                    <label className="flex items-center justify-between gap-4 border-t border-line pt-5">
                                        <span>
                                            <span className="block text-[14px] text-ink">Reduce motion</span>
                                            <span className="block text-[12px] text-faint">
                                                Drops the depth tilt across the workspace.
                                            </span>
                                        </span>
                                        <span className="switch">
                                            <input
                                                type="checkbox"
                                                checked={reduceMotion}
                                                onChange={(event) => setReduceMotion(event.target.checked)}
                                                aria-label="Reduce motion"
                                            />
                                            <span />
                                        </span>
                                    </label>
                                </>
                            )}

                            <div className="flex flex-wrap items-center gap-3 border-t border-line pt-5">
                                <button type="submit" className="btn btn--primary" disabled={saving}>
                                    {saving ? 'Saving…' : 'Save changes'}
                                </button>
                                <span className="min-h-[20px] text-[13px]" role="status" aria-live="polite">
                                    {error ? (
                                        <span className="text-bad">{error}</span>
                                    ) : status ? (
                                        <span className="text-ok">{status}</span>
                                    ) : null}
                                </span>
                            </div>
                        </form>
                    )}
                </section>
            </div>
        </AppShell>
    );
}

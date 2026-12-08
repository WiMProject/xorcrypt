import { Head, Link, usePage } from '@inertiajs/react';

import { ClosingFooter } from '@/components/ClosingFooter';
import { CodeWindow } from '@/components/CodeWindow';
import { SiteHeader } from '@/components/SiteHeader';
import { StatsRow } from '@/components/StatsRow';
import { Tilt } from '@/components/Tilt';
import { formatBytes, formatPrice } from '@/lib/format';
import type { Plan, SharedProps } from '@/lib/types';

type Props = {
    plans: Plan[];
};

const profiles = [
    {
        name: 'Light',
        line: 'Strings and numbers are encoded. The chunk keeps its shape and the run stays cheap.',
        tags: ['string encode', 'number encode', 'smallest output'],
        sample: ['local s = "hi"', '→ local s=_d("a9Fb")'],
    },
    {
        name: 'Standard',
        line: 'Lua control flow is rebuilt, then the loader is encrypted, checksummed and reseeded.',
        tags: ['control flow', 'encrypted loader', 'checksum'],
        sample: ['if x then run()', '→ a7(1) a7(4)'],
    },
    {
        name: 'Max',
        line: 'Every layer the engine has, with a license bind, anti-debug and a packed Lua payload.',
        tags: ['license bind', 'anti-debug', 'packed'],
        sample: ['_L=load(_K("…"))', '→ bind + unpack'],
    },
];

const steps = [
    {
        n: '01',
        title: 'Parses the Lua chunk',
        body: 'The file goes through a Lua 5.1 parser. A syntax error stops the job before anything is written.',
    },
    {
        n: '02',
        title: 'Rebuilds the Lua control flow',
        body: 'Strings, numbers and branches become a state machine with shuffled blocks and paths that never run.',
    },
    {
        n: '03',
        title: 'Wraps the encrypted loader',
        body: 'A decoder runs first, checks the license when you bind one, then hands over to the rebuilt chunk.',
    },
];

export default function Welcome({ plans }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const paid = plans.filter((plan) => !plan.is_trial).slice(0, 3);
    const startHref = auth ? '/encode' : '/register';

    return (
        <>
            <Head title="XoRCrypt: Lua code protection for shipped scripts">
                <meta
                    name="description"
                    content="XoRCrypt rewrites readable Lua into a payload that still runs in Roblox, Luau and Lua 5.1, with license checks built in."
                />
            </Head>

            <SiteHeader />

            <main id="top">
                <section className="hero" data-enter>
                    <div className="wrap">
                        <div className="hero-text">
                            <span className="pill">
                                <span className="dot" />
                                Lua 5.1 and Luau
                            </span>

                            <h1 className="h1 mt-6 max-w-[18ch]">Lua code protection for shipped scripts.</h1>

                            <p className="lead mt-5 max-w-[52ch]">
                                Rewrites readable Lua into a payload that still runs in Roblox, Luau and Lua 5.1. A
                                trial runs 3 or 7 days, no card needed.
                            </p>

                            <div className="btn-row mt-8 flex w-full flex-col items-center justify-center gap-3 sm:w-auto sm:flex-row">
                                <Link href={startHref} className="btn btn--primary w-full sm:w-auto">
                                    Protect a script
                                </Link>
                                <Link href="/plans" className="btn btn--secondary w-full sm:w-auto">
                                    See plans
                                </Link>
                            </div>

                            <div className="hero-window">
                                <CodeWindow />
                            </div>
                        </div>
                    </div>
                </section>

                <section id="how">
                    <div className="wrap grid grid-cols-12 gap-6">
                        <div className="col-span-12 flex flex-col gap-6 lg:col-span-6">
                            <div>
                                <p className="label">The pipeline</p>
                                <h2 className="h2 mt-4">How the engine rebuilds a Lua chunk.</h2>
                                <p className="lead mt-4 max-w-[46ch]">
                                    Three passes over one file. Every run reseeds, so the same script never encodes
                                    twice the same way.
                                </p>
                            </div>

                            <div className="flex flex-col">
                                {steps.map((step, i) => (
                                    <div
                                        key={step.n}
                                        className={`py-5 ${i === 0 ? 'border-t' : ''} border-b border-line`}
                                    >
                                        <h3 className="h3">
                                            <span className="mono mr-3 text-[12px] font-normal text-faint">
                                                {step.n}
                                            </span>
                                            {step.title}
                                        </h3>
                                        <p className="mt-2 max-w-[46ch] text-[15px] leading-relaxed text-muted">
                                            {step.body}
                                        </p>
                                    </div>
                                ))}
                            </div>
                        </div>

                        <div className="col-span-12 lg:col-span-6">
                            <div className="depth">
                                <Tilt className="sheet depth__stack" max={3}>
                                    <div className="card flex flex-col" data-ui>
                                        <div className="flex items-center justify-between border-b border-line px-6 py-4">
                                            <span className="mono text-[12px] tracking-[0.08em] text-faint uppercase">
                                                one sample, light profile
                                            </span>
                                            <span className="tag">48 B in</span>
                                        </div>
                                        <div className="grid grid-cols-12 divide-x divide-line">
                                            <div className="col-span-6 px-6 py-5">
                                                <p className="label">Bytes out</p>
                                                <p className="mono mt-2 text-[26px] leading-none text-ink">2,298</p>
                                                <p className="mt-2 text-[13px] text-faint">From a 48 byte file</p>
                                            </div>
                                            <div className="col-span-6 px-6 py-5">
                                                <p className="label">Layers</p>
                                                <p className="mono mt-2 text-[26px] leading-none text-ink">12</p>
                                                <p className="mt-2 text-[13px] text-faint">dial, one to twelve</p>
                                            </div>
                                        </div>
                                        <div className="border-t border-line bg-panel p-5">
                                            <p className="label mb-3 text-panel-faint">First line of the output</p>
                                            <pre className="code whitespace-pre-wrap break-all text-panel-muted">
                                                <code>{'local _yaKd="n+b#g5G-}W)HjlTMCQmD42%NEy|:~0u<YreSA91.$V,B*{=Z"'}</code>
                                            </pre>
                                            <p className="mono mt-3 text-[11px] text-panel-faint">
                                                no readable string left · 47 chars in, 2,298 out
                                            </p>
                                        </div>
                                        <div className="flex items-center justify-between border-t border-line px-6 py-4 text-[13px] text-muted">
                                            <span>strings 1 · numbers 2 · states 0</span>
                                            <span className="mono text-faint">light</span>
                                        </div>
                                    </div>
                                </Tilt>
                            </div>
                        </div>
                    </div>
                </section>

                <section id="profiles">
                    <div className="wrap flex flex-col gap-6">
                        <div className="flex flex-col">
                            <p className="label">Profiles</p>
                            <h2 className="h2 mt-4">One engine, three Lua profiles.</h2>
                            <p className="mt-4 max-w-[56ch] text-[15px] leading-relaxed text-muted">
                                Your plan sets the ceiling. The engine clamps each request to it, so no layer above
                                your tier ever runs on a job.
                            </p>
                        </div>

                        <div className="grid grid-cols-12 gap-6">
                            {profiles.map((profile, i) => (
                                <article key={profile.name} className="card col-span-12 flex flex-col md:col-span-4">
                                    <div className="flex items-center justify-between border-b border-line px-6 py-4">
                                        <h3 className="card-title">{profile.name}</h3>
                                        {profile.name === 'Standard' ? (
                                            <span className="tag tag--accent">default</span>
                                        ) : (
                                            <span className="mono text-[12px] text-faint">0{i + 1}</span>
                                        )}
                                    </div>
                                    <div className="flex flex-1 flex-col p-6">
                                        <p className="text-[15px] leading-relaxed text-muted">{profile.line}</p>
                                        <div className="mt-5 border border-line bg-raised px-3 py-2" data-ui>
                                            {profile.sample.map((row) => (
                                                <p key={row} className="code text-[11px] text-muted">
                                                    {row}
                                                </p>
                                            ))}
                                        </div>
                                        <ul className="mt-5 flex flex-wrap gap-2">
                                            {profile.tags.map((tag) => (
                                                <li key={tag} className="tag">
                                                    {tag}
                                                </li>
                                            ))}
                                        </ul>
                                    </div>
                                </article>
                            ))}
                        </div>

                        <div className="hidden md:block">
                            <StatsRow
                                figures={[
                                    { value: '12', label: 'Deepest layer dial, set per job inside your plan ceiling.' },
                                    { value: '3', label: 'Profiles, each with its own ceiling on the plan.' },
                                    { value: '30', label: 'Days the output and the job stay on your account.' },
                                ]}
                            />
                        </div>
                    </div>
                </section>

                <section id="pricing">
                    <div className="wrap flex flex-col justify-between gap-6">
                        <div className="flex flex-col">
                            <p className="label">Pricing</p>
                            <h2 className="h2 mt-4">Lua plans for every window.</h2>
                            <p className="mt-4 max-w-[56ch] text-[15px] leading-relaxed text-muted">
                                Keys are sold by resellers. Redeem one and the window opens on your account, no
                                gateway and no card on file.
                            </p>
                        </div>

                        <div className="grid grid-cols-12 gap-6">
                            {paid.map((plan) => (
                                <article key={plan.id} className="card col-span-12 flex flex-col md:col-span-4">
                                    <div className="flex items-baseline justify-between border-b border-line px-6 py-4">
                                        <h3 className="card-title">{plan.name}</h3>
                                        <span className="mono text-[12px] text-faint">{plan.profile}</span>
                                    </div>
                                    <div className="flex flex-1 flex-col p-6">
                                        <p className="text-[32px] leading-none tracking-[-0.03em] text-ink tabular-nums">
                                            {formatPrice(plan.price_cents, plan.currency)}
                                        </p>
                                        <div className="mt-5 flex flex-col gap-1.5 text-[13px] text-muted">
                                            <p className="flex items-center gap-2">
                                                <span className="h-1 w-1 rounded-full bg-accent" />
                                                {formatBytes(plan.max_bytes)} per payload
                                            </p>
                                            <p className="flex items-center gap-2">
                                                <span className="h-1 w-1 rounded-full bg-accent" />
                                                {plan.duration_days}-day window from redeem
                                            </p>
                                        </div>
                                        <div className="mt-5 border border-line bg-raised px-3 py-2" data-ui>
                                            <p className="mono text-[11px] text-muted">
                                                XRC-{plan.duration_days}D-····-{plan.name.slice(0, 3).toUpperCase()}
                                            </p>
                                        </div>
                                    </div>
                                    <div className="px-6 pb-6">
                                        <Link href="/keys" className="btn btn--secondary w-full">
                                            Redeem a {plan.duration_days}-day key
                                        </Link>
                                    </div>
                                </article>
                            ))}
                        </div>

                        <div className="hidden grid-cols-12 gap-6 md:grid">
                            <div className="col-span-12 md:col-span-4">
                                <p className="label">Trial</p>
                                <p className="mt-2 text-[14px] leading-relaxed text-muted">
                                    3 or 7 days on the standard profile, no card.
                                </p>
                            </div>
                            <div className="col-span-12 md:col-span-4">
                                <p className="label">Reseller</p>
                                <p className="mt-2 text-[14px] leading-relaxed text-muted">
                                    Credits buy keys in bulk at the reseller rate.
                                </p>
                            </div>
                            <div className="col-span-12 md:col-span-4">
                                <p className="label">Renewal</p>
                                <p className="mt-2 text-[14px] leading-relaxed text-muted">
                                    A new key stacks onto the window you already have.
                                </p>
                            </div>
                        </div>
                    </div>
                </section>
            </main>

            <ClosingFooter />
        </>
    );
}

import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { http } from '@/lib/http';
import { initials } from '@/lib/format';
import type { SharedProps } from '@/lib/types';

import { Logo } from './Logo';

type NavItem = { label: string; href: string };

const guestLinks: NavItem[] = [
    { label: 'How it works', href: '/#how' },
    { label: 'Profiles', href: '/#profiles' },
    { label: 'Pricing', href: '/plans' },
];

export function SiteHeader() {
    const page = usePage<SharedProps>();
    const auth = page.props.auth;
    const url = page.url;
    const [open, setOpen] = useState(false);

    const path = url.split('?')[0];

    const appLinks: NavItem[] = [
        { label: 'Dashboard', href: '/dashboard' },
        { label: 'Encode', href: '/encode' },
        { label: 'Jobs', href: '/jobs' },
        { label: 'API keys', href: '/keys' },
    ];

    if (auth?.role === 'reseller' || auth?.role === 'admin') {
        appLinks.push({ label: 'Reseller', href: '/reseller' });
    }
    if (auth?.role === 'admin') {
        appLinks.push({ label: 'Admin', href: '/admin' });
    }

    const links = auth ? appLinks : guestLinks;

    async function signOut() {
        try {
            await http.post('/logout');
        } finally {
            window.location.assign('/');
        }
    }

    return (
        <header className="nav">
            <div className="wrap nav__bar">
                <div className="flex items-center gap-10">
                    <Logo />
                    <nav className="hidden items-center gap-7 lg:flex" aria-label="Main">
                        {links.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                className="nav-link"
                                aria-current={path === item.href ? 'page' : undefined}
                            >
                                {item.label}
                            </Link>
                        ))}
                    </nav>
                </div>

                <div className="hidden items-center gap-3 lg:flex">
                    {auth ? (
                        <>
                            <Link
                                href="/profile"
                                className="flex items-center gap-2.5 text-[14px] text-muted no-underline transition-colors hover:text-ink"
                            >
                                <span className="flex h-8 w-8 items-center justify-center rounded-md border border-line bg-surface text-[12px] font-medium text-ink">
                                    {initials(auth.name)}
                                </span>
                                <span className="max-w-[160px] truncate">{auth.name}</span>
                            </Link>
                            <button type="button" onClick={signOut} className="btn btn--quiet btn--sm">
                                Sign out
                            </button>
                        </>
                    ) : (
                        <>
                            <Link href="/login" className="btn btn--quiet btn--sm">
                                Sign in
                            </Link>
                            <Link href="/register" className="btn btn--primary btn--sm">
                                Start a trial
                            </Link>
                        </>
                    )}
                </div>

                <button
                    type="button"
                    className="btn btn--secondary btn--sm h-11 w-11 px-0 lg:hidden"
                    aria-label={open ? 'Close menu' : 'Open menu'}
                    aria-expanded={open}
                    onClick={() => setOpen((value) => !value)}
                >
                    <svg width="18" height="18" viewBox="0 0 18 18" aria-hidden="true">
                        {open ? (
                            <path d="M3 3l12 12M15 3L3 15" stroke="currentColor" strokeWidth="1.5" />
                        ) : (
                            <path d="M2 5h14M2 9h14M2 13h14" stroke="currentColor" strokeWidth="1.5" />
                        )}
                    </svg>
                </button>
            </div>

            {open && (
                <div className="fixed inset-x-0 top-[72px] bottom-0 z-40 flex flex-col overflow-y-auto bg-bg lg:hidden">
                    <nav className="wrap flex flex-1 flex-col py-4" aria-label="Mobile">
                        {links.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                onClick={() => setOpen(false)}
                                className="flex h-14 items-center border-b border-line-soft text-[17px] text-ink no-underline"
                            >
                                {item.label}
                            </Link>
                        ))}
                    </nav>
                    <div className="wrap flex flex-col gap-3 pb-8">
                        {auth ? (
                            <>
                                <Link href="/profile" className="btn btn--secondary w-full">
                                    {auth.name}
                                </Link>
                                <button type="button" onClick={signOut} className="btn btn--primary w-full">
                                    Sign out
                                </button>
                            </>
                        ) : (
                            <>
                                <Link href="/login" className="btn btn--secondary w-full">
                                    Sign in
                                </Link>
                                <Link href="/register" className="btn btn--primary w-full">
                                    Start a trial
                                </Link>
                            </>
                        )}
                    </div>
                </div>
            )}
        </header>
    );
}

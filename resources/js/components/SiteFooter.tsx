import { Link, usePage } from '@inertiajs/react';

import type { SharedProps } from '@/lib/types';

import { Logo } from './Logo';

export function SiteFooter() {
    const { auth } = usePage<SharedProps>().props;

    const product = [
        { label: 'How it works', href: '/#how' },
        { label: 'Profiles', href: '/#profiles' },
        { label: 'Pricing', href: '/plans' },
    ];

    const workspace = auth
        ? [
              { label: 'Dashboard', href: '/dashboard' },
              { label: 'Encode', href: '/encode' },
              { label: 'Jobs', href: '/jobs' },
              { label: 'API keys', href: '/keys' },
          ]
        : [
              { label: 'Sign in', href: '/login' },
              { label: 'Create an account', href: '/register' },
              { label: 'Redeem a key', href: '/keys' },
          ];

    return (
        <footer className="border-t border-line bg-raised">
            <div className="wrap grid gap-12 py-14 md:grid-cols-[1.6fr_1fr_1fr]">
                <div>
                    <Logo />
                    <p className="mt-4 max-w-[320px] text-[14px] leading-relaxed text-muted">
                        Lua protection for scripts that ship to other people. Built on a Go engine, runs on Lua 5.1
                        and Luau.
                    </p>
                </div>

                <div>
                    <h3 className="label mb-4">Product</h3>
                    <ul className="flex flex-col gap-2.5">
                        {product.map((item) => (
                            <li key={item.href}>
                                <Link
                                    href={item.href}
                                    className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                >
                                    {item.label}
                                </Link>
                            </li>
                        ))}
                    </ul>
                </div>

                <div>
                    <h3 className="label mb-4">Workspace</h3>
                    <ul className="flex flex-col gap-2.5">
                        {workspace.map((item) => (
                            <li key={item.href}>
                                <Link
                                    href={item.href}
                                    className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                >
                                    {item.label}
                                </Link>
                            </li>
                        ))}
                    </ul>
                </div>
            </div>

            <div className="wrap flex flex-col gap-2 border-t border-line py-5 text-[13px] text-faint sm:flex-row sm:items-center sm:justify-between">
                <span>© 2026 XoRCrypt. All rights reserved.</span>
                <span className="mono text-[12px]">Lua 5.1 · Luau · 17 transform layers</span>
            </div>
        </footer>
    );
}

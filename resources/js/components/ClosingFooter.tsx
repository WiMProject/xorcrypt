import { Link, usePage } from '@inertiajs/react';

import type { SharedProps } from '@/lib/types';

import { Mark } from './Logo';

/**
 * The close and the footer as one screen. The single wrap holds exactly two
 * blocks: the call filling the top, the links row anchored to the foot.
 */
export function ClosingFooter() {
    const { auth } = usePage<SharedProps>().props;
    const startHref = auth ? '/encode' : '/register';

    const product = [
        { label: 'How it works', href: '/#how' },
        { label: 'Profiles', href: '/#profiles' },
        { label: 'Pricing', href: '/plans' },
    ];

    return (
        <footer className="closing bg-raised">
            <div className="wrap flex flex-col justify-between gap-16">
                <div className="flex flex-col gap-8">
                    <p className="label">Start here</p>

                    <h2 className="h2 max-w-[24ch]">Lua protection, ready when the script ships.</h2>

                    <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
                        <Link href={startHref} className="btn btn--primary w-full sm:w-auto">
                            Protect a script
                        </Link>
                        {auth ? (
                            <Link href="/dashboard" className="btn btn--secondary w-full sm:w-auto">
                                Open dashboard
                            </Link>
                        ) : (
                            <Link href="/login" className="btn btn--secondary w-full sm:w-auto">
                                Sign in
                            </Link>
                        )}
                    </div>

                    <p className="max-w-[46ch] text-[15px] leading-relaxed text-muted">
                        A trial runs three or seven days and needs no card. Paid windows open with a reseller key
                        redeemed on your account.
                    </p>
                </div>

                <div className="grid gap-6 border-t border-line pt-10 md:grid-cols-12">
                    <div className="md:col-span-6">
                        <div className="flex items-center gap-2.5">
                            <Mark size={22} />
                            <span className="text-[16px] font-medium tracking-[-0.03em] text-ink">XoRCrypt</span>
                        </div>
                        <p className="mt-4 max-w-[300px] text-[14px] leading-relaxed text-muted">
                            Lua protection for scripts that ship to other people. Runs on Lua 5.1 and Luau.
                        </p>
                        <span className="mt-6 block text-[13px] text-faint">© 2026 XoRCrypt. All rights reserved.</span>
                    </div>

                    <div className="md:col-span-3">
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

                    <div className="md:col-span-3">
                        <h3 className="label mb-4">Account</h3>
                        <ul className="flex flex-col gap-2.5">
                            {auth ? (
                                <>
                                    <li>
                                        <Link
                                            href="/dashboard"
                                            className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                        >
                                            Dashboard
                                        </Link>
                                    </li>
                                    <li>
                                        <Link
                                            href="/keys"
                                            className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                        >
                                            Redeem a key
                                        </Link>
                                    </li>
                                    <li>
                                        <Link
                                            href="/profile"
                                            className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                        >
                                            Profile
                                        </Link>
                                    </li>
                                </>
                            ) : (
                                <>
                                    <li>
                                        <Link
                                            href="/login"
                                            className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                        >
                                            Sign in
                                        </Link>
                                    </li>
                                    <li>
                                        <Link
                                            href="/register"
                                            className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                        >
                                            Create an account
                                        </Link>
                                    </li>
                                    <li>
                                        <Link
                                            href="/plans"
                                            className="text-[14px] text-muted no-underline transition-colors hover:text-ink"
                                        >
                                            Plans
                                        </Link>
                                    </li>
                                </>
                            )}
                        </ul>
                    </div>
                </div>
            </div>
        </footer>
    );
}

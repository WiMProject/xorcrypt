import { Head, Link } from '@inertiajs/react';

import { Logo } from '@/components/Logo';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const titles: Record<number, string> = {
    403: 'That door is locked.',
    404: 'Nothing at this address.',
    419: 'The page expired.',
    429: 'Slow down a moment.',
    500: 'The engine stopped.',
    503: 'Back in a minute.',
};

export default function Error({ error }: Props) {
    const title = titles[error.status] ?? 'Something went wrong.';

    return (
        <div className="flex min-h-screen flex-col bg-bg">
            <Head title={`${error.status} · XORCIST`} />

            <header className="h-[72px] border-b border-line">
                <div className="wrap flex h-full items-center">
                    <Logo />
                </div>
            </header>

            <main className="flex flex-1 items-center">
                <div className="wrap py-24">
                    <p className="mono text-[13px] text-accent">{error.status}</p>
                    <h1 className="page-title mt-4 max-w-[20ch]">{title}</h1>
                    <p className="mt-4 max-w-[52ch] text-[16px] leading-relaxed text-muted">
                        {error.message || 'The request could not be completed. Nothing was changed.'}
                    </p>

                    <div className="mt-8 flex flex-wrap gap-3">
                        <Link href="/" className="btn btn--primary">
                            Back to the start
                        </Link>
                        <Link href="/dashboard" className="btn btn--secondary">
                            Open the dashboard
                        </Link>
                    </div>
                </div>
            </main>
        </div>
    );
}

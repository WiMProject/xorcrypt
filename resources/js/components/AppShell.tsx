import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { SiteFooter } from './SiteFooter';
import { SiteHeader } from './SiteHeader';

type Props = {
    title: string;
    description?: string;
    lead?: string;
    actions?: ReactNode;
    children: ReactNode;
};

export function AppShell({ title, description, lead, actions, children }: Props) {
    return (
        <>
            <Head title={title}>
                {description ? <meta name="description" content={description} /> : null}
            </Head>
            <SiteHeader />
            <main className="min-h-svh pt-[72px]">
                <div className="wrap py-12 lg:py-16">
                    <div className="mb-10 flex flex-col gap-5 border-b border-line pb-8 sm:flex-row sm:items-end sm:justify-between">
                        <div className="max-w-[720px]">
                            <h1 className="page-title">{title}</h1>
                            {lead ? (
                                <p className="mt-3 max-w-[560px] text-[16px] leading-relaxed text-muted">{lead}</p>
                            ) : null}
                        </div>
                        {actions ? <div className="flex flex-wrap items-center gap-3">{actions}</div> : null}
                    </div>
                    {children}
                </div>
            </main>
            <SiteFooter />
        </>
    );
}

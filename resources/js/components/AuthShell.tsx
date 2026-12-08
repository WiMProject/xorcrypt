import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { SiteHeader } from './SiteHeader';

export function AuthShell({ title, meta, children }: { title: string; meta: string; children: ReactNode }) {
    return (
        <>
            <Head title={`${title} · XoRCrypt`}>
                <meta name="description" content={meta} />
            </Head>
            <SiteHeader />

            <main className="grid min-h-svh pt-[72px] lg:grid-cols-2">
                <div className="flex items-center justify-center px-6 py-16">
                    <div className="w-full max-w-[400px]">{children}</div>
                </div>

                <aside className="hidden flex-col justify-between border-l border-line bg-surface p-12 lg:flex">
                    <div>
                        <p className="label">Output preview</p>
                        <div className="mt-5 overflow-hidden rounded-md border border-panel-line bg-panel p-5">
                            <pre className="code leading-relaxed text-panel-muted">
                                <code>{`--[[ ⟁ ᚠᚢᚦᚨᚱ · XORCIST · seal 67932 · ⟡⚸⟡ ]]
local _xyaQ={
{1716311476,2894921564,2456666344, --⟦⟁⟂⟃⟧
2215272104,1927402161,4179556590},
{3333899893,3597427804,1923552932, --⟦⧉⧊⟧
3847366147,2292498315,403492078},
{701715777,1296974890,4034989987, --⟦ᛝᛞ⟧
989523355,3170323168,1634889457},
}
local _rLqA=7
local function _uWpE(t)
local o={}local n=0
for i=1,#t do local v=t[i]
o[n+1]=string.char(v//16777216%256)
o[n+2]=string.char(v//65536%256)
o[n+3]=string.char(v//256%256)
o[n+4]=string.char(v%256) n=n+4
end
return table.concat(o)
end`}</code>
                            </pre>
                        </div>
                    </div>

                    <div className="max-w-[380px]">
                        <p className="h3">Twelve layers, one file.</p>
                        <p className="mt-3 text-[15px] leading-relaxed text-muted">
                            Strings, numbers, control flow and the loader itself are rebuilt per job. The seed changes
                            the output, so two runs of the same file never match.
                        </p>
                        <ul className="mt-6 flex flex-col gap-2 text-[14px] text-muted">
                            <li className="flex items-center gap-2">
                                <span className="h-1 w-1 rounded-full bg-accent" /> Lua 5.1 target, Luau compatible
                            </li>
                            <li className="flex items-center gap-2">
                                <span className="h-1 w-1 rounded-full bg-accent" /> License bind and expiry checks
                            </li>
                            <li className="flex items-center gap-2">
                                <span className="h-1 w-1 rounded-full bg-accent" /> Output kept for 30 days
                            </li>
                        </ul>
                    </div>
                </aside>
            </main>
        </>
    );
}

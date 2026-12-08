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
                                <code>{`local _yaKd="n+b#g5G-}W)HjlTMCQmD42%NEy|:~0u<YreSA91.$V,B*{=Z"
local _Ejnc={} for i=1,#_yaKd do _Ejnc[_yaKd:sub(i,i)]=i-1 end
local function _zUHH(s)
local t={} local n=0
for i=1,#s,5 do local v=0
for j=i,i+4 do local c=_Ejnc[s:sub(j,j)] if not c then return "" end v=v*85+c end
t[n+1]=string.char(math.floor(v/16777216)%256)
t[n+2]=string.char(math.floor(v/65536)%256)
t[n+3]=string.char(math.floor(v/256)%256)
t[n+4]=string.char(v%256) n=n+4
end
return table.concat(t)
end`}</code>
                            </pre>
                        </div>
                    </div>

                    <div className="max-w-[380px]">
                        <p className="h3">Seventeen layers, one file.</p>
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

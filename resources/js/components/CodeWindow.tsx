const source: Array<[string, string]> = [
    ['local', ' Players = game:GetService("Pl…'],
    ['local', ' Stats = require(script.Stats)'],
    ['', ''],
    ['local function', ' onJoin(p)'],
    ['  local', ' save = Stats.load(p)'],
    ['  p:SetAttribute', '("coins", save.c)'],
    ['end', ''],
    ['Players.PlayerAdded', ':Connect(onJoin)'],
];

const output = [
    'local _yaKd="n+b#g5G-}W)HjlTMCQmD42%N"',
    'local _Ejnc={} for i=1,#_yaKd do',
    '  _Ejnc[_yaKd:sub(i,i)]=i-1 end',
    'local function _zUHH(s) local t={}',
    'local n=0 for i=1,#s,5 do local v=0',
    '  for j=i,i+4 do local c=_Ejnc[s:sub',
    '    (j,j)] if not c then return "" end',
    '    v=v*85+c end t[n+1]=string.char(',
    '    v//16777216%256) n=n+4 end',
    'return table.concat(t) end',
];

export function CodeWindow() {
    return (
        <div
            className="card border-panel-line bg-panel text-left"
            data-ui
            aria-label="A Lua file beside its protected output"
        >
            <div className="flex h-10 items-center justify-between border-b border-panel-line bg-panel-raised px-4">
                <div className="flex items-center gap-5 text-[12px]">
                    <span className="flex items-center gap-2 text-panel-ink">
                        <span className="h-1.5 w-1.5 rounded-full bg-panel-accent" />
                        player.lua
                    </span>
                    <span className="text-panel-faint">protected.lua</span>
                </div>
                <span className="mono hidden text-[11px] text-panel-faint sm:inline">standard</span>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2">
                <div className="hidden border-panel-line p-4 md:block md:border-r">
                    <div className="mb-2 flex items-center gap-2 text-[10px] tracking-[0.1em] text-panel-faint uppercase">
                        <svg width="10" height="10" viewBox="0 0 12 12" aria-hidden="true">
                            <path d="M2 1h5l3 3v7H2z" fill="none" stroke="currentColor" strokeWidth="1" />
                        </svg>
                        source
                    </div>
                    <div className="code">
                        {source.map((line, index) => (
                            <div key={index} className="flex gap-3 whitespace-pre-wrap break-words">
                                <span className="w-3 shrink-0 text-right text-panel-faint select-none">
                                    {index + 1}
                                </span>
                                <span className="min-w-0">
                                    {line[0] ? <span className="text-panel-accent">{line[0]}</span> : null}
                                    <span className="text-panel-ink">{line[1]}</span>
                                </span>
                            </div>
                        ))}
                    </div>
                </div>

                <div className="p-4">
                    <div className="mb-2 flex items-center justify-between text-[10px] tracking-[0.1em] text-panel-faint uppercase">
                        <span className="flex items-center gap-2">
                            <svg width="10" height="10" viewBox="0 0 12 12" aria-hidden="true">
                                <path d="M2 6l3 3 5-6" fill="none" stroke="currentColor" strokeWidth="1.2" />
                            </svg>
                            protected
                        </span>
                        <span className="mono text-[10px] text-panel-accent normal-case">17 layers</span>
                    </div>
                    <div className="code text-panel-muted">
                        {output.map((line, index) => (
                            <div
                                key={index}
                                className={`whitespace-pre-wrap break-words ${
                                    index >= 4 ? 'hidden md:block' : ''
                                }`}
                            >
                                {line}
                                {index === output.length - 1 ? <span className="caret ml-1" /> : null}
                            </div>
                        ))}
                    </div>
                </div>
            </div>

            <div className="flex h-10 items-center justify-between border-t border-panel-line bg-panel-raised px-4 text-[11px]">
                <span className="flex items-center gap-2 text-panel-muted">
                    <span className="h-1.5 w-1.5 rounded-full bg-panel-accent" />
                    Lua 5.1 and Luau
                </span>
                <span className="mono text-panel-faint">1.2 KB → 9.7 KB</span>
            </div>
        </div>
    );
}

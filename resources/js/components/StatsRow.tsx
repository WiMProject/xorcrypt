type Figure = { value: string; label: string };

/**
 * The counter-rolls moment owns these figures: each `.t-stat` holds its final
 * value in the markup and the vendored moment builds the digit strips when the
 * row comes on screen. Without script the figures stand as written.
 */
export function StatsRow({ figures }: { figures: Figure[] }) {
    return (
        <div className="grid gap-6 sm:grid-cols-3" data-moment="counter-rolls">
            {figures.map((f) => (
                <div key={f.label}>
                    <p className="t-stat">{f.value}</p>
                    <p className="mt-2 text-[13px] leading-snug text-muted">{f.label}</p>
                </div>
            ))}
        </div>
    );
}

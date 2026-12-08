import { Link } from '@inertiajs/react';

/**
 * The XoRCrypt mark: two crossed bars cut by a plus-shaped channel, with an O
 * knocked from the upper-left arm and an R from the lower-right. One colour,
 * so it inherits whatever it sits on.
 */
export function Mark({ size = 26, className = '' }: { size?: number; className?: string }) {
    return (
        <svg
            width={size}
            height={size}
            viewBox="0 0 200 200"
            role="img"
            aria-label="XoRCrypt"
            className={`mark ${className}`.trim()}
        >
            <defs>
                <mask id="xrc-knockout" maskUnits="userSpaceOnUse" x="0" y="0" width="200" height="200">
                    <rect width="200" height="200" fill="#fff" />
                    <rect x="0" y="88" width="200" height="24" fill="#000" />
                    <rect x="88" y="0" width="24" height="200" fill="#000" />
                    <path
                        fillRule="evenodd"
                        fill="#000"
                        d="M55 31a24 24 0 1 0 .1 0Zm0 12a12 12 0 1 1-.1 0Z"
                    />
                    <path
                        fillRule="evenodd"
                        fill="#000"
                        d="M130 128h15c7 0 11.6 3.9 11.6 9.4 0 3.9-2.1 6.9-5.8 8.3l9.2 12.3h-8.7l-7.8-11.3h-4.8V158H130Zm8.2 5.8v7.5h5.4c2.7 0 4.4-1.4 4.4-3.8s-1.7-3.7-4.4-3.7Z"
                    />
                </mask>
            </defs>
            <g mask="url(#xrc-knockout)">
                <rect x="-60" y="67" width="320" height="66" fill="currentColor" transform="rotate(45 100 100)" />
                <rect x="-60" y="67" width="320" height="66" fill="currentColor" transform="rotate(-45 100 100)" />
            </g>
        </svg>
    );
}

export function Logo({ href = '/' }: { href?: string }) {
    return (
        <Link href={href} className="flex items-center gap-2.5 no-underline" aria-label="XoRCrypt home">
            <Mark size={26} />
            <span className="text-[17px] font-medium tracking-[-0.03em] text-ink">XoRCrypt</span>
        </Link>
    );
}

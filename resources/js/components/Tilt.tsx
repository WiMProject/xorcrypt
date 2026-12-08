import { useRef, type PointerEvent, type ReactNode } from 'react';

type Props = {
    children: ReactNode;
    className?: string;
    max?: number;
};

/**
 * A shallow pointer-driven tilt. The transform is written straight to the
 * element so React never re-renders while the pointer moves.
 */
export function Tilt({ children, className, max = 4 }: Props) {
    const ref = useRef<HTMLDivElement>(null);

    function move(event: PointerEvent<HTMLDivElement>) {
        const el = ref.current;
        if (!el || event.pointerType === 'touch') {
            return;
        }
        if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            return;
        }

        const rect = el.getBoundingClientRect();
        const px = (event.clientX - rect.left) / rect.width - 0.5;
        const py = (event.clientY - rect.top) / rect.height - 0.5;

        el.style.transform = `perspective(1500px) rotateY(${(px * max).toFixed(2)}deg) rotateX(${(
            -py * max
        ).toFixed(2)}deg)`;
    }

    function reset() {
        const el = ref.current;
        if (el) {
            el.style.transform = '';
        }
    }

    return (
        <div ref={ref} className={className} onPointerMove={move} onPointerLeave={reset} style={{ transformStyle: 'preserve-3d' }}>
            {children}
        </div>
    );
}

import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#b8350a',
    },
});

/**
 * Brings the kit's moment loader in from `public/moments/` the first time a page
 * carrying a `[data-moment]` host lands. Inertia renders after this module runs,
 * so the host is watched for rather than assumed.
 */
function loadMoments(): void {
    if (document.documentElement.dataset.momentsStarted) {
        return;
    }

    if (!document.querySelector('[data-moment]')) {
        return;
    }

    document.documentElement.dataset.momentsStarted = '1';

    const tag = document.createElement('script');
    tag.type = 'module';
    tag.src = '/moments/moments.js';
    document.head.append(tag);
}

function watchMoments(): void {
    loadMoments();

    if (document.documentElement.dataset.momentsStarted) {
        return;
    }

    const observer = new MutationObserver(() => {
        loadMoments();

        if (document.documentElement.dataset.momentsStarted) {
            observer.disconnect();
        }
    });

    observer.observe(document.getElementById('app') ?? document.body, {
        childList: true,
        subtree: true,
    });

    let ticks = 0;

    const poll = window.setInterval(() => {
        loadMoments();

        if (document.documentElement.dataset.momentsStarted || ticks++ > 40) {
            window.clearInterval(poll);
            observer.disconnect();
        }
    }, 100);
}

function startMotion(): void {
    document.documentElement.classList.add('m-enter');
    window.setTimeout(() => document.documentElement.classList.add('m-enter-done'), 700);

    watchMoments();
}

if (typeof document !== 'undefined') {
    startMotion();
}

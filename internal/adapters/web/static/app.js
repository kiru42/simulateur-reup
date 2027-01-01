// The few behaviours htmx doesn't cover. Keep it small: prefer an hx-*
// attribute and a fragment rendered by the server.
(() => {
    'use strict';

    // Toasts: the flash message of a page, and the text of htmx errors.
    let timer;
    function toast(message) {
        const el = document.getElementById('toast');
        if (!el || !message) {
            return;
        }
        el.textContent = message;
        el.classList.add('opacity-100');
        clearTimeout(timer);
        timer = setTimeout(() => el.classList.remove('opacity-100'), 4500);
    }
    function showFlash() {
        const el = document.getElementById('toast');
        if (el?.dataset.flash) {
            toast(el.dataset.flash);
            el.dataset.flash = '';
        }
    }
    document.addEventListener('DOMContentLoaded', showFlash);
    document.addEventListener('htmx:afterSettle', showFlash);
    document.addEventListener('htmx:responseError', (event) => {
        toast(event.detail.xhr.responseText || 'Une erreur est survenue.');
    });
    document.addEventListener('htmx:sendError', () => toast('Le serveur ne répond pas. Vérifiez votre connexion.'));

    // Charts: the figures of the year under the pointer. The text is the
    // band's data-tip; the year table has the same figures for everyone else.
    const tip = document.createElement('div');
    tip.className =
        'pointer-events-none fixed top-0 left-0 z-40 rounded-lg bg-slate-900 px-3 py-2 text-xs leading-relaxed whitespace-pre-line text-white tabular-nums shadow-lg';
    tip.hidden = true;
    document.addEventListener('pointermove', (event) => {
        const text = event.target.dataset?.tip;
        tip.hidden = !text;
        if (!text) {
            return;
        }
        tip.textContent = text;
        document.body.append(tip); // a boosted page change removes it
        const gap = 14;
        const beside = event.clientX + gap;
        const fits = beside + tip.offsetWidth < window.innerWidth;
        const x = fits ? beside : Math.max(0, event.clientX - gap - tip.offsetWidth);
        const y = Math.min(event.clientY + gap, window.innerHeight - tip.offsetHeight);
        tip.style.transform = `translate(${x}px, ${y}px)`;
    });
    // The chart may go while the pointer stays still.
    document.addEventListener('htmx:beforeSwap', () => (tip.hidden = true));
})();

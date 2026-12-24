// Redimensionador interativo do painel lateral do Córtex (arrastar + persistência em localStorage)
(function () {
  const STORAGE_KEY = 'jambu_cortex_sidebar_w';
  const MIN_W = 250;
  const MAX_W = 640;
  const DEFAULT_W = 370;

  function applyWidth(wrapper, px) {
    const clamped = Math.max(MIN_W, Math.min(MAX_W, Math.round(px)));
    wrapper.style.setProperty('--cortex-sidebar-w', `${clamped}px`);
    return clamped;
  }

  document.addEventListener('DOMContentLoaded', () => {
    const wrapper = document.getElementById('graph-cockpit-wrapper');
    const handle = document.getElementById('cortex-resizer');
    if (!wrapper || !handle) return;

    const saved = parseInt(localStorage.getItem(STORAGE_KEY) || '', 10);
    if (!Number.isNaN(saved) && saved >= MIN_W && saved <= MAX_W) {
      applyWidth(wrapper, saved);
    }

    let dragging = false;

    const onMove = (ev) => {
      if (!dragging) return;
      const clientX = ev.touches && ev.touches[0] ? ev.touches[0].clientX : ev.clientX;
      const rect = wrapper.getBoundingClientRect();
      const newW = applyWidth(wrapper, clientX - rect.left);
      localStorage.setItem(STORAGE_KEY, String(newW));
      window.dispatchEvent(new Event('resize'));
    };

    const onUp = () => {
      if (!dragging) return;
      dragging = false;
      document.body.style.cursor = '';
      document.body.style.userSelect = '';
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseup', onUp);
      window.removeEventListener('touchmove', onMove);
      window.removeEventListener('touchend', onUp);
      window.dispatchEvent(new Event('resize'));
    };

    const onDown = (ev) => {
      ev.preventDefault();
      dragging = true;
      document.body.style.cursor = 'col-resize';
      document.body.style.userSelect = 'none';
      window.addEventListener('mousemove', onMove);
      window.addEventListener('mouseup', onUp);
      window.addEventListener('touchmove', onMove, { passive: false });
      window.addEventListener('touchend', onUp);
    };

    handle.addEventListener('mousedown', onDown);
    handle.addEventListener('touchstart', onDown, { passive: false });
    handle.addEventListener('dblclick', () => {
      applyWidth(wrapper, DEFAULT_W);
      localStorage.setItem(STORAGE_KEY, String(DEFAULT_W));
      window.dispatchEvent(new Event('resize'));
    });
  });
})();

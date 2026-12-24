// Módulo de Fila de Conflitos Bi-Temporais (ADR 0011 / ADR 0012)
(function () {
  let cachedConflicts = [];

  async function refreshConflictsBadge() {
    const btn = document.getElementById('btn-facts-conflicts');
    const countEl = document.getElementById('facts-conflicts-count');
    if (!btn || !countEl) return;

    try {
      const res = await fetch('/api/facts/conflicts', { credentials: 'same-origin' });
      if (!res.ok) {
        btn.classList.add('hidden');
        return;
      }
      const data = await res.json();
      cachedConflicts = Array.isArray(data.conflicts) ? data.conflicts : [];
      countEl.textContent = String(cachedConflicts.length);
      btn.classList.remove('hidden');
      if (cachedConflicts.length > 0) {
        btn.classList.add('border-amber-500/60', 'text-amber-300');
      } else {
        btn.classList.remove('border-amber-500/60', 'text-amber-300');
      }
    } catch (_) {
      btn.classList.add('hidden');
    }
  }

  function renderConflictsModal() {
    const body = document.getElementById('facts-conflicts-body');
    if (!body) return;
    if (cachedConflicts.length === 0) {
      body.innerHTML = '<div class="text-xs font-mono text-slate-400 p-4 text-center">Nenhum conflito pendente na fila de revisão humana.</div>';
      return;
    }
    body.innerHTML = cachedConflicts.map(item => {
      const c = item.candidate || {};
      const a = item.active || {};
      return `
        <div class="p-3 rounded-xl bg-slate-950/80 border border-slate-800 space-y-2">
          <div class="flex items-center justify-between text-xs font-mono">
            <span class="text-amber-300 font-bold">${escapeHtml(c.id || '')} • ${escapeHtml(c.subject || '')}.${escapeHtml(c.predicate || '')}</span>
            <span class="text-slate-400">${escapeHtml(c.source_agent || '')}</span>
          </div>
          <div class="text-[11px] font-mono space-y-1">
            <div class="text-emerald-300">Ativo (${escapeHtml(a.id || '')}): <span class="text-slate-200">${escapeHtml(a.object || '')}</span></div>
            <div class="text-amber-200">Candidato (${escapeHtml(c.valid_from || '')}): <span class="text-slate-100">${escapeHtml(c.object || '')}</span></div>
            ${c.evidence ? `<div class="text-slate-400">Evidência: ${escapeHtml(c.evidence)}</div>` : ''}
          </div>
          <div class="flex gap-2 pt-1">
            <button onclick="resolveFactConflict('${escapeHtml(c.id || '')}','aprovar')" class="flex-1 py-1.5 px-2 rounded-lg bg-emerald-500/20 hover:bg-emerald-500/30 border border-emerald-500/40 text-emerald-300 text-[11px] font-mono font-bold cursor-pointer">Aprovar</button>
            <button onclick="resolveFactConflict('${escapeHtml(c.id || '')}','rejeitar')" class="flex-1 py-1.5 px-2 rounded-lg bg-rose-500/20 hover:bg-rose-500/30 border border-rose-500/40 text-rose-300 text-[11px] font-mono font-bold cursor-pointer">Rejeitar</button>
          </div>
        </div>
      `;
    }).join('');
  }

  function escapeHtml(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  window.openConflictsModal = async function () {
    const modal = document.getElementById('facts-conflicts-modal');
    if (!modal) return;
    await refreshConflictsBadge();
    renderConflictsModal();
    modal.classList.remove('hidden');
  };

  window.closeConflictsModal = function () {
    const modal = document.getElementById('facts-conflicts-modal');
    if (modal) modal.classList.add('hidden');
  };

  window.resolveFactConflict = async function (id, action) {
    try {
      const res = await fetch('/api/facts/resolve', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id, action, resolved_by: 'console' }),
      });
      if (!res.ok) return;
      await refreshConflictsBadge();
      renderConflictsModal();
      if (typeof window.fetchAndRenderGraph === 'function') {
        window.fetchAndRenderGraph();
      }
    } catch (_) {}
  };

  document.addEventListener('DOMContentLoaded', () => {
    refreshConflictsBadge();
    setInterval(refreshConflictsBadge, 30000);
  });
})();

    document.addEventListener('DOMContentLoaded', () => {
      // Impede rolagem automática para o fundo da tela no refresh
      if ('scrollRestoration' in history) {
        history.scrollRestoration = 'manual';
      }
      window.scrollTo({ top: 0, left: 0, behavior: 'instant' });

      // Inicializar escala de fonte persistida (A-, A, A+)
      const savedFontScale = localStorage.getItem('nexus_font_scale') || 'md';
      setFontScale(savedFontScale);

      // Limpeza estrita contra restauração indevida de formulários/autofill pelo navegador
      const gs = document.getElementById('graph-search');
      if (gs) gs.value = '';
      const ks = document.getElementById('kanban-search');
      if (ks) ks.value = '';
      setTimeout(() => {
        const gsLater = document.getElementById('graph-search');
        if (gsLater && (!graphSearchTerm || gsLater.value.includes('•') || gsLater.value.includes('+') || /\d{5,}/.test(gsLater.value))) {
          gsLater.value = '';
          graphSearchTerm = '';
        }
        if (typeof sanitizeSearchInput === 'function') sanitizeSearchInput();
      }, 200);
      setTimeout(() => {
        if (typeof sanitizeSearchInput === 'function') sanitizeSearchInput();
      }, 700);

      // Checar status de autenticação antes de carregar dados protegidos
      checkAuthStatus().then(() => {
        if (window.nexusPrivateMode && !window.nexusIsAuthenticated) {
          return;
        }
        const loaders = [
          fetchStatus(),
          fetchADRs(),
          fetchLessons(),
          fetchGraphStats()
        ];
        if (window.nexusIsAuthenticated) {
          loaders.push(fetchTasks());
          checkConsoleUpdates();
        }
        Promise.all(loaders).then(() => {
          if (window.lucide) lucide.createIcons();
        });
      });

      async function checkConsoleUpdates() {
        try {
          const token = typeof getNexusAuthToken === 'function' ? getNexusAuthToken() : '';
          const res = await fetch('/api/updater/status', {
            headers: token ? { 'Authorization': 'Bearer ' + token } : {}
          });
          if (!res.ok) return;
          const data = await res.json();
          const badge = document.getElementById('jambu-console-version-badge');
          if (badge && data.current_version) {
            badge.textContent = `${data.current_version} Go`;
          }
          const btn = document.getElementById('btn-console-update');
          const lbl = document.getElementById('btn-console-update-label');
          if (btn && lbl && data.ok && data.update_available && data.latest_version) {
            lbl.textContent = `Atualizar ${data.latest_version}`;
            btn.classList.remove('hidden');
            if (window.lucide) lucide.createIcons();
          }
        } catch (_) {}
      }
      window.checkConsoleUpdates = checkConsoleUpdates;

      async function applyConsoleUpdate(btn) {
        if (!btn || btn.disabled) return;
        const lbl = document.getElementById('btn-console-update-label');
        btn.disabled = true;
        btn.classList.remove('animate-pulse');
        if (lbl) lbl.textContent = 'Baixando...';
        try {
          const token = typeof getNexusAuthToken === 'function' ? getNexusAuthToken() : '';
          const res = await fetch('/api/updater/apply', {
            method: 'POST',
            headers: token ? { 'Authorization': 'Bearer ' + token } : {}
          });
          const data = await res.json();
          if (res.ok && data.ok) {
            if (lbl) lbl.textContent = 'Reiniciando...';
            if (typeof showToast === 'function') showToast(data.message || 'Atualizado! Reiniciando console...');
            setTimeout(() => window.location.reload(), 3200);
          } else {
            btn.disabled = false;
            if (lbl) lbl.textContent = 'Tentar novamente';
            if (typeof showToast === 'function') showToast(data.error || 'Erro ao aplicar atualização.', 'error');
          }
        } catch (err) {
          btn.disabled = false;
          if (lbl) lbl.textContent = 'Tentar novamente';
          if (typeof showToast === 'function') showToast('Falha de conexão na atualização.', 'error');
        }
      }
      window.applyConsoleUpdate = applyConsoleUpdate;

      initTheme();
      renderFullServices();
      renderMCPTools();

      // Navegação Inicial Inteligente por Hash da URL (abre direto na Tela Inicial do Jambu Core)
      const initialHash = window.location.hash.toLowerCase();
      if (initialHash.startsWith('#agente-')) {
        const key = initialHash.replace('#agente-', '');
        if (agentProfiles && agentProfiles[key]) {
          openAgentPage(key, false);
        } else {
          switchTab('tab-home', false);
        }
      } else if (tabHashToId[initialHash]) {
        switchTab(tabHashToId[initialHash], false);
      } else {
        if (!window.location.hash) {
          history.replaceState({ tab: 'tab-home', type: 'tab' }, '', '#home');
        }
        switchTab('tab-home', false);
      }

      setInterval(() => {
        if (window.nexusPrivateMode && !window.nexusIsAuthenticated) return;
        fetchStatus();
      }, 2500); // Polling em tempo real a cada 2.5s
    });

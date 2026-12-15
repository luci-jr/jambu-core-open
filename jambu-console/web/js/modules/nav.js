    // =========================================================================
    // NAVEGAÇÃO UNIFICADA EM 5 PILARES — JAMBU CORE CONSOLE
    // Pilares: Córtex | Kanban | Vault | Estúdio | Operações (Terminal/WhatsApp)
    // =========================================================================

    const tabToPillar = {
      'tab-telemetry': 'cortex',
      'tab-squad':     'cortex',
      'tab-services':  'cortex',
      'tab-tools':     'cortex',
      'tab-map':       'cortex',
      'tab-tasks':     'kanban',
      'tab-vault':     'vault',
      'tab-adrs':      'vault',
      'tab-lessons':   'vault',
      'tab-conteudo':  'estudio',
      'tab-sites':     'estudio',
      'tab-terminal':  'ops',
      'tab-whatsapp':  'ops'
    };

    // Shim retrocompatível caso algum botão antigo ainda chame filterNavCategory
    function filterNavCategory(cat, autoSwitch = true) {
      if (!autoSwitch) return;
      const map = {
        core:  'tab-telemetry',
        media: 'tab-conteudo',
        ops:   'tab-terminal',
        gov:   'tab-tasks'
      };
      switchTab(map[cat] || 'tab-telemetry');
    }
    window.filterNavCategory = filterNavCategory;

    // Mapeamento Hash <-> Tab ID para Histórico do Navegador e Deep Linking
    const tabHashToId = {
      '#home':         'tab-home',
      '#inicio':       'tab-home',
      '#cortex':       'tab-telemetry',
      '#telemetria':   'tab-telemetry',
      '#mapa':         'tab-telemetry',
      '#servicos':     'tab-telemetry',
      '#memoria':      'tab-vault',
      '#vault':        'tab-vault',
      '#operacoes':    'tab-terminal',
      '#terminal':     'tab-terminal',
      '#whatsapp':     'tab-whatsapp',
      '#estudio':      'tab-conteudo',
      '#conteudo':     'tab-conteudo',
      '#sites':        'tab-sites',
      '#projetos':     'tab-sites',
      '#web':          'tab-sites',
      '#squad':        'tab-squad',
      '#especialistas':'tab-squad',
      '#infra':        'tab-services',
      '#swarm':        'tab-services',
      '#ferramentas':  'tab-tools',
      '#mcp':          'tab-tools',
      '#tarefas':      'tab-tasks',
      '#tasks':        'tab-tasks',
      '#kanban':       'tab-tasks',
      '#todo':         'tab-tasks',
      '#adrs':         'tab-adrs',
      '#licoes':       'tab-lessons'
    };

    const tabIdToHash = {
      'tab-home':      '#home',
      'tab-telemetry': '#cortex',
      'tab-tasks':     '#kanban',
      'tab-vault':     '#vault',
      'tab-conteudo':  '#estudio',
      'tab-sites':     '#sites',
      'tab-terminal':  '#terminal',
      'tab-whatsapp':  '#whatsapp',
      'tab-squad':     '#squad',
      'tab-services':  '#infra',
      'tab-tools':     '#mcp',
      'tab-adrs':      '#adrs',
      'tab-lessons':   '#licoes'
    };

    function applySubBtnStyle(el, active) {
      if (!el) return;
      el.classList.toggle('subnav-active', !!active);
      if (active) {
        el.classList.add('border-[#E0684B]', 'bg-[#E0684B]/20', 'text-[#ffe394]');
        el.classList.remove('border-[#3a3027]', 'bg-[#1a1714]', 'text-[#f3ebd8]');
      } else {
        el.classList.remove('border-[#E0684B]', 'bg-[#E0684B]/20', 'text-[#ffe394]');
        el.classList.add('border-[#3a3027]', 'bg-[#1a1714]', 'text-[#f3ebd8]');
      }
    }

    function syncOpsSubnav(tabId) {
      const cbar = document.getElementById('cortex-subnav-bar');
      if (cbar) {
        const isCortex = tabId === 'tab-telemetry' || tabId === 'tab-squad' || tabId === 'tab-services' || tabId === 'tab-tools';
        cbar.classList.toggle('hidden', !isCortex);
        applySubBtnStyle(document.getElementById('btn-sub-telemetry'), tabId === 'tab-telemetry');
        applySubBtnStyle(document.getElementById('btn-sub-squad'), tabId === 'tab-squad');
        applySubBtnStyle(document.getElementById('btn-sub-services'), tabId === 'tab-services');
        applySubBtnStyle(document.getElementById('btn-sub-tools'), tabId === 'tab-tools');
      }

      const bar = document.getElementById('ops-subnav-bar');
      if (bar) {
        bar.classList.toggle('hidden', tabId !== 'tab-terminal' && tabId !== 'tab-whatsapp');
        applySubBtnStyle(document.getElementById('btn-sub-terminal'), tabId === 'tab-terminal');
        applySubBtnStyle(document.getElementById('btn-sub-whatsapp'), tabId === 'tab-whatsapp');
      }

      const vbar = document.getElementById('vault-subnav-bar');
      if (vbar) {
        const isVault = tabId === 'tab-vault' || tabId === 'tab-adrs' || tabId === 'tab-lessons';
        vbar.classList.toggle('hidden', !isVault);
        applySubBtnStyle(document.getElementById('btn-sub-vault'), tabId === 'tab-vault');
        applySubBtnStyle(document.getElementById('btn-sub-adrs'), tabId === 'tab-adrs');
        applySubBtnStyle(document.getElementById('btn-sub-lessons'), tabId === 'tab-lessons');
      }

      const ebar = document.getElementById('estudio-subnav-bar');
      if (ebar) {
        const isEstudio = tabId === 'tab-conteudo' || tabId === 'tab-sites';
        ebar.classList.toggle('hidden', !isEstudio);
        applySubBtnStyle(document.getElementById('btn-sub-conteudo'), tabId === 'tab-conteudo');
        applySubBtnStyle(document.getElementById('btn-sub-sites'), tabId === 'tab-sites');
      }
    }

    function switchTab(tabId, pushHistory = true) {
      if (!tabId || tabId === 'tab-map') tabId = 'tab-telemetry';

      const agentPage = document.getElementById('agent-detail-page');
      if (agentPage) agentPage.classList.add('hidden');
      const navTabs = document.getElementById('nav-tabs-wrapper');
      if (navTabs) navTabs.classList.remove('hidden');
      const tabsContainer = document.getElementById('tabs-container');
      if (tabsContainer) tabsContainer.classList.remove('hidden');

      // Ocultar todas as seções de abas
      document.querySelectorAll('#tabs-container > section').forEach(el => el.classList.add('hidden'));

      const target = document.getElementById(tabId);
      if (target) target.classList.remove('hidden');

      // Destacar o pilar ativo na barra única (nenhum destaque na tela inicial tab-home)
      const activePillar = tabId === 'tab-home' ? '' : (tabToPillar[tabId] || 'cortex');
      document.querySelectorAll('#nav-pillars-bar .pillar-btn').forEach(b => {
        b.classList.toggle('active', Boolean(activePillar) && b.id === 'btn-pillar-' + activePillar);
      });

      syncOpsSubnav(tabId);

      // Atualizar Histórico do Navegador (pushState)
      const hash = tabIdToHash[tabId] || ('#' + tabId.replace('tab-', ''));
      if (pushHistory && window.location.hash !== hash) {
        history.pushState({ tab: tabId, type: 'tab' }, '', hash);
      }

      if (tabId === 'tab-telemetry') {
        if (typeof renderTelemetryTab === 'function') renderTelemetryTab();
        const searchInput = document.getElementById('graph-search');
        if (searchInput && (!graphSearchTerm || searchInput.value.includes('•') || searchInput.value.includes('55'))) {
          searchInput.value = '';
          graphSearchTerm = '';
        }
        setTimeout(() => {
          if (typeof initOrResumeGraph === 'function') initOrResumeGraph();
        }, 50);
      }
      if ((tabId === 'tab-squad' || tabId === 'tab-services') && typeof renderFullServices === 'function') renderFullServices();
      if (tabId === 'tab-vault' && typeof loadVaultTab === 'function') loadVaultTab();
      if (tabId === 'tab-terminal' && typeof initOrFocusTerminal === 'function') initOrFocusTerminal();
      if (tabId === 'tab-whatsapp' && typeof loadWhatsAppTab === 'function') loadWhatsAppTab();
      if (tabId === 'tab-conteudo' && typeof loadConteudoTab === 'function') loadConteudoTab();
      if (tabId === 'tab-sites' && typeof loadSitesTab === 'function') loadSitesTab();
      if (tabId === 'tab-tools' && typeof renderMCPTools === 'function') renderMCPTools();
      if (tabId === 'tab-tasks') {
        if (typeof sanitizeSearchInput === 'function') sanitizeSearchInput();
        if (typeof fetchTasks === 'function') fetchTasks();
      }
      if (tabId === 'tab-adrs' && typeof fetchADRs === 'function') fetchADRs();
      if (tabId === 'tab-lessons' && typeof fetchLessons === 'function') fetchLessons();

      if (window.lucide) lucide.createIcons();
    }
    window.switchTab = switchTab;

    // Interceptador do Botão Voltar do Mouse & Navegador (Navegação SPA)
    window.addEventListener('popstate', (event) => {
      const hash = window.location.hash.toLowerCase();
      if (hash.startsWith('#agente-')) {
        const key = hash.replace('#agente-', '');
        if (agentProfiles && agentProfiles[key]) {
          openAgentPage(key, false);
          return;
        }
      }

      const agentPage = document.getElementById('agent-detail-page');
      if (agentPage && !agentPage.classList.contains('hidden')) {
        agentPage.classList.add('hidden');
        const navTabs = document.getElementById('nav-tabs-wrapper');
        if (navTabs) navTabs.classList.remove('hidden');
        const tabsContainer = document.getElementById('tabs-container');
        if (tabsContainer) tabsContainer.classList.remove('hidden');
      }

      const targetTab = tabHashToId[hash] || (event.state && event.state.tab) || 'tab-telemetry';
      switchTab(targetTab, false);
    });

    // Terminal Web PTY Management (Lucy Shell Interativo & Persistente 24/7)
    let termInstance = null;
    let fitAddonInstance = null;
    let termSocket = null;
    let termHeartbeatInterval = null;
    let termReconnectTimer = null;
    let termReconnectAttempts = 0;
    let currentTerminalTarget = 'local'; // 'cloud' | 'local' | 'none'
    let isLucyActive = false;
    let isClaudeActive = false;
    let isOpenCodeActive = false;
    let isAgentPcOnline = false;
    let serverTerminalTitle = 'Terminal Web - Terminal Linux (Ubuntu)';

    function detectClientTerminalTitle() {
      if (serverTerminalTitle && serverTerminalTitle.includes('Terminal Web -')) {
        return serverTerminalTitle;
      }
      const ua = (navigator.userAgent || '').toLowerCase();
      const platform = ((navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || '').toLowerCase();

      if (platform.includes('win') || ua.includes('windows')) {
        return 'Terminal Web - PowerShell (Windows)';
      }
      if (platform.includes('mac') || ua.includes('macintosh') || ua.includes('darwin')) {
        return 'Terminal Web - Terminal macOS';
      }
      if (platform.includes('linux') || ua.includes('linux')) {
        if (ua.includes('ubuntu')) return 'Terminal Web - Terminal Linux (Ubuntu)';
        if (ua.includes('debian')) return 'Terminal Web - Terminal Linux (Debian)';
        if (ua.includes('fedora')) return 'Terminal Web - Terminal Linux (Fedora)';
        if (ua.includes('arch')) return 'Terminal Web - Terminal Linux (Arch)';
        if (ua.includes('alpine')) return 'Terminal Web - Terminal Linux (Alpine)';
        return 'Terminal Web - Terminal Linux (Ubuntu)';
      }
      return 'Terminal Web - Terminal Linux (Ubuntu)';
    }

    function updateTerminalDynamicTitle() {
      const termTitle = document.getElementById('term-main-title');
      if (!termTitle) return;
      termTitle.textContent = serverTerminalTitle || detectClientTerminalTitle();
    }
    window.updateTerminalDynamicTitle = updateTerminalDynamicTitle;

    function updateTerminalControlsUI() {
      updateTerminalDynamicTitle();
      const btnCloud = document.getElementById('btn-term-node-cloud');
      const dotCloud = document.getElementById('term-cloud-dot');
      const btnLocal = document.getElementById('btn-term-node-local');
      const dotLocal = document.getElementById('term-local-dot');
      const btnLucy = document.getElementById('btn-term-lucy');
      const dotLucy = document.getElementById('term-lucy-dot');
      const btnClaude = document.getElementById('btn-term-claude');
      const dotClaude = document.getElementById('term-claude-dot');
      const btnOpenCode = document.getElementById('btn-term-opencode');
      const dotOpenCode = document.getElementById('term-opencode-dot');
      const desc = document.getElementById('term-session-desc');
      const badge = document.getElementById('terminal-badge');

      // Classes estritas: Cinza quando desligado, Outline Verde quando em uso (com ponto verde pulsante)
      const CLASS_OFF_NODE = 'px-2.5 sm:px-3 py-1 rounded-lg font-medium transition flex items-center gap-1.5 text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white cursor-pointer';
      const CLASS_ON_NODE = 'px-2.5 sm:px-3 py-1 rounded-lg font-medium transition flex items-center gap-1.5 border border-emerald-500/60 bg-emerald-500/10 text-emerald-400 hover:bg-emerald-500/20 shadow-xs cursor-pointer';

      const CLASS_OFF_SVC = 'px-3 py-1.5 text-xs font-medium rounded-lg border border-slate-300 dark:border-slate-700 bg-slate-100/50 dark:bg-slate-800/40 text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white transition flex items-center gap-1.5 cursor-pointer';
      const CLASS_ON_SVC = 'px-3 py-1.5 text-xs font-medium rounded-lg border border-emerald-500/60 bg-emerald-500/10 text-emerald-400 hover:bg-emerald-500/20 shadow-xs transition flex items-center gap-1.5 cursor-pointer';

      const DOT_OFF = 'w-2 h-2 rounded-full bg-slate-400 dark:bg-slate-600';
      const DOT_ON = 'w-2 h-2 rounded-full bg-emerald-300 shadow-[0_0_8px_rgba(52,211,153,0.9)] animate-pulse';

      const isLocalDev = document.body.classList.contains('local-dev-mode');

      // ☁️ Botão Nó Cloud (Nuvem AWS oculto pois o Jambu opera localmente)
      if (btnCloud) {
        btnCloud.style.display = 'none';
        btnCloud.classList.add('hidden');
      }

      // 💻 Botão Nó Local
      if (btnLocal && dotLocal) {
        if (currentTerminalTarget === 'local') {
          btnLocal.className = CLASS_ON_NODE;
          dotLocal.className = DOT_ON;
          dotLocal.title = 'Shell PC Local Ligado e Ativo';
        } else {
          btnLocal.className = CLASS_OFF_NODE;
          dotLocal.className = DOT_OFF;
          dotLocal.title = 'Terminal Local Desligado (Clique para Ligar)';
        }
      }

      // ☸️ Botão Swarm
      const btnSwarm = document.getElementById('btn-term-swarm');
      if (btnSwarm) {
        btnSwarm.style.display = '';
        btnSwarm.classList.remove('hidden');
      }

      // 🧠 Botão Agente Lucy
      if (btnLucy && dotLucy) {
        if (isLucyActive) {
          btnLucy.className = CLASS_ON_SVC;
          dotLucy.className = DOT_ON;
          dotLucy.title = 'Lucy Ativo no Terminal (Clique para Desligar)';
        } else {
          btnLucy.className = CLASS_OFF_SVC;
          dotLucy.className = DOT_OFF;
          dotLucy.title = 'Lucy Desligado (Clique para Iniciar)';
        }
      }

      // >_ Botão Claude Code
      if (btnClaude && dotClaude) {
        if (isClaudeActive) {
          btnClaude.className = CLASS_ON_SVC;
          dotClaude.className = DOT_ON;
          dotClaude.title = 'Claude Code Ativo no Terminal (Clique para Desligar)';
        } else {
          btnClaude.className = CLASS_OFF_SVC;
          dotClaude.className = DOT_OFF;
          dotClaude.title = 'Claude Code Desligado (Clique para Iniciar)';
        }
      }

      // </> Botão OpenCode
      if (btnOpenCode && dotOpenCode) {
        if (isOpenCodeActive) {
          btnOpenCode.className = CLASS_ON_SVC;
          dotOpenCode.className = DOT_ON;
          dotOpenCode.title = 'OpenCode Ativo no Terminal (Clique para Desligar)';
        } else {
          btnOpenCode.className = CLASS_OFF_SVC;
          dotOpenCode.className = DOT_OFF;
          dotOpenCode.title = 'OpenCode Desligado (Clique para Iniciar)';
        }
      }

      // Descrição & Badge
      if (desc) {
        if (isLocalDev) {
          desc.textContent = 'Sessão interativa conectada ao terminal local da sua máquina (Ubuntu Desktop)';
        } else if (currentTerminalTarget === 'cloud') {
          desc.textContent = 'Sessão interativa conectada ao ambiente Linux na Nuvem AWS';
        } else if (currentTerminalTarget === 'local') {
          desc.textContent = 'Sessão interativa conectada ao seu PC Local (Ubuntu) via túnel seguro';
        } else {
          desc.textContent = 'Terminal em Standby · Nenhum nó ativo (clique em Terminal Local para iniciar)';
        }
      }

      if (badge) {
        if (currentTerminalTarget === 'none') {
          badge.innerHTML = '<span class="w-2 h-2 rounded-full bg-slate-400 dark:bg-slate-600 shadow-xs" title="Terminal em Espera"></span>';
          badge.className = 'flex items-center shrink-0';
        } else {
          badge.innerHTML = '<span class="w-2 h-2 rounded-full bg-emerald-600/75 dark:bg-emerald-500/75 shadow-xs" title="Terminal Ativo"></span>';
          badge.className = 'flex items-center shrink-0';
        }
      }
    }

    function renderTerminalStandby() {
      if (!termInstance) return;
      termInstance.clear();
      const isLocalDev = document.body.classList.contains('local-dev-mode');
      termInstance.writeln('\r\n\x1b[38;2;14;165;233m  ╭────────────────────────────────────────────────────────────────────────╮\x1b[0m');
      termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m  \x1b[1;37m⚛️ JAMBU TERMINAL · SHELL EM ESPERA (STANDBY)\x1b[0m                         \x1b[38;2;14;165;233m│\x1b[0m');
      termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m                                                                        \x1b[38;2;14;165;233m│\x1b[0m');
      if (isLocalDev) {
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m  \x1b[90mTerminal desligado. Clique no botão verde para iniciar a sessão:\x1b[0m       \x1b[38;2;14;165;233m│\x1b[0m');
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m                                                                        \x1b[38;2;14;165;233m│\x1b[0m');
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m  • \x1b[32m[ 💻 Terminal Local ● ]\x1b[0m  Shell nativo da sua máquina (Ubuntu Desktop)\x1b[38;2;14;165;233m│\x1b[0m');
      } else {
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m  \x1b[90mNenhum shell conectado no momento. Ative um dos nós para iniciar:\x1b[0m     \x1b[38;2;14;165;233m│\x1b[0m');
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m                                                                        \x1b[38;2;14;165;233m│\x1b[0m');
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m  • \x1b[32m[ ☁️ Nuvem AWS ● ]\x1b[0m     Shell Linux interativo 24/7 na Nuvem AWS    \x1b[38;2;14;165;233m│\x1b[0m');
        termInstance.writeln('\x1b[38;2;14;165;233m  │\x1b[0m  • \x1b[36m[ 💻 Terminal Local ● ]\x1b[0m  Túnel reverso seguro com seu PC Local (Ubuntu)\x1b[38;2;14;165;233m│\x1b[0m');
      }
      termInstance.writeln('\x1b[38;2;14;165;233m  ╰────────────────────────────────────────────────────────────────────────╯\x1b[0m\r\n');
    }

    function toggleTerminalNode(target) {
      if (currentTerminalTarget === target) {
        // Desliga o nó ativo -> entra em Standby
        currentTerminalTarget = 'none';
        isLucyActive = false;
        isClaudeActive = false;
        isOpenCodeActive = false;
        disconnectTerminalSocket();
        updateTerminalControlsUI();
        renderTerminalStandby();
        showToast(`Terminal ${target === 'cloud' ? 'Nuvem AWS' : 'Local'} desligado.`);
        return;
      }

      // Ligar o nó selecionado
      currentTerminalTarget = target;
      isLucyActive = false;
      isClaudeActive = false;
      isOpenCodeActive = false;
      updateTerminalControlsUI();
      if (termInstance) termInstance.clear();
      termReconnectAttempts = 0;
      connectTerminalSocket();
      showToast(`Terminal ${target === 'cloud' ? 'Nuvem AWS' : 'do PC Local'} ativado! 🟢`);
    }
    window.toggleTerminalNode = toggleTerminalNode;
    window.switchTerminalTarget = toggleTerminalNode; // Compatibilidade retroativa

    function toggleLucyService() {
      if (!isLucyActive) {
        if (currentTerminalTarget === 'none') {
          const target = isAgentPcOnline ? 'local' : 'cloud';
          toggleTerminalNode(target);
          setTimeout(() => {
            sendTerminalCommand('lucy\n');
          }, 600);
        } else {
          sendTerminalCommand('lucy\n');
        }
        isLucyActive = true;
        isClaudeActive = false;
        isOpenCodeActive = false;
        updateTerminalControlsUI();
        showToast('Iniciando Agente Lucy no terminal... 🧠 🟢');
      } else {
        // Envia Ctrl+C para finalizar sem encerrar o shell bash
        sendTerminalCommand('\x03');
        isLucyActive = false;
        updateTerminalControlsUI();
        showToast('Lucy finalizado no terminal.');
      }
    }
    window.toggleLucyService = toggleLucyService;

    function toggleClaudeService() {
      if (!isClaudeActive) {
        if (currentTerminalTarget === 'none') {
          const target = isAgentPcOnline ? 'local' : 'cloud';
          toggleTerminalNode(target);
          setTimeout(() => {
            sendTerminalCommand('claude\n');
          }, 600);
        } else {
          sendTerminalCommand('claude\n');
        }
        isClaudeActive = true;
        isLucyActive = false;
        isOpenCodeActive = false;
        updateTerminalControlsUI();
        showToast('Iniciando Claude Code no terminal... >_ 🟢');
      } else {
        // Envia Ctrl+C para finalizar sem encerrar o shell bash
        sendTerminalCommand('\x03');
        isClaudeActive = false;
        updateTerminalControlsUI();
        showToast('Claude Code finalizado no terminal.');
      }
    }
    window.toggleClaudeService = toggleClaudeService;

    function toggleOpenCodeService() {
      if (!isOpenCodeActive) {
        if (currentTerminalTarget === 'none') {
          const target = isAgentPcOnline ? 'local' : 'cloud';
          toggleTerminalNode(target);
          setTimeout(() => {
            sendTerminalCommand('opencode-lucy\n');
          }, 600);
        } else {
          sendTerminalCommand('opencode-lucy\n');
        }
        isOpenCodeActive = true;
        isLucyActive = false;
        isClaudeActive = false;
        updateTerminalControlsUI();
        showToast('Iniciando OpenCode (Lucy + Nemotron Ultra) no terminal... </> 🟢');
      } else {
        // Envia Ctrl+C duas vezes para encerrar OpenCode sem fechar o shell
        sendTerminalCommand('\x03\x03');
        isOpenCodeActive = false;
        updateTerminalControlsUI();
        showToast('OpenCode finalizado no terminal.');
      }
    }
    window.toggleOpenCodeService = toggleOpenCodeService;

    async function checkTerminalAgentStatus() {
      try {
        const res = await fetch('/api/terminal/status');
        if (res.ok) {
          const data = await res.json();
          isAgentPcOnline = !!data.local;
          updateTerminalControlsUI();
        }
      } catch (e) {}
    }
    window.checkTerminalAgentStatus = checkTerminalAgentStatus;

    function disconnectTerminalSocket() {
      if (termHeartbeatInterval) {
        clearInterval(termHeartbeatInterval);
        termHeartbeatInterval = null;
      }
      if (termReconnectTimer) {
        clearTimeout(termReconnectTimer);
        termReconnectTimer = null;
      }
      if (termSocket) {
        // Remove todos os handlers antes de fechar para blindar contra onclose fantasma
        termSocket.onopen = null;
        termSocket.onmessage = null;
        termSocket.onerror = null;
        termSocket.onclose = null;
        try {
          termSocket.close();
        } catch (e) {}
        termSocket = null;
      }
    }

    function getJambuAuthToken() {
      const match = document.cookie.match(/(?:^|;\s*)jambu_token=([^;]+)/);
      if (match) return decodeURIComponent(match[1]);
      try {
        return sessionStorage.getItem('jambu_token') || localStorage.getItem('jambu_token') || '';
      } catch (e) {
        return '';
      }
    }

    function initOrFocusTerminal() {
      applyAuthUIState();
      const container = document.getElementById('terminal-container');
      if (!container) return;

      if (!window.jambuIsAuthenticated) {
        const savedToken = getJambuAuthToken();
        if (savedToken) {
          checkAuthStatus().then(() => {
            if (window.jambuIsAuthenticated) {
              initOrFocusTerminal();
            } else {
              renderTerminalAuthRequired(container);
            }
          });
          return;
        }
        renderTerminalAuthRequired(container);
        return;
      }

      checkTerminalAgentStatus();

      if (!termInstance) {
        if (typeof Terminal === 'undefined' || typeof FitAddon === 'undefined') {
          container.innerHTML = '<div class="p-6 text-amber-500 font-mono text-sm">Aguardando carregamento da biblioteca xterm.js...</div>';
          setTimeout(initOrFocusTerminal, 300);
          return;
        }

        container.innerHTML = '';
        termInstance = new Terminal({
          cursorBlink: true,
          fontSize: 13,
          lineHeight: 1.25,
          fontFamily: '"JetBrains Mono", Menlo, Monaco, "Courier New", monospace',
          theme: {
            background: '#080c14',
            foreground: '#e2e8f0',
            cursor: '#00f2fe',
            cursorAccent: '#080c14',
            selectionBackground: 'rgba(0, 242, 254, 0.35)',
            black: '#1e293b',
            red: '#f43f5e',
            green: '#10b981',
            yellow: '#f59e0b',
            blue: '#3b82f6',
            magenta: '#a855f7',
            cyan: '#06b6d4',
            white: '#f8fafc',
            brightBlack: '#64748b',
            brightRed: '#fb7185',
            brightGreen: '#34d399',
            brightYellow: '#fbbf24',
            brightBlue: '#60a5fa',
            brightMagenta: '#c084fc',
            brightCyan: '#22d3ee',
            brightWhite: '#ffffff'
          }
        });

        fitAddonInstance = new FitAddon.FitAddon();
        termInstance.loadAddon(fitAddonInstance);
        termInstance.open(container);

        // Registra o listener de digitação estritamente UMA ÚNICA VEZ na criação do terminal
        // Previne duplicação/triplicação de caracteres ao reconectar ou trocar de abas
        termInstance.onData((data) => {
          if (termSocket && termSocket.readyState === WebSocket.OPEN) {
            termSocket.send(data);
          }
        });
        
        setTimeout(() => {
          fitAddonInstance.fit();
          sendTerminalResize();
          termInstance.focus();
        }, 100);

        if (currentTerminalTarget !== 'none') {
          connectTerminalSocket();
        } else {
          renderTerminalStandby();
        }

        window.addEventListener('resize', () => {
          if (termInstance && fitAddonInstance && !document.getElementById('tab-terminal').classList.contains('hidden')) {
            fitAddonInstance.fit();
            sendTerminalResize();
          }
        });

        // Polling de saúde do agente do PC a cada 10s
        setInterval(checkTerminalAgentStatus, 10000);
      } else {
        if (currentTerminalTarget !== 'none' && (!termSocket || termSocket.readyState !== WebSocket.OPEN)) {
          connectTerminalSocket();
        }
        setTimeout(() => {
          fitAddonInstance.fit();
          sendTerminalResize();
          termInstance.focus();
        }, 50);
      }
    }

    function renderTerminalAuthRequired(container) {
      if (!container) return;
      container.innerHTML = `
        <div class="h-full flex flex-col items-center justify-center text-center p-6 space-y-4 font-sans">
          <div class="w-14 h-14 rounded-2xl bg-amber-500/10 border border-amber-500/30 flex items-center justify-center text-amber-500 mb-2 shadow-inner">
            <i data-lucide="lock" class="w-7 h-7"></i>
          </div>
          <h3 class="text-base font-bold text-slate-200">Terminal Restrito: Autenticação Obrigatória</h3>
          <p class="text-xs text-slate-400 max-w-md">Para acessar a sessão Linux interativa ou o túnel com o seu PC Local, informe a Senha Mestra do Jambu Core.</p>
          <button onclick="openAuthModal('Informe a Senha Mestra para desbloquear o terminal interativo.')" class="px-4 py-2 rounded-xl bg-brand-600 hover:bg-brand-500 text-white text-xs font-semibold shadow-lg transition flex items-center gap-2 cursor-pointer">
            <i data-lucide="key" class="w-4 h-4"></i> Desbloquear Terminal
          </button>
        </div>
      `;
      if (window.lucide) lucide.createIcons();
    }

    function sendTerminalResize() {
      if (termSocket && termSocket.readyState === WebSocket.OPEN && termInstance) {
        termSocket.send(JSON.stringify({
          type: 'resize',
          cols: termInstance.cols,
          rows: termInstance.rows
        }));
      }
    }

    function connectTerminalSocket() {
      if (!window.jambuIsAuthenticated || currentTerminalTarget === 'none') {
        return;
      }
      disconnectTerminalSocket();

      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const token = getJambuAuthToken();
      const tokenParam = token ? '&token=' + encodeURIComponent(token) : '';
      const url = `${protocol}//${window.location.host}/ws/terminal?target=${currentTerminalTarget}${tokenParam}`;

      termSocket = new WebSocket(url);
      termSocket.binaryType = 'arraybuffer';

      termSocket.onopen = () => {
        termReconnectAttempts = 0;
        const badge = document.getElementById('terminal-badge');
        if (badge) {
          badge.innerHTML = '<span class="w-2 h-2 rounded-full bg-emerald-600/75 dark:bg-emerald-500/75 shadow-xs" title="Terminal Ativo"></span>';
          badge.className = 'flex items-center shrink-0';
        }
        sendTerminalResize();
        updateTerminalControlsUI();

        // Heartbeat Keep-Alive a cada 15s para NUNCA cair por inatividade
        termHeartbeatInterval = setInterval(() => {
          if (termSocket && termSocket.readyState === WebSocket.OPEN) {
            termSocket.send(JSON.stringify({ type: 'ping' }));
          }
        }, 15000);
      };

      termSocket.onmessage = (event) => {
        if (event.data instanceof ArrayBuffer) {
          termInstance.write(new Uint8Array(event.data));
        } else {
          if (typeof event.data === 'string' && event.data.includes('"type":"pong"')) {
            return;
          }
          termInstance.write(event.data);
        }
      };

      termSocket.onclose = () => {
        if (termHeartbeatInterval) {
          clearInterval(termHeartbeatInterval);
          termHeartbeatInterval = null;
        }

        if (currentTerminalTarget === 'none') {
          return;
        }

        const badge = document.getElementById('terminal-badge');
        termReconnectAttempts++;
        if (termReconnectAttempts > 3) {
          if (badge) {
            badge.innerHTML = '<span class="w-2 h-2 rounded-full bg-rose-500/75 shadow-xs" title="Terminal Desconectado"></span>';
            badge.className = 'flex items-center shrink-0';
          }
          if (termInstance) {
            termInstance.writeln('\r\n\x1b[31m✕ Sessão do shell não autorizada ou desconectada. Clique no nó desejado ou em "Reconectar".\x1b[0m\r\n');
          }
          return;
        }

        if (badge) {
          badge.textContent = `Reconectando (${termReconnectAttempts}/3)...`;
          badge.className = 'tab-badge text-amber-500 font-semibold animate-pulse';
        }

        if (termInstance) {
          termInstance.writeln(`\r\n\x1b[33m! Conexão com o shell oscilou. Reconectando sessão (${termReconnectAttempts}/3)...\x1b[0m\r\n`);
        }
        termReconnectTimer = setTimeout(() => {
          const terminalTab = document.getElementById('tab-terminal');
          if (terminalTab && !terminalTab.classList.contains('hidden') && currentTerminalTarget !== 'none') {
            connectTerminalSocket();
          }
        }, 2500);
      };

      termSocket.onerror = (err) => {
        console.warn('Terminal WS oscilou:', err);
      };
    }

    function reconnectTerminal() {
      termReconnectAttempts = 0;
      if (termInstance) {
        termInstance.clear();
      }
      if (currentTerminalTarget === 'none') {
        currentTerminalTarget = 'local';
      }
      updateTerminalControlsUI();
      connectTerminalSocket();
      setTimeout(() => {
        if (fitAddonInstance) fitAddonInstance.fit();
        sendTerminalResize();
        if (termInstance) termInstance.focus();
      }, 100);
    }

    function clearTerminalScreen() {
      if (termInstance) {
        termInstance.clear();
        termInstance.focus();
      }
    }

    function sendTerminalCommand(cmd) {
      if (termSocket && termSocket.readyState === WebSocket.OPEN) {
        termSocket.send(cmd);
        if (termInstance) termInstance.focus();
      } else {
        reconnectTerminal();
        setTimeout(() => {
          if (termSocket && termSocket.readyState === WebSocket.OPEN) {
            termSocket.send(cmd);
          }
        }, 500);
      }
    }

    // ==========================================
    // CONTROLES MOBILE & ACESSÓRIOS ESTILO ORCA
    // ==========================================
    let mobileModifiers = {
      shift: false,
      ctrl: false,
      alt: false
    };
    let speechRecognitionInstance = null;
    let isSpeechRecording = false;

    function toggleMobileKeyboard() {
      const realtimeInput = document.getElementById('term-realtime-input');
      if (realtimeInput) {
        realtimeInput.focus();
        realtimeInput.click();
      } else if (termInstance) {
        termInstance.focus();
      }
    }
    window.toggleMobileKeyboard = toggleMobileKeyboard;

    async function pasteToMobileTerminal() {
      try {
        if (navigator.clipboard && navigator.clipboard.readText) {
          const text = await navigator.clipboard.readText();
          if (text) {
            sendMobileTerminalKey(text);
            showToast('Texto colado da área de transferência! 📋');
            return;
          }
        }
      } catch (err) {
        // Fallback silencioso para prompt
      }
      const text = prompt('Cole aqui o texto ou comando para o terminal:');
      if (text) {
        sendMobileTerminalKey(text);
      }
    }
    window.pasteToMobileTerminal = pasteToMobileTerminal;

    function toggleMobileModifier(mod) {
      if (!mobileModifiers.hasOwnProperty(mod)) return;
      mobileModifiers[mod] = !mobileModifiers[mod];
      const btn = document.getElementById('btn-mod-' + mod);
      if (btn) {
        if (mobileModifiers[mod]) {
          btn.classList.add('bg-emerald-500/20', 'text-emerald-400', 'border-emerald-500/60');
          btn.classList.remove('bg-[#1e222b]', 'text-slate-200', 'border-[#2d323f]');
        } else {
          btn.classList.remove('bg-emerald-500/20', 'text-emerald-400', 'border-emerald-500/60');
          btn.classList.add('bg-[#1e222b]', 'text-slate-200', 'border-[#2d323f]');
        }
      }
    }
    window.toggleMobileModifier = toggleMobileModifier;

    function resetMobileModifiers() {
      ['shift', 'ctrl', 'alt'].forEach(mod => {
        mobileModifiers[mod] = false;
        const btn = document.getElementById('btn-mod-' + mod);
        if (btn) {
          btn.classList.remove('bg-emerald-500/20', 'text-emerald-400', 'border-emerald-500/60');
          btn.classList.add('bg-[#1e222b]', 'text-slate-200', 'border-[#2d323f]');
        }
      });
    }

    function sendMobileTerminalKey(key) {
      let finalKey = key;

      // Se houver modificador Ctrl ativo e a tecla for uma letra a-z
      if (mobileModifiers.ctrl && key.length === 1) {
        const code = key.toUpperCase().charCodeAt(0);
        if (code >= 65 && code <= 90) {
          finalKey = String.fromCharCode(code - 64);
        }
      }

      if (termSocket && termSocket.readyState === WebSocket.OPEN) {
        termSocket.send(finalKey);
        if (termInstance) termInstance.focus();
      } else {
        reconnectTerminal();
        setTimeout(() => {
          if (termSocket && termSocket.readyState === WebSocket.OPEN) {
            termSocket.send(finalKey);
          }
        }, 300);
      }

      // Desativa modificadores após o envio de uma tecla comum
      if (mobileModifiers.ctrl || mobileModifiers.shift || mobileModifiers.alt) {
        resetMobileModifiers();
      }
    }
    window.sendMobileTerminalKey = sendMobileTerminalKey;

    function focusRealtimeTerminalInput() {
      const input = document.getElementById('term-realtime-input');
      if (input) input.focus();
    }
    window.focusRealtimeTerminalInput = focusRealtimeTerminalInput;

    function handleRealtimeTerminalInput(el) {
      const label = document.getElementById('term-realtime-label');
      const sendBtn = document.getElementById('btn-term-send');
      const val = el.value || '';
      if (val.length > 0) {
        if (label) label.classList.add('opacity-0');
        if (sendBtn) sendBtn.classList.remove('hidden');
      } else {
        if (label) label.classList.remove('opacity-0');
        if (sendBtn) sendBtn.classList.add('hidden');
      }
    }
    window.handleRealtimeTerminalInput = handleRealtimeTerminalInput;

    function submitRealtimeTerminalInput() {
      const input = document.getElementById('term-realtime-input');
      if (!input) return;
      const cmd = input.value;
      if (cmd !== undefined && cmd !== null && cmd.length > 0) {
        sendTerminalCommand(cmd + '\r');
        input.value = '';
        handleRealtimeTerminalInput(input);
      } else {
        // Se estiver vazio, envia apenas Enter (como a tecla Ent)
        sendMobileTerminalKey('\r');
      }
    }
    window.submitRealtimeTerminalInput = submitRealtimeTerminalInput;

    // Atalhos Rápidos Unix / Comandos Frequentes
    function showQuickCommandsSheet() {
      const commands = [
        { label: 'lucy', cmd: 'lucy\n' },
        { label: 'claude', cmd: 'claude\n' },
        { label: 'git status', cmd: 'git status\n' },
        { label: 'git diff', cmd: 'git diff\n' },
        { label: 'ls -la', cmd: 'ls -la\n' },
        { label: 'docker ps', cmd: 'docker ps\n' },
        { label: 'htop', cmd: 'htop\n' },
        { label: 'clear', cmd: 'clear\n' },
        { label: 'exit', cmd: 'exit\n' }
      ];
      
      const menu = document.createElement('div');
      menu.id = 'quick-cmd-sheet';
      menu.className = 'fixed inset-0 bg-black/60 backdrop-blur-xs z-50 flex items-end sm:items-center justify-center p-4 animate-in fade-in duration-150';
      menu.onclick = (e) => {
        if (e.target === menu) menu.remove();
      };

      menu.innerHTML = `
        <div class="w-full max-w-sm rounded-2xl bg-[#14171f] border border-[#272d3b] p-4 space-y-3 shadow-2xl">
          <div class="flex items-center justify-between border-b border-slate-800 pb-2.5">
            <div class="flex items-center gap-2 text-slate-200 font-mono text-xs font-bold">
              <i data-lucide="terminal" class="w-4 h-4 text-emerald-400"></i>
              <span>Comandos Rápidos</span>
            </div>
            <button onclick="document.getElementById('quick-cmd-sheet').remove()" class="text-slate-400 hover:text-white text-xs font-mono">✕</button>
          </div>
          <div class="grid grid-cols-2 gap-2 text-xs font-mono">
            ${commands.map(c => `
              <button onclick="sendTerminalCommand('${c.cmd}'); document.getElementById('quick-cmd-sheet').remove();" class="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-slate-200 border border-slate-800 hover:border-slate-700 text-left transition active:scale-95 flex items-center justify-between">
                <span>${c.label}</span>
                <span class="text-slate-500 text-[10px]">↵</span>
              </button>
            `).join('')}
          </div>
        </div>
      `;
      document.body.appendChild(menu);
      if (window.lucide) lucide.createIcons();
    }
    window.showQuickCommandsSheet = showQuickCommandsSheet;

    // 📸 Upload de Foto/Mídia da Câmera ou Galeria para o Terminal (IA/Bash)
    function triggerTerminalMediaUpload() {
      const fileInput = document.getElementById('term-media-file-input');
      if (fileInput) {
        fileInput.value = '';
        fileInput.click();
      }
    }
    window.triggerTerminalMediaUpload = triggerTerminalMediaUpload;

    async function handleTerminalMediaUpload(input) {
      if (!input || !input.files || input.files.length === 0) return;
      const file = input.files[0];
      const formData = new FormData();
      formData.append('media', file);

      showToast(`📸 Enviando foto (${file.name || 'imagem'})...`);

      try {
        const res = await fetch('/api/terminal/upload-media', {
          method: 'POST',
          body: formData
        });
        const data = await res.json();
        if (res.ok && data.path) {
          const realtimeInput = document.getElementById('term-realtime-input');
          if (realtimeInput) {
            const current = realtimeInput.value.trim();
            // Se já tiver comando (ex: "claude "), anexa o path. Se não, coloca o path com espaço
            realtimeInput.value = current ? `${current} "${data.path}" ` : `"${data.path}" `;
            handleRealtimeTerminalInput(realtimeInput);
            realtimeInput.focus();
          } else {
            sendMobileTerminalKey(`"${data.path}" `);
          }
          showToast(`📸 Foto salva! Caminho colado para a IA/terminal: ${data.name} 🟢`);
        } else {
          showToast(`❌ Falha ao enviar foto: ${data.error || 'Erro no servidor'}`);
        }
      } catch (err) {
        showToast('❌ Erro de conexão ao enviar imagem.');
      }
    }
    window.handleTerminalMediaUpload = handleTerminalMediaUpload;

    // 🎙️ Ditado por Voz para o Terminal com Painel Ativo de Gravação, Timer, Pausar/Continuar e Excluir
    let voiceTimerInterval = null;
    let voiceElapsedSeconds = 0;
    let currentVoiceTranscript = '';
    let voiceBaseTranscript = '';
    let isSpeechPaused = false;

    function formatVoiceTime(totalSec) {
      const m = Math.floor(totalSec / 60).toString().padStart(2, '0');
      const s = (totalSec % 60).toString().padStart(2, '0');
      return `${m}:${s}`;
    }

    function showVoiceRecordingUI(isResume = false) {
      const pill = document.getElementById('term-mobile-pill-wrapper');
      const voiceBar = document.getElementById('term-voice-recording-bar');
      const timerEl = document.getElementById('term-voice-timer');
      const previewEl = document.getElementById('term-voice-preview');
      const dotContainer = document.getElementById('term-voice-dot-container');
      const stateBadge = document.getElementById('term-voice-state-badge');
      const btnToggle = document.getElementById('btn-voice-pause-resume');

      if (pill) pill.classList.add('hidden');
      if (voiceBar) {
        voiceBar.classList.remove('hidden');
        voiceBar.className = 'w-full rounded-2xl bg-[#1a0e14] border border-rose-500/60 shadow-[0_0_20px_rgba(244,63,94,0.25)] px-3.5 py-2 flex items-center justify-between gap-2.5 transition-all animate-in fade-in duration-200';
      }

      if (dotContainer) {
        dotContainer.innerHTML = `
          <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-rose-400 opacity-75"></span>
          <span class="relative inline-flex rounded-full h-3 w-3 bg-rose-500"></span>
        `;
      }
      if (stateBadge) stateBadge.classList.add('hidden');
      if (timerEl) {
        timerEl.className = 'font-mono text-xs font-bold text-rose-400';
        timerEl.innerText = formatVoiceTime(voiceElapsedSeconds);
      }
      if (btnToggle) {
        btnToggle.className = 'p-1.5 rounded-xl bg-amber-500/20 hover:bg-amber-500/30 text-amber-400 border border-amber-500/40 transition cursor-pointer active:scale-95 flex items-center justify-center';
        btnToggle.title = 'Pausar Gravação';
        btnToggle.innerHTML = '<i data-lucide="pause" class="w-4 h-4"></i>';
      }

      if (!isResume) {
        voiceElapsedSeconds = 0;
        currentVoiceTranscript = '';
        voiceBaseTranscript = '';
        if (previewEl) previewEl.innerText = 'Ouvindo... Fale seu comando';
      } else {
        if (previewEl && currentVoiceTranscript) {
          previewEl.innerText = currentVoiceTranscript;
        }
      }

      if (voiceTimerInterval) clearInterval(voiceTimerInterval);
      voiceTimerInterval = setInterval(() => {
        voiceElapsedSeconds++;
        if (timerEl) timerEl.innerText = formatVoiceTime(voiceElapsedSeconds);
      }, 1000);

      if (window.lucide) lucide.createIcons();
    }

    function setVoicePausedUI() {
      const voiceBar = document.getElementById('term-voice-recording-bar');
      const timerEl = document.getElementById('term-voice-timer');
      const dotContainer = document.getElementById('term-voice-dot-container');
      const stateBadge = document.getElementById('term-voice-state-badge');
      const btnToggle = document.getElementById('btn-voice-pause-resume');

      if (voiceTimerInterval) {
        clearInterval(voiceTimerInterval);
        voiceTimerInterval = null;
      }

      if (voiceBar) {
        voiceBar.className = 'w-full rounded-2xl bg-[#1a140d] border border-amber-500/60 shadow-[0_0_20px_rgba(245,158,11,0.22)] px-3.5 py-2 flex items-center justify-between gap-2.5 transition-all animate-in fade-in duration-150';
      }
      if (dotContainer) {
        dotContainer.innerHTML = '<span class="relative inline-flex rounded-full h-3 w-3 bg-amber-400"></span>';
      }
      if (stateBadge) stateBadge.classList.remove('hidden');
      if (timerEl) {
        timerEl.className = 'font-mono text-xs font-bold text-amber-400';
      }
      if (btnToggle) {
        btnToggle.className = 'p-1.5 rounded-xl bg-emerald-500/20 hover:bg-emerald-500/30 text-emerald-400 border border-emerald-500/40 transition cursor-pointer active:scale-95 flex items-center justify-center';
        btnToggle.title = 'Continuar / Retomar Gravação';
        btnToggle.innerHTML = '<i data-lucide="play" class="w-4 h-4"></i>';
      }

      if (window.lucide) lucide.createIcons();
    }

    function hideVoiceRecordingUI() {
      const pill = document.getElementById('term-mobile-pill-wrapper');
      const voiceBar = document.getElementById('term-voice-recording-bar');

      if (voiceTimerInterval) {
        clearInterval(voiceTimerInterval);
        voiceTimerInterval = null;
      }
      if (voiceBar) voiceBar.classList.add('hidden');
      if (pill) pill.classList.remove('hidden');

      const micBtn = document.getElementById('btn-term-mic');
      if (micBtn) micBtn.classList.remove('text-rose-400', 'bg-rose-500/20', 'animate-pulse');
    }

    function toggleSpeechRecognition() {
      if (isSpeechRecording || isSpeechPaused) {
        togglePauseResumeVoice();
        return;
      }
      startSpeechEngine(false);
    }
    window.toggleSpeechRecognition = toggleSpeechRecognition;

    function startSpeechEngine(isResume = false) {
      isSpeechRecording = true;
      isSpeechPaused = false;

      // 1. Abre a interface de gravação IMEDIATAMENTE no clique (Latência Zero para o usuário)
      showVoiceRecordingUI(isResume);

      const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;

      // 2. Se a Web Speech API estiver disponível, inicia transcrição pt-BR em tempo real
      if (SpeechRecognition) {
        try {
          if (speechRecognitionInstance) {
            try { speechRecognitionInstance.abort(); } catch (e) {}
          }
          speechRecognitionInstance = new SpeechRecognition();
          speechRecognitionInstance.lang = 'pt-BR';
          speechRecognitionInstance.continuous = true;
          speechRecognitionInstance.interimResults = true;

          speechRecognitionInstance.onstart = () => {
            showToast(isResume ? '🔴 Gravação retomada!' : '🔴 Gravando voz... Fale seu comando.');
          };

          speechRecognitionInstance.onresult = (event) => {
            let chunk = '';
            for (let i = 0; i < event.results.length; i++) {
              chunk += event.results[i][0].transcript;
            }
            currentVoiceTranscript = (voiceBaseTranscript ? voiceBaseTranscript + ' ' : '') + chunk.trim();

            const previewEl = document.getElementById('term-voice-preview');
            if (previewEl) {
              previewEl.innerText = currentVoiceTranscript || 'Ouvindo... Fale seu comando';
            }

            const input = document.getElementById('term-realtime-input');
            if (input) {
              input.value = currentVoiceTranscript;
              handleRealtimeTerminalInput(input);
            }
          };

          speechRecognitionInstance.onerror = (e) => {
            if (isSpeechPaused) return; // Erro ignorado se já pausado intencionalmente
            if (e.error === 'not-allowed') {
              showToast('⚠️ Permissão de microfone negada no navegador móvel.');
              const previewEl = document.getElementById('term-voice-preview');
              if (previewEl) previewEl.innerText = 'Permissão negada. Use a tecla de microfone do teclado.';
            } else if (e.error !== 'no-speech') {
              const previewEl = document.getElementById('term-voice-preview');
              if (previewEl && !currentVoiceTranscript) {
                previewEl.innerText = 'Ouvindo... Fale seu comando';
              }
            }
          };

          speechRecognitionInstance.onend = () => {
            if (isSpeechRecording && !isSpeechPaused) {
              // Se o motor parar por silêncio natural, pausa mantendo a barra aberta
              pauseVoiceRecording();
            }
          };

          speechRecognitionInstance.start();
        } catch (err) {
          console.warn('[JAMBU VOICE] Falha ao iniciar SpeechRecognition:', err);
          showToast('🎙️ Gravando áudio...');
        }
      } else {
        // Fallback para navegadores sem Web Speech API nativa
        showToast('🎙️ Gravando... (Você também pode usar a tecla de voz do teclado)');
        const previewEl = document.getElementById('term-voice-preview');
        if (previewEl) {
          previewEl.innerText = 'Gravando... Toque em Enviar quando terminar';
        }
        if (navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
          navigator.mediaDevices.getUserMedia({ audio: true }).catch(err => {
            console.warn('[JAMBU VOICE] Falha no microfone do navegador:', err);
          });
        }
      }
    }

    // ⏸️ / ▶ Alternar entre Pausar e Continuar Gravação (A barra NUNCA some ao pausar)
    function togglePauseResumeVoice() {
      if (isSpeechRecording && !isSpeechPaused) {
        pauseVoiceRecording();
      } else {
        resumeVoiceRecording();
      }
    }
    window.togglePauseResumeVoice = togglePauseResumeVoice;

    function pauseVoiceRecording() {
      isSpeechRecording = false;
      isSpeechPaused = true;
      if (speechRecognitionInstance) {
        try { speechRecognitionInstance.stop(); } catch (e) {}
      }
      voiceBaseTranscript = currentVoiceTranscript.trim();
      setVoicePausedUI();
      showToast('⏸️ Gravação pausada. Você pode continuar, excluir ou enviar.');
    }
    window.pauseVoiceRecording = pauseVoiceRecording;

    function resumeVoiceRecording() {
      startSpeechEngine(true);
    }
    window.resumeVoiceRecording = resumeVoiceRecording;

    // 🗑️ Cancelar Gravação e Excluir Áudio
    function cancelVoiceRecording() {
      isSpeechRecording = false;
      isSpeechPaused = false;
      if (speechRecognitionInstance) {
        try { speechRecognitionInstance.abort(); } catch (e) {}
      }
      currentVoiceTranscript = '';
      voiceBaseTranscript = '';
      hideVoiceRecordingUI();

      const input = document.getElementById('term-realtime-input');
      if (input) {
        input.value = '';
        handleRealtimeTerminalInput(input);
      }
      showToast('🗑️ Gravação cancelada e áudio excluído!');
    }
    window.cancelVoiceRecording = cancelVoiceRecording;

    // 🚀 Concluir Gravação e Enviar Imediatamente ao Terminal
    function sendVoiceRecording() {
      isSpeechRecording = false;
      isSpeechPaused = false;
      if (speechRecognitionInstance) {
        try { speechRecognitionInstance.stop(); } catch (e) {}
      }

      const cmd = currentVoiceTranscript.trim();
      currentVoiceTranscript = '';
      voiceBaseTranscript = '';
      hideVoiceRecordingUI();

      const input = document.getElementById('term-realtime-input');
      if (input) {
        input.value = '';
        handleRealtimeTerminalInput(input);
      }

      if (cmd.length > 0) {
        sendTerminalCommand(cmd + '\r');
        showToast(`🚀 Comando de voz enviado: "${cmd}"`);
      } else {
        sendMobileTerminalKey('\r');
      }
    }
    window.sendVoiceRecording = sendVoiceRecording;

    function submitMobileTerminalInput() {
      const input = document.getElementById('term-realtime-input');
      if (input) submitRealtimeTerminalInput();
    }
    window.submitMobileTerminalInput = submitMobileTerminalInput;

    // Abre a Página Dedicada do Agente
    function openAgentPage(agentKey, pushHistory = true) {
      const a = agentProfiles[agentKey];
      if (!a) return;
      currentAgentKey = agentKey;

      // Ocultar contêiner de abas e barra de navegação
      document.getElementById('tabs-container').classList.add('hidden');
      const navTabs = document.getElementById('nav-tabs-wrapper');
      if (navTabs) navTabs.classList.add('hidden');

      // Exibir página limpa dedicada do agente
      document.getElementById('agent-detail-page').classList.remove('hidden');

      if (pushHistory && window.location.hash !== '#agente-' + agentKey) {
        history.pushState({ agent: agentKey, type: 'agent' }, '', '#agente-' + agentKey);
      }

      // Preencher dados na página
      document.getElementById('page-agent-breadcrumb').innerText = a.title;
      document.getElementById('page-agent-title').innerText = a.title;
      document.getElementById('page-agent-role').innerText = a.role;
      document.getElementById('page-agent-model').innerText = 'Modelo: ' + a.model;
      document.getElementById('page-agent-autonomy').innerText = a.autonomy;
      document.getElementById('page-agent-mission').innerText = a.mission;
      document.getElementById('page-agent-filepath').innerText = a.filePath;
      document.getElementById('page-agent-icon-box').innerText = a.icon;

      // Stack
      document.getElementById('page-agent-stack').innerHTML = a.stack.map(s => `
        <span class="px-2.5 py-1 rounded-lg bg-slate-200/90 dark:bg-slate-800 text-slate-800 dark:text-slate-200 border border-slate-300 dark:border-slate-700">${s}</span>
      `).join('');

      // Responsibilities
      document.getElementById('page-agent-responsibilities').innerHTML = a.responsibilities.map(r => `
        <li class="flex items-start gap-2">
          <i data-lucide="check" class="w-4 h-4 text-emerald-500 shrink-0 mt-0.5"></i>
          <span>${r}</span>
        </li>
      `).join('');

      // Triggers
      document.getElementById('page-agent-triggers').innerHTML = a.triggers.map(t => `
        <li class="flex items-start gap-2">
          <i data-lucide="play-circle" class="w-4 h-4 text-amber-500 shrink-0 mt-0.5"></i>
          <span>${t}</span>
        </li>
      `).join('');

      // Rules
      document.getElementById('page-agent-rules').innerHTML = a.rules.map(rl => `
        <li class="flex items-start gap-2">
          <i data-lucide="shield-alert" class="w-4 h-4 text-rose-500 shrink-0 mt-0.5"></i>
          <span>${rl}</span>
        </li>
      `).join('');

      window.scrollTo({ top: 0, behavior: 'smooth' });
      if (window.lucide) lucide.createIcons();
    }
    window.openAgentPage = openAgentPage;

    function closeAgentPage() {
      document.getElementById('agent-detail-page').classList.add('hidden');
      const navTabs = document.getElementById('nav-tabs-wrapper');
      if (navTabs) navTabs.classList.remove('hidden');
      document.getElementById('tabs-container').classList.remove('hidden');
      switchTab('tab-squad', true);
    }
    window.closeAgentPage = closeAgentPage;

    function copyCliCommand() {
      if (!currentAgentKey || !agentProfiles[currentAgentKey]) return;
      const cmd = agentProfiles[currentAgentKey].cliCommand;
      navigator.clipboard.writeText(cmd).then(() => {
        const btn = document.getElementById('btn-copy-cli');
        btn.innerHTML = '<i data-lucide="check" class="w-4 h-4"></i> Comando Copiado!';
        if (window.lucide) lucide.createIcons();
        setTimeout(() => {
          btn.innerHTML = '<i data-lucide="terminal" class="w-4 h-4"></i> Copiar Comando CLI';
          if (window.lucide) lucide.createIcons();
        }, 2000);
      });
    }

    // Modal Helpers
    function closeModal(modalId) {
      const el = document.getElementById(modalId);
      if (el) el.classList.add('hidden');
    }

    function openArtModal() {
      document.getElementById('art-modal').classList.remove('hidden');
      if (window.lucide) lucide.createIcons();
    }


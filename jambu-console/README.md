# ⚛️ Jambu Core Console (Go Nativo)

> **Segundo Cérebro, Topologia Neural Retrô 360°, Governança Viva, Vault e Terminal Web do Ecossistema Jambu Core.**
> Desenvolvido em Go 1.22+ puro com assets estáticos embutidos via `//go:embed`.

---

## 🏛️ 1. Princípios Arquiteturais

* **Homogeneidade em Go:** Zero dependências de Node.js ou runtime externo em produção.
* **Binário Único & Auto-Contido (`v3.3.0 Go`):** O frontend (5 pilares em barra única no estilo **Pixel Arcade 8-Bit**, Córtex Neural 360° anatômico, Kanban, Vault `.md`/`.canvas`, Estúdio, Terminal PTY e Ponte WhatsApp) é compilado diretamente dentro do binário via `//go:embed web/*`.
* **Sessão Persistente & Segurança:** Sessões autenticadas são persistidas em `.console_sessions.json` (`0600`, TTL de 30 dias), sobrevivendo a reinícios do serviço. Visitantes veem apenas a vitrine de telemetria e o córtex em modo somente-leitura; **Kanban**, **Vault**, **Terminal Web**, **WhatsApp 24/7**, **Estúdio** e toda escrita exigem autenticação (Senha Mestra ou Google OAuth 2.0 nativo).
* **Auto-Update Seguro:** Verificação de novas releases no GitHub com validação estrita de checksum **SHA-256** (`internal/updater`).

---

## 🚀 2. Instalação & Desinstalação

### Ubuntu / Linux
```bash
# Instalar (detecta automaticamente o repositório local ou baixa a última release)
./jambu-console/lancador/linux/install.sh

# Desinstalar (preserva ~/.config/jambu-core/console.env; use --purge para apagar tudo)
./jambu-console/lancador/linux/uninstall.sh

# Gerar pacote Debian/Ubuntu (.deb) manualmente
./jambu-console/lancador/linux/build-deb.sh 3.1.0 amd64
```

### Windows
* **Instalar:** baixe e execute `Jambu-Core-Console-Setup-<versao>-windows-amd64.exe` na aba *Releases* do GitHub (instala por usuário sem UAC, cria atalhos com ícone oficial e inicia silenciosamente em segundo plano).
* **Desinstalar:** use *Configurações → Aplicativos Instalados*, o atalho *Desinstalar Jambu Core Console* no Menu Iniciar ou execute `lancador/windows/uninstall.bat`.

---

## ⚙️ 3. Variáveis de Ambiente (`~/.config/jambu-core/console.env`)

| Variável | Descrição | Padrão |
| :--- | :--- | :--- |
| `JAMBU_DIR` | Diretório raiz do repositório de governança (`tasks/`, `agentes/`, `vault/`) | Auto-detectado |
| `CONSOLE_PORT` | Porta HTTP local | `8090` |
| `CONSOLE_NO_AUTH` | Libera acesso sem login **apenas** em `localhost` direto (nunca atrás de túnel/proxy) | `false` |
| `CONSOLE_PRIVATE` | Quando `true`, exige login até para a vitrine de telemetria e grafo | `false` |
| `CONSOLE_PASSWORD` | Senha mestra (alternativa ao arquivo `.console_pass`) | Gerada automaticamente |
| `GOOGLE_CLIENT_ID` | Client ID OAuth 2.0 do Google Cloud (opcional) | — |
| `GOOGLE_CLIENT_SECRET` | Client Secret OAuth 2.0 do Google Cloud (opcional) | — |
| `GOOGLE_ALLOWED_EMAIL` | E-mail Google autorizado a autenticar (obrigatório para ativar login Google) | — |

---

## 📡 4. Principais Endpoints da API

* `GET /health` — Healthcheck do serviço.
* `GET /api/status` — Métricas de runtime Go, memória e saúde dos serviços/agentes (vitrine).
* `GET /api/graph` — Topologia neural principal (vitrine).
* `GET /api/tasks` *(auth)* — Tarefas do Kanban (`tasks/todo.md`).
* `GET /api/file`, `GET /api/tree`, `GET /api/search` *(auth)* — Jambu Vault (`.md`, `.canvas`, `.base`).
* `GET /ws/terminal` *(auth)* — Terminal Web interativo (PTY).
* `GET /api/ponte/*` *(auth)* — Ponte WhatsApp 24/7 (Evolution Go).
* `GET /api/updater/status`, `POST /api/updater/apply` *(auth)* — Verificação e auto-update SHA-256 via GitHub Releases.
* `GET /auth/google`, `GET /auth/google/callback` — Fluxo nativo Google OAuth 2.0 (ativo quando configurado).

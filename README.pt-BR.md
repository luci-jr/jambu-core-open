<a id="readme-top"></a>

<div align="center">

<img src="docs/assets/jambu_core_logo.jpg" alt="Jambu Core Logo" width="140" />

# Jambu Core Open

### *A Versão Aberta da Plataforma de Engenharia, MCP Server e Squad de Especialistas em Go Nativo*

<p>
  <a href="README.md"><img src="https://img.shields.io/badge/LANG-ENGLISH-24292F?style=for-the-badge&logo=googletranslate&logoColor=white" alt="English" /></a>
  &nbsp;
  <a href="README.pt-BR.md"><img src="https://img.shields.io/badge/LANG-PORTUGU%C3%8AS%20(BR)-009C3B?style=for-the-badge&logo=googletranslate&logoColor=white" alt="Português (BR)" /></a>
</p>

[![CI](https://github.com/luci-jr/jambu-core-open/actions/workflows/ci.yml/badge.svg)](https://github.com/luci-jr/jambu-core-open/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![License MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](LICENSE)
[![MCP Spec](https://img.shields.io/badge/Protocol-MCP%20v3.1-8A2BE2?style=for-the-badge)](https://modelcontextprotocol.io/)
[![Memory](https://img.shields.io/badge/RAM-%3C%2020MB-success?style=for-the-badge)](https://github.com/luci-jr/jambu-core-open)
[![OS](https://img.shields.io/badge/OS-Linux%20%7C%20macOS%20%7C%20WSL2-E95420?style=for-the-badge&logo=linux&logoColor=white)](https://github.com/luci-jr/jambu-core-open)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen.svg?style=for-the-badge)](https://github.com/luci-jr/jambu-core-open/pulls)

</div>

---

## 🧭 Índice Rápido de Navegação

| Seção | Conteúdo & Foco |
| :--- | :--- |
| [🎯 Para Quem É Esta Plataforma](#publico-alvo) | Perfil do desenvolvedor, solopreneur e autodidata |
| [🌱 1. A Dor, a Origem & o Propósito](#origem) | Da transição solo à criação do squad de agentes |
| [🧭 2. O Que É o Jambu Core Open](#o-que-e) | Visão geral da plataforma aberta em Go puro |
| [🏛️ 3. Arquitetura do Sistema](#arquitetura) | Diagrama conceitual do terminal, MCP e consoles |
| [📂 4. Estrutura de Diretórios](#estrutura) | Árvore modular e componentes portáteis |
| [👥 5. O Squad de Especialistas](#squad) | Personas especializadas com domínios estritos |
| [⚡ 6. Catálogo do Servidor MCP Nativo](#mcp) | Ferramentas seguras de DoD, auditoria e telemetria |
| [📚 7. Trilha de Tutoriais Oficiais](#tutoriais) | Guia passo a passo do setup local ao deploy |
| [📱 8. Acesso Remoto no Celular](#mobile) | PWA e controle no smartphone com custo zero |
| [🚀 9. Quickstart em 3 Minutos](#quickstart) | Como clonar, compilar e rodar local ou na nuvem |
| [📜 10. Licença Oficial](#licenca) | Termos de uso livre sob a Licença MIT |
| [👨‍💻 Desenvolvedor & Arquiteto](#autor) | Perfil do autor, portfólio e redes de contato |

---

<a id="publico-alvo"></a>
## 🎯 Para Quem É Esta Plataforma?

O **Jambu Core Open** foi forjado sob o princípio da **leveza e disciplina de engenharia em Go nativo**, atendendo especialmente:

- 🚀 **Profissionais em Transição de Carreira & Autodidatas:** Desenvolvedores que encaram a solidão da bancada e sentem a falta de um dev sênior ou arquiteto experiente ao lado para revisar código, apontar causas-raiz e acelerar o aprendizado prático.
- ☕ **Engenheiros de Software Solo & Solopreneurs:** Quem precisa gerenciar todas as pontas do produto sozinho — do backend concorrente e banco de dados até esteiras de testes, infraestrutura e segurança — sem sobrecarga de ferramentas pesadas.
- ⚡ **Usuários de IA no Terminal (Claude Code, Antigravity CLI, Cursor):** Desenvolvedores que já utilizam agentes de inteligência artificial, mas buscam sair de prompts superficiais no navegador para operar com um **squad delimitado com papéis estritos, TDD e ferramentas reais via MCP**.
- ☁️ **Quem Busca Custo Zero de Operação:** Profissionais que não querem queimar dinheiro com servidores pesados: o ecossistema roda com **menos de 20MB de RAM** no PC local ou em instâncias Always Free (Google Cloud / Oracle).

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="origem"></a>
## 🌱 1. A Dor, a Origem & o Propósito Open Source

Esta plataforma nasceu de uma dor real sentida na pele durante uma **transição de carreira** — migrando de mais de 15 anos na alta gastronomia profissional para a engenharia de software.

### A Jornada Solitária na Transição de Carreira

- **A Ausência de um Sênior ao Lado:** Estudar stacks densas (Go 1.22+, Java 21 LTS com Spring Boot, PostgreSQL, Docker Swarm, nuvem AWS) sem um arquiteto experiente para revisar código e apontar gargalos.
- **O Risco do Código Amador:** Sem mentoria sênior diária, é fácil produzir código desestruturado que não passaria em uma auditoria de produção.
- **A Sobrecarga Solopreneur:** Gerenciar backend, banco, testes, segurança e infraestrutura sozinho.

### A Faísca na Escola da Nuvem

Na reta final do programa **AWS re/Start pela Escola da Nuvem**, ver um colega usando o **Gemini CLI** diretamente no terminal acendeu a ideia: trazer a inteligência para o terminal Linux e forjar um squad autônomo de especialistas. A ferramenta evoluiu do Gemini CLI para o **Google Antigravity CLI (AGY)**.

### Do Ecossistema Privado para a Comunidade

Dentro do ecossistema privado (**Jambu Core**), foi construída a **Lucy** (Tech Lead e Mentora Sênior) e um squad com papéis delimitados sob *Clean Architecture*, TDD estrito e *Spec-Driven Development*, com servidor MCP e console web reescritos em **Go 1.22+ puro (< 20 MB de RAM)**.

O **Jambu Core Open** (licença MIT) compartilha essa mesma base sanitizada com a comunidade.

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="o-que-e"></a>
## 🧭 2. O Que É o Jambu Core Open?

O **Jambu Core Open** é a distribuição aberta e comunitária da plataforma desenvolvida por **Lucivaldo Junior**, compatível com **Claude Code**, **Google Antigravity CLI**, **Cursor IDE**, **VS Code** e **Gemini**.

Diferente de frameworks que dependem de centenas de megabytes de dependências Python ou Node.js, o **Jambu Core** foi concebido em **Go puro**:

- ⚡ **Ultra Leve (< 20 MB de RAM):** Go 1.22+ puro com inicialização em milissegundos.
- 📦 **Binário Único & Auto-Contido:** Dashboard Web (Vanilla JS + Tailwind CSS) embutido via `//go:embed`.
- 🔌 **Model Context Protocol (MCP) Nativo:** Ferramentas seguras de auditoria de DoD, impacto, infraestrutura e vault via `stdio`.
- 👥 **Squad Especialista Integrado:** Personas disciplinadas com TDD estrito, Clean Architecture e Spec-Driven Development.
- ✅ **Testes Automatizados & CI:** Suíte de testes unitários e de concorrência (`go test -race`) + `go vet` para `jambu-mcp` e `jambu-console` no GitHub Actions.
- 📱 **PWA & Acesso Remoto Gratuito:** Acesso no celular via **Tailscale** ou **Cloudflare Tunnel**.

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="arquitetura"></a>
## 🏛️ 3. Arquitetura do Sistema

```text
                           ┌────────────────────────────────────────┐
                           │       DESENVOLVEDOR NO TERMINAL        │
                           │     (Linux Ubuntu • macOS • WSL2)      │
                           └──────────────────┬─────────────────────┘
                                              │
                                              ▼
                           ┌────────────────────────────────────────┐
                           │   CLIENTE DE IA (Claude • AGY • Cursor)│
                           │     Model Context Protocol (MCP) v3.1  │
                           └──────────────────┬─────────────────────┘
                                              │ Canal stdio (JSON-RPC 2.0)
                                              ▼
                           ┌────────────────────────────────────────┐
                           │    JAMBU CORE MCP SERVER (GO PURO)     │
                           │         < 0.1ms • < 20MB RAM           │
                           │   • Auditoria de DoD (Acceptance)      │
                           │   • Inspeção de Infraestrutura         │
                           │   • Consulta de Memória e Grafo        │
                           └──────────────────┬─────────────────────┘
                                              │
                                              ▼
 ┌───────────────────────────┬───────────────────────────┬───────────────────────────┐
 │                           │                           │                           │
 ▼                           ▼                           ▼                           ▼
👥 SQUAD DE AGENTES         🖥️ JAMBU CORE WEB CONSOLE    🎯 REPOSITÓRIO DE SKILLS   📱 ACESSO MÓVEL 4G/5G
11 Personas Especialistas   Dashboard Executivo :8090    Engenharia de Prompt        PWA via Tailscale
• Lucy (Tech Lead / Arq)    • Single Page App em Go      • Angular Signals           • Custo Zero
• Backend (Go / Java / SQL) • UI embutida (//go:embed)   • Go Concurrency            • Zero Port Forward
• Frontend (Angular / UI)   • Métricas de Tarefas        • Docker Swarm & Traefik    • Controle Remoto
• QA (Testes / Automação)   • Sem Node.js / Sem Python   • Postgres Tuning           • Telemetria no Bolso
```

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="estrutura"></a>
## 📂 4. Estrutura de Diretórios Consolidada

```text
jambu-core-open/
├── agents/                        # Catálogo de Personas do Squad Especialista
├── jambu-mcp/                     # Servidor MCP v3.1 em Go Nativo (+ *_test.go)
├── jambu-console/                 # Dashboard Web em Go Nativo, porta 8090 (+ *_test.go)
├── skills/                        # Biblioteca de Habilidades Especializadas
├── docs/                          # Tutoriais e assets oficiais
├── deploy/                        # Templates Docker Compose + Traefik v3
├── .github/workflows/ci.yml       # CI GitHub Actions (go test -race e go vet)
├── .mcp.json                      # Manifesto de registro MCP portátil
├── .env.example                   # Modelo de variáveis de ambiente
├── Makefile                       # Orquestrador mestre (make build, make run-console, make test)
├── LICENSE                        # Licença MIT Oficial
└── README.md / README.pt-BR.md    # Documentação bilíngue (EN / PT-BR)
```

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="squad"></a>
## 👥 5. O Squad de Copilotos Especialistas

|    Copiloto     | Stack Principal                       | Foco de Atuação                                                      |
| :-------------: | :------------------------------------ | :------------------------------------------------------------------- |
|   🧠 **Lucy**   | Tech Lead & Orquestradora             | Governança arquitetural, mentoria socrática, P.O. e validação de DoD |
| ☕ **Backend**  | Go 1.22+ • Java 21 • Spring Boot 3    | Microsserviços concorrentes, APIs corporativas, Redis e PostgreSQL   |
| 🅰️ **Frontend** | Angular 21+ • Signals • Standalone    | Interfaces reativas sem zone.js, componentes standalone e UX         |
|    🧪 **QA**    | Playwright • JUnit 5 • Testcontainers | Pirâmide de testes automatizados, testes de carga e confiabilidade   |
|  🛡️ **SecOps**  | DevSecOps • SCA/SAST • CVEs           | Auditoria de dependências, sanitização e blindagem de segurança      |
|  🐧 **SysOps**  | Linux Ubuntu • Docker Swarm • Traefik | Redes overlay, proxy reverso, systemd e infraestrutura               |
|    📊 **BI**    | PostgreSQL • SQL Analítico            | Dashboards operacionais, relatórios executivos e métricas            |
|  💰 **FinOps**  | Cloud FinOps • Multi-Cloud • TCO      | Gestão de custos, auditoria de instâncias e finanças cloud           |
| 🎫 **Suporte**  | N2/N3 • Automação Comercial • SQL     | Sustentação de incidentes, conciliação e dados fiscais               |
| 💼 **Frellas**  | Tech Recruiter • Career-Ops           | Auditoria de currículo ATS, propostas comerciais e contratos PJ      |
| 🌐 **Webmaster**| WordPress • WooCommerce • Landing     | Criação de sites, e-commerce e automação web                         |

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="mcp"></a>
## ⚡ 6. Catálogo do Servidor MCP Nativo (`jambu-mcp`)

- 🛡️ `jambu_core_validar_dod`: Valida critérios de aceite (*Definition of Done*) antes de homologar código.
- 🔍 `jambu_core_auditar_impacto`: Análise de impacto e dependências cruzadas antes de refatorações críticas.
- 🖥️ `jambu_core_status_infra`: Audita saúde de containers Docker, processos, RAM e portas ativas.
- 🧠 `jambu_core_consultar_vault`: Consulta o cofre de conhecimento, padrões e lições aprendidas.
- 📊 `jambu_core_metricas_fluxo`: Coleta métricas de vazão, conclusão de tarefas e gargalos.

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="tutoriais"></a>
## 📚 7. Trilha de Tutoriais Oficiais (Onboarding)

- 📖 **[Tutorial 01: Instalação e Setup Local do Zero](docs/tutoriais/01_instalacao_e_setup_local.md)**
- 🔌 **[Tutorial 02: Conectando o Jambu Core MCP aos seus Agentes](docs/tutoriais/02_conectando_ao_seu_agente.md)**
- 👥 **[Tutorial 03: Orquestrando o Squad de Agentes Especialistas](docs/tutoriais/03_usando_o_squad_de_especialistas.md)**
- 📱 **[Tutorial 04: Acesso Remoto no Celular Fora de Casa (100% Gratuito)](docs/tutoriais/04_acesso_remoto_celular_gratuito.md)**
- ☁️ **[Tutorial 05: Deploy na Nuvem & VPS Gratuita (24/7 com SSL Automático)](docs/tutoriais/05_deploy_nuvem_vps_gratuita.md)**

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="mobile"></a>
## 📱 8. Acesso Remoto pelo Celular (Custo Zero)

1. **Instale o Tailscale no PC:** `curl -fsSL https://tailscale.com/install.sh | sh && sudo tailscale up`
2. **Abra no Celular:** Baixe o app Tailscale e acesse `http://100.x.y.z:8090`.
3. **PWA Instalável:** Toque em *"Adicionar à tela de início"* para abrir em tela cheia.

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="quickstart"></a>
## 🚀 9. Quickstart em 3 Minutos

```bash
# 1. Clonar o repositório:
git clone https://github.com/luci-jr/jambu-core-open.git
cd jambu-core-open

# Opção A — Executar Localmente (Nativo em Go, < 20MB de RAM, sem Docker):
make build && make run-console

# Opção B — Executar com Assistente Dual-Mode (Local ou Nuvem VPS):
./deploy/setup.sh

# Executar os testes automatizados para validar sua máquina:
make test
```

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="licenca"></a>
## 📜 10. Licença Oficial

Distribuído sob a licença **MIT**. Consulte [`LICENSE`](LICENSE) para mais detalhes.

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

---

<a id="autor"></a>
## 👨‍💻 Desenvolvedor & Arquiteto

<div align="center">

### Lucivaldo Junior

**Desenvolvedor Back-end & Cloud (Go | Java | AWS)**  
*Belém do Pará — Amazônia, Brasil*

> *“Da disciplina operacional de mais de 15 anos nas cozinhas profissionais para a engenharia de software: calma sob pressão, resiliência técnica e foco em entregar sistemas sólidos, leves e escaláveis.”*

[![LinkedIn](https://img.shields.io/badge/LINKEDIN-0077B5?style=for-the-badge&logo=linkedin&logoColor=white)](https://linkedin.com/in/lucivaldojr)
&nbsp;&nbsp;
[![GitHub](https://img.shields.io/badge/GITHUB-181717?style=for-the-badge&logo=github&logoColor=white)](https://github.com/luci-jr)
&nbsp;&nbsp;
[![Portfólio](https://img.shields.io/badge/PORTFÓLIO-D97706?style=for-the-badge&logo=safari&logoColor=white)](https://portifolio.lucivaldo.cloud)

</div>

<p align="right"><a href="#readme-top">▲ Voltar ao topo</a></p>

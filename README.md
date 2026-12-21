<a id="readme-top"></a>

<div align="center">

<img src="docs/assets/jambu_core_logo.jpg" alt="Jambu Core Logo" width="140" />

# Jambu Core Open

### *Open-Source Native Go Engineering Platform, MCP Server & Specialist AI Agent Squad*

<p>
  <a href="README.md"><img src="https://img.shields.io/badge/LANG-ENGLISH-0969DA?style=for-the-badge&logo=googletranslate&logoColor=white" alt="English" /></a>
  &nbsp;
  <a href="README.pt-BR.md"><img src="https://img.shields.io/badge/LANG-PORTUGU%C3%8AS%20(BR)-24292F?style=for-the-badge&logo=googletranslate&logoColor=white" alt="Português (BR)" /></a>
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

## Quick Navigation

| Section | Focus |
| :--- | :--- |
| [Who Is This For?](#target-audience) | Solo developers, career switchers, and terminal AI users |
| [1. Origin & Open-Source Purpose](#origin) | From 15+ years in kitchens to building a Go-native agent squad |
| [2. What Is Jambu Core Open?](#what-is-it) | Overview of the pure Go MCP server and web console |
| [3. System Architecture](#architecture) | Terminal, AI client, MCP server, console, and mobile flow |
| [4. Directory Structure](#structure) | Modular layout of the repository |
| [5. Specialist Agent Squad](#squad) | Strict domain personas led by Lucy |
| [6. Native MCP Server Catalog](#mcp) | DoD validation, impact audit, infra status, and vault tools |
| [7. Tutorials](#tutorials) | Step-by-step onboarding guides (Portuguese) |
| [8. Zero-Cost Mobile Access](#mobile) | PWA remote access via Tailscale |
| [9. 3-Minute Quickstart](#quickstart) | Build, run, and test locally or in the cloud |
| [10. License](#license) | MIT License |
| [Author](#author) | Profile and links |

---

<a id="target-audience"></a>
## Who Is This For?

**Jambu Core Open** is built around **lightweight engineering discipline in native Go**, tailored for:

- **Solo Developers & Solopreneurs:** Engineers who own the entire stack — concurrent backend, databases, automated tests, infrastructure, and security — without heavy runtimes.
- **Career Switchers & Self-Taught Devs:** Anyone learning production engineering without a senior engineer sitting next to them to review code, point out root causes, and enforce design rigor.
- **Terminal AI Power Users (Claude Code, Antigravity CLI, Cursor):** Developers moving beyond ad-hoc browser prompts to a **bounded squad with strict roles, TDD, and real MCP tooling**.
- **Zero-Cost Operators:** Runs with **under 20 MB of RAM** locally or on Always Free cloud instances (Google Cloud / Oracle).

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="origin"></a>
## 1. Origin & Open-Source Purpose

This platform was born during a real **career transition** — moving from **15+ years leading high-pressure professional kitchens** into backend and cloud software engineering.

Learning Go 1.22+, Java 21 / Spring Boot 3, PostgreSQL, Docker Swarm, and AWS solo surfaces a real pain: there is no senior architect beside you to review code, catch concurrency pitfalls, or enforce clean boundaries.

Near the end of the **AWS re/Start (Escola da Nuvem)** bootcamp, seeing a classmate use Gemini directly in the terminal sparked the idea: instead of loose chat prompts in a browser, bring a disciplined, domain-scoped squad directly into the terminal — governed by **Clean Architecture**, strict **TDD**, and **Spec-Driven Development** — and rewrite the MCP server and web console in **pure Go 1.22+**.

**Jambu Core Open** is the sanitized, MIT-licensed open-source edition extracted from the private **Jambu Core** environment so other solo developers and career switchers can run the exact same lightweight stack.

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="what-is-it"></a>
## 2. What Is Jambu Core Open?

**Jambu Core Open** is an open-source engineering platform compatible with **Claude Code**, **Google Antigravity CLI**, **Cursor IDE**, **VS Code**, and **Gemini**.

Unlike Python or Node.js agent frameworks with heavy dependency trees, **Jambu Core** is built in pure Go:

- **Ultra-Lightweight (< 20 MB RAM):** Pure Go 1.22+ with millisecond startup and zero runtime bloat.
- **Single Self-Contained Binary:** The Web Console UI (Vanilla JS + Tailwind CSS) is embedded directly via `//go:embed`.
- **Native Model Context Protocol (MCP):** Exposes safe tools for DoD validation, impact analysis, infrastructure status, and local knowledge vault queries over `stdio`.
- **Disciplined Specialist Squad:** Structured agent personas with clear boundaries, TDD-first rules, and Spec-Driven workflows.
- **Automated Test Suite & CI:** Unit and concurrency tests (`go test -race`) plus `go vet` for both `jambu-mcp` and `jambu-console`, verified on GitHub Actions.
- **PWA & Free Remote Access:** Reach the console from your phone via **Tailscale** or **Cloudflare Tunnel** without opening router ports.

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="architecture"></a>
## 3. System Architecture

```text
                           ┌────────────────────────────────────────┐
                           │        DEVELOPER IN TERMINAL           │
                           │     (Linux Ubuntu • macOS • WSL2)      │
                           └──────────────────┬─────────────────────┘
                                              │
                                              ▼
                           ┌────────────────────────────────────────┐
                           │   AI CLIENT (Claude • AGY • Cursor)    │
                           │     Model Context Protocol (MCP) v3.1  │
                           └──────────────────┬─────────────────────┘
                                              │ stdio (JSON-RPC 2.0)
                                              ▼
                           ┌────────────────────────────────────────┐
                           │   JAMBU CORE MCP SERVER (PURE GO)      │
                           │         < 0.1ms • < 20MB RAM           │
                           │   • DoD Validation (Acceptance)        │
                           │   • Infrastructure Inspection          │
                           │   • Memory & Knowledge Graph Queries   │
                           └──────────────────┬─────────────────────┘
                                              │
                                              ▼
 ┌───────────────────────────┬───────────────────────────┬───────────────────────────┐
 │                           │                           │                           │
 ▼                           ▼                           ▼                           ▼
AGENT SQUAD                 JAMBU CORE WEB CONSOLE      SKILLS LIBRARY              MOBILE ACCESS 4G/5G
11 Specialist Personas      Executive Dashboard :8090   Engineering Playbooks       PWA via Tailscale
• Lucy (Tech Lead / Arch)   • Pure Go Single Binary     • Angular Signals           • Zero Cost
• Backend (Go / Java / SQL) • UI via //go:embed         • Go Concurrency            • No Port Forwarding
• Frontend (Angular / UI)   • Task & Vault Metrics      • Docker Swarm & Traefik    • Remote Telemetry
• QA (Tests / Load)         • No Node.js / No Python    • Postgres Tuning           • Pocket Control
```

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="structure"></a>
## 4. Directory Structure

```text
jambu-core-open/
├── agents/                        # Specialist squad personas
│   ├── lucy.md                    # Tech Lead, Socratic Mentor & Architect
│   ├── backend.md                 # Go 1.22+, Java 21, Spring Boot 3, Redis & PostgreSQL
│   ├── frontend.md                # Angular 21+, Signals, TypeScript & Design Systems
│   ├── sysops.md                  # Linux Ubuntu, Docker Swarm, Traefik v3 & Cloud
│   ├── qa.md                      # JUnit 5, Playwright, Testcontainers & k6
│   ├── secops.md                  # DevSecOps, SCA/SAST & CVE hardening
│   ├── suporte.md                 # N2/N3 Support, Commercial Automation & SQL
│   ├── bi.md                      # Business Intelligence & Analytical SQL
│   ├── finops.md                  # Cloud FinOps, Multi-Cloud & TCO
│   ├── frellas.md                 # Career-Ops, ATS Scoring & Proposals
│   └── webmaster.md               # CMS, WordPress, WooCommerce & Landing Pages
│
├── jambu-mcp/                     # Native MCP Server v3.1 (pure Go)
│   ├── internal/                  # config, prompts, resources & tools (+ *_test.go)
│   ├── main.go                    # stdio entrypoint
│   ├── go.mod & go.sum
│   └── Makefile
│
├── jambu-console/                 # Web Governance Console (pure Go, port 8090)
│   ├── internal/                  # auth, bridge, parser, sync, terminal, trello, updater (+ *_test.go)
│   ├── web/                       # Embedded SPA (//go:embed)
│   ├── main.go
│   ├── Dockerfile
│   └── Makefile
│
├── skills/                        # Reusable engineering skill playbooks
├── docs/                          # Onboarding tutorials & visual assets
├── deploy/                        # Docker Compose + Traefik v3 deployment templates
├── .github/workflows/ci.yml       # GitHub Actions CI (Go tests with -race & go vet)
├── .mcp.json                      # Portable MCP manifest
├── .env.example                   # Sample environment variables
├── Makefile                       # Root build & test orchestrator
└── LICENSE                        # MIT License
```

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="squad"></a>
## 5. Specialist Agent Squad

Each persona operates within a strict technical boundary to reduce context bloat and scope drift:

| Copilot | Core Stack | Focus |
| :--- | :--- | :--- |
| **Lucy** | Tech Lead & Orchestrator | Architecture governance, Socratic mentoring, P.O. & DoD |
| **Backend** | Go 1.22+ · Java 21 · Spring Boot 3 | Concurrent microservices, APIs, Redis & PostgreSQL |
| **Frontend** | Angular 21+ · Signals · Standalone | Reactive UIs without zone.js and design systems |
| **QA** | Playwright · JUnit 5 · Testcontainers | Automated test pyramid, load testing & reliability |
| **SecOps** | DevSecOps · SCA/SAST · CVEs | Dependency audits, secret hygiene & hardening |
| **SysOps** | Linux Ubuntu · Docker Swarm · Traefik | Overlay networks, reverse proxy, systemd & infra |
| **BI** | PostgreSQL · Analytical SQL | Operational dashboards & executive metrics |
| **FinOps** | Cloud FinOps · Multi-Cloud · TCO | Cost optimization & instance right-sizing |
| **Suporte** | N2/N3 · Commercial Automation · SQL | Incident triage, reconciliation & fiscal data |
| **Frellas** | Career-Ops · ATS · Proposals | Resume auditing, technical pitches & contracts |
| **Webmaster** | WordPress · WooCommerce · Landing Pages | Websites, e-commerce & web automations |

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="mcp"></a>
## 6. Native MCP Server Catalog (`jambu-mcp`)

The **Jambu Core MCP Server** implements the Model Context Protocol (`stdio`, JSON-RPC 2.0) and exposes tools directly to AI coding agents:

- `jambu_core_validar_dod`: Validates task acceptance criteria (*Definition of Done*) before shipping.
- `jambu_core_auditar_impacto`: Analyzes cross-file impact and dependencies before critical refactors.
- `jambu_core_status_infra`: Reports container health, running processes, RAM usage, and active ports.
- `jambu_core_consultar_vault`: Queries the local knowledge vault, architectural patterns, and lessons learned.
- `jambu_core_metricas_fluxo`: Collects throughput, completion rates, and workflow bottlenecks.

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="tutorials"></a>
## 7. Onboarding Tutorials

Detailed step-by-step guides (currently written in Portuguese):

- [Tutorial 01: Local Installation & Setup](docs/tutoriais/01_instalacao_e_setup_local.md)
- [Tutorial 02: Connecting Jambu Core MCP to Your AI Agent](docs/tutoriais/02_conectando_ao_seu_agente.md)
- [Tutorial 03: Orchestrating the Specialist Agent Squad](docs/tutoriais/03_usando_o_squad_de_especialistas.md)
- [Tutorial 04: Zero-Cost Mobile Access (Tailscale / Cloudflare Tunnel)](docs/tutoriais/04_acesso_remoto_celular_gratuito.md)
- [Tutorial 05: 24/7 Cloud / Free-Tier VPS Deploy with Auto SSL](docs/tutoriais/05_deploy_nuvem_vps_gratuita.md)

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="mobile"></a>
## 8. Zero-Cost Mobile Access

1. **Install Tailscale on your host:** `curl -fsSL https://tailscale.com/install.sh | sh && sudo tailscale up`
2. **Open on your phone:** Install the Tailscale app and navigate to `http://100.x.y.z:8090`.
3. **Install as PWA:** Tap *"Add to Home Screen"* in your mobile browser for full-screen access.

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="quickstart"></a>
## 9. 3-Minute Quickstart

```bash
# 1. Clone the repository
git clone https://github.com/luci-jr/jambu-core-open.git
cd jambu-core-open

# Option A — Run natively in Go (< 20 MB RAM, no Docker required)
make build && make run-console

# Option B — Run with the dual-mode setup wizard (Local or Cloud VPS)
./deploy/setup.sh

# Run the full automated test suite
make test
```

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="license"></a>
## 10. License

Distributed under the **MIT License**. See [`LICENSE`](LICENSE) for more information.

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

---

<a id="author"></a>
## Author

<div align="center">

### Lucivaldo Junior

**Backend & Cloud Software Engineer (Go | Java | AWS)**  
*Belém, Pará — Amazonia, Brazil*

> *“From 15+ years of operational discipline in professional kitchens to software engineering: calm under pressure, technical rigor, and relentless focus on shipping clean, lightweight, and reliable systems.”*

[![LinkedIn](https://img.shields.io/badge/LINKEDIN-0077B5?style=for-the-badge&logo=linkedin&logoColor=white)](https://linkedin.com/in/lucivaldojr)
&nbsp;&nbsp;
[![GitHub](https://img.shields.io/badge/GITHUB-181717?style=for-the-badge&logo=github&logoColor=white)](https://github.com/luci-jr)
&nbsp;&nbsp;
[![Portfolio](https://img.shields.io/badge/PORTFOLIO-D97706?style=for-the-badge&logo=safari&logoColor=white)](https://portifolio.lucivaldo.cloud)

</div>

<p align="right"><a href="#readme-top">▲ Back to top</a></p>

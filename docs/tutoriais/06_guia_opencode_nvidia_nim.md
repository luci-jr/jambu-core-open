---
tipo: tutorial
projeto: jambu-core
status: ativo
tags: [opencode, nvidia, nemotron, contingencia, mcp]
data: 2026-12-15
relacionados: ["[[MOC_JAMBU]]", "[[contingencia_opencode_nemotron]]"]
---

# ⚛️ Guia Completo: OpenCode + API Gratuita (NVIDIA NIM / Nemotron 3 Ultra)

Este guia mostra como instalar o **OpenCode** do zero, gerar uma chave de API gratuita na **NVIDIA NIM**, configurar o modelo **Nemotron 3 Ultra 550B** e conectar ao servidor **Jambu MCP**.

---

## 1. Instalação do OpenCode (Linux)

No terminal, execute o instalador oficial:
```bash
curl -fsSL https://opencode.ai/install | bash
```

Adicione o binário ao `PATH` no `~/.zshrc` (ou `~/.bashrc`), caso o instalador não tenha feito automaticamente:
```bash
export PATH="$HOME/.opencode/bin:$PATH"
```

Recarregue o shell e valide a instalação:
```bash
source ~/.zshrc
opencode --version
```

---

## 2. Criando a Chave de API Gratuita (NVIDIA NIM)

A NVIDIA disponibiliza créditos gratuitos para desenvolvedores testarem modelos via API compatível com OpenAI (`integrate.api.nvidia.com/v1`), incluindo o **Nemotron 3 Ultra 550B**.

1. Acesse [https://build.nvidia.com/](https://build.nvidia.com/) e faça login (ou crie uma conta gratuita).
2. Busque pelo modelo **`nvidia/nemotron-3-ultra-550b-a55b`** (ou outro modelo disponível no catálogo).
3. Clique em **Get API Key** → **Generate Key**.
4. Copie a chave gerada (começa com `nvapi-...`).
   > **Segurança:** nunca commite a chave `nvapi-...` no Git. Guarde-a apenas no arquivo local `~/.config/opencode/opencode.json` ou em variável de ambiente.

---

## 3. Configurando o Provedor e o Modelo Gratuito

Crie ou edite o arquivo global `~/.config/opencode/opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "model": "nvidia-nim/nvidia/nemotron-3-ultra-550b-a55b",
  "provider": {
    "nvidia-nim": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "NVIDIA NIM Custom",
      "options": {
        "baseURL": "https://integrate.api.nvidia.com/v1",
        "apiKey": "PREENCHER_SUA_CHAVE_NVAPI"
      },
      "models": {
        "nvidia/nemotron-3-ultra-550b-a55b": {
          "name": "Nemotron 3 Ultra 550B (1M)",
          "limit": {
            "context": 1000000,
            "output": 16384
          }
        }
      }
    }
  },
  "mcp": {
    "jambu-core": {
      "command": "/home/lucivaldo-junior/Documentos/GitHub/projetos/jambu-core/jambu-mcp/jambu-mcp",
      "args": [],
      "env": {}
    }
  }
}
```

### Como trocar ou adicionar outro modelo gratuito no futuro
- **Outro modelo na NVIDIA NIM:** basta adicionar uma nova entrada dentro de `"models"` usando o ID exato de `build.nvidia.com` e selecionar com `/models` dentro do OpenCode.
- **Outro provedor gratuito (ex.: Groq, OpenRouter free tier, Google AI Studio):** adicione outro bloco dentro de `"provider"` com `"npm": "@ai-sdk/openai-compatible"`, o `baseURL` do provedor e a respectiva `apiKey`.

---

## 4. Integração com o Jambu Core (Agente Lucy + MCP)

Na raiz do repositório `jambu-core`, o arquivo `opencode.json` já define:
- `"default_agent": "lucy"`
- Servidor MCP local `jambu-core` (`jambu-mcp/jambu-mcp`) com todas as ferramentas `jambu_core_*`
- Instruções operacionais da Lucy

Além disso, o symlink `~/.config/opencode/AGENTS.md` aponta para `agentes/JAMBU_GLOBAL.md`, garantindo que as diretrizes do ecossistema sejam carregadas automaticamente.

Para garantir que o binário MCP local esteja compilado e atualizado:
```bash
cd ~/Documentos/GitHub/projetos/jambu-core/jambu-mcp
go build -ldflags="-s -w" -o jambu-mcp ./main.go
```

---

## 5. Como Usar no Dia a Dia (Plano de Contingência)

Execute de qualquer diretório:
```bash
opencode-lucy
```

Atalhos principais dentro da interface TUI do OpenCode:
| Comando | Função |
| :--- | :--- |
| `/models` | Lista e alterna entre os modelos configurados |
| `/agents` | Lista e seleciona o agente ativo (`lucy`) |
| `/compact` | Resume o histórico da conversa para economizar contexto |
| `/exit` ou `Ctrl+C` (2x) | Encerra a sessão do OpenCode |

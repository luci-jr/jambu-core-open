# 🔌 Tutorial 02: Conectando o Jambu Core MCP aos seus Agentes de IA

O **Jambu Core MCP Server** implementa o protocolo oficial **Model Context Protocol (MCP)**, permitindo que LLMs e assistentes de código utilizem as ferramentas de governança, auditoria de DoD, status de infraestrutura e memória do Jambu Core de forma nativa e determinística.

Neste guia, você aprenderá a plugar o Jambu Core no **Claude Code**, **Antigravity CLI (AGY)**, **Cursor** e **Claude Desktop**.

---

## 🛠️ 1. Onde está o binário do MCP?

Após executar `make build` na raiz do projeto, o executável do MCP estará disponível em:
```text
./bin/jambu-mcp
```

O servidor se comunica via **`stdio`** (Standard Input/Output) de acordo com o padrão aberto MCP.

---

## 🤖 2. Configurando no Claude Code (Terminal CLI)

Para conectar o Jambu Core ao **Anthropic Claude Code**:

Execute o comando de registro direto no terminal:
```bash
claude mcp add jambu-core -- ./bin/jambu-mcp
```

Ou edite manualmente o arquivo de configuração `~/.claude/config.json`:
```json
{
  "mcpServers": {
    "jambu-core": {
      "command": "/caminho/absoluto/jambu-core-open/bin/jambu-mcp",
      "args": []
    }
  }
}
```

---

## ⚛️ 3. Configurando no Antigravity CLI (AGY) / Gemini

No Antigravity CLI ou IDE, o Jambu Core já vem pré-configurado no arquivo `.mcp.json` na raiz do repositório:

```json
{
  "mcpServers": {
    "jambu-core": {
      "type": "stdio",
      "command": "./bin/jambu-mcp",
      "args": []
    }
  }
}
```

Basta abrir o projeto no Antigravity que o servidor será inicializado automaticamente.

---

## 💻 4. Configurando no Cursor IDE

1. Abra as configurações do Cursor: `Settings` -> `Features` -> `MCP`.
2. Clique em **+ Add New MCP Server**.
3. Preencha os campos:
   * **Name:** `jambu-core`
   * **Type:** `command`
   * **Command:** `/caminho/absoluto/jambu-core-open/bin/jambu-mcp`
4. Clique em **Save**. O indicador ficará verde indicando que as ferramentas foram carregadas.

---

## 🖥️ 5. Configurando no Claude Desktop

No arquivo `claude_desktop_config.json`:
* **Linux:** `~/.config/Claude/claude_desktop_config.json`
* **macOS:** `~/Library/Application Support/Claude/claude_desktop_config.json`
* **Windows:** `%APPDATA%\Claude\claude_desktop_config.json`

Adicione a seção:
```json
{
  "mcpServers": {
    "jambu-core": {
      "command": "/caminho/absoluto/jambu-core-open/bin/jambu-mcp",
      "args": []
    }
  }
}
```

Reinicie o Claude Desktop. Você verá o ícone de martelo (Tools) com as ferramentas do Jambu Core ativas.

---

## 🧰 6. Quais ferramentas o Jambu Core MCP disponibiliza?

Ao plugar o Jambu Core, seu agente ganha superpoderes de engenharia:

| Ferramenta | Descrição |
| :--- | :--- |
| `jambu_core_status_sistema` | Inspeciona CPU, RAM, uptime e integridade do runtime Go. |
| `jambu_core_validar_dod` | Audita se uma entrega de código atende 100% aos critérios de aceite (*Definition of Done*). |
| `jambu_core_auditar_comando`| Analisa comandos de terminal antes de executá-los para evitar riscos de segurança. |
| `jambu_core_listar_adrs` | Consulta o índice de Architecture Decision Records do projeto. |
| `jambu_core_obter_estado_tarefa` | Lê as tarefas em andamento e concluídas diretamente do Markdown. |

---

## 🧪 7. Testando a Conexão

Abra seu agente (Claude Code, Cursor ou Antigravity) e envie o seguinte prompt de teste:

> *"Use a ferramenta jambu_core_status_sistema para checar a saúde do runtime e me mostre o resultado."*

O agente acionará a ferramenta do Jambu Core e responderá com o consumo de memória e integridade do sistema em tempo real!

*(Insira aqui o print do teste no chat: `docs/assets/screenshot_mcp_claude.png`)*


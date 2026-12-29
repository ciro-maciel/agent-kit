# Agent Kit

**Ferramentas gratuitas para o seu agente, sem cadastro.** Ler páginas da web em Markdown, desenhar gráficos, criar MP3 e favicon, comparar fusos horários e achar o livro certo sobre IA no trabalho.

Por [Ciro Cesar Maciel](https://ciromaciel.click?ref=oss-agent-kit). A documentação está em [ciromaciel.click/developers](https://ciromaciel.click/developers?ref=oss-agent-kit).

## Instale as skills

Funciona no Claude Code, no Cursor, no Codex e em qualquer agente que leia skills:

```bash
npx skills add ciro-maciel/agent-kit
```

| Skill | Peça assim |
|---|---|
| [read-web-page](skills/read-web-page/SKILL.md) | "Leia este link e me diga o que importa" |
| [draw-chart](skills/draw-chart/SKILL.md) | "Faça um gráfico de barras desta tabela" |
| [text-to-speech-portuguese](skills/text-to-speech-portuguese/SKILL.md) | "Transforme este texto em um MP3" |
| [make-favicon](skills/make-favicon/SKILL.md) | "Meu site está sem ícone na aba" |
| [compare-time-zones](skills/compare-time-zones/SKILL.md) | "Um bom horário para uma chamada entre São Paulo e Lisboa" |
| [choose-ai-book-portuguese](skills/choose-ai-book-portuguese/SKILL.md) | "Um livro para um contador aprender IA" |

## Ou instale o plugin inteiro no Claude Code

```
/plugin marketplace add ciro-maciel/agent-kit
/plugin install agent-kit@agent-kit
```

Ele traz as skills e os dois servidores MCP. O `plugin.json` da raiz segue o formato [Agent Plugins](https://agent-plugins.org/specification), para outros clientes.

## Ou conecte só os servidores MCP

| Servidor | Endereço |
|---|---|
| Ferramentas | `https://mcp.tools.ciromaciel.click/mcp` |
| Site e documentação | `https://api.ciromaciel.click/docs/mcp` |

## Ou chame do seu código

Sem chave e sem dependências.

**JavaScript**

```bash
npm install @ciromaciel/api
```

```js
import { createClient } from '@ciromaciel/api'

const api = createClient()
const { pages } = await api.convertPageToMarkdown({ url: 'https://example.com' })
```

**Go**

```bash
go get github.com/ciro-maciel/agent-kit/clients/go
```

```go
api := ciromaciel.New()
var page struct{ Pages []struct{ Markdown string } }
err := api.ConvertPageToMarkdown(ctx, map[string]any{"url": "https://example.com"}, &page)
```

**Python**

```bash
pip install "git+https://github.com/ciro-maciel/agent-kit#subdirectory=clients/python"
```

```python
from ciromaciel import Client

page = Client().convert_page_to_markdown(url="https://example.com")
```

## Licença

MIT. Os serviços por trás são mantidos pelo Ciro, de graça, sob os [termos do site](https://ciromaciel.click/legal/terms).

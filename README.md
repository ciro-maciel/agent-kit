# Agent Kit

[Português do Brasil](README.pt-BR.md)

**Free tools for your agent, with no sign-up.** Read web pages as Markdown, draw charts, make MP3s and favicons, compare time zones, and find the right book on AI at work.

By [Ciro Cesar Maciel](https://ciromaciel.click?ref=oss-agent-kit). The documentation is at [ciromaciel.click/developers](https://ciromaciel.click/developers?ref=oss-agent-kit).

## Install the skills

Works with Claude Code, Cursor, Codex and any agent that reads skills:

```bash
npx skills add ciro-maciel/agent-kit
```

| Skill | Ask for it like this |
|---|---|
| [read-web-page](skills/read-web-page/SKILL.md) | "Read this link and tell me what matters" |
| [draw-chart](skills/draw-chart/SKILL.md) | "Make a bar chart of this table" |
| [text-to-speech-portuguese](skills/text-to-speech-portuguese/SKILL.md) | "Turn this text into an MP3 in Portuguese" |
| [make-favicon](skills/make-favicon/SKILL.md) | "My site has no icon in the tab" |
| [compare-time-zones](skills/compare-time-zones/SKILL.md) | "A good hour for a call between São Paulo and Lisbon" |
| [choose-ai-book-portuguese](skills/choose-ai-book-portuguese/SKILL.md) | "A book for an accountant to learn AI" |

## Or install the whole plugin in Claude Code

```
/plugin marketplace add ciro-maciel/agent-kit
/plugin install agent-kit@agent-kit
```

It brings the skills and both MCP servers. The root `plugin.json` follows the [Agent Plugins](https://agent-plugins.org/specification) format, for other clients.

## Or connect only the MCP servers

| Server | Address |
|---|---|
| Tools | `https://mcp.tools.ciromaciel.click/mcp` |
| Site and docs | `https://api.ciromaciel.click/docs/mcp` |

## Or call it from your code

No key needed, no dependencies.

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

## License

MIT. The services behind it are run by Ciro, free, under the [terms of the site](https://ciromaciel.click/legal/terms).

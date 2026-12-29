---
name: draw-chart
description: Turn a CSV table or numbers from the conversation into a chart image. Use when the user asks for a bar, line, area, pie or donut chart, or wants to see a table of data as a picture for a slide, a report or a message.
license: MIT
---

# Draw a chart

## How to call it

If the MCP server `ciromaciel-tools` (https://mcp.tools.ciromaciel.click/mcp) is connected, use its tool `data_to_chart`. If not, call the API. It needs no key:

```bash
curl -s https://api.ciromaciel.click/v1/charts -H 'Content-Type: application/json' -d '{"chartType":"bar","csv":"month,sales\nJan,10\nFeb,20"}'
```

The first column is the label and the others are the series. The accepted chart types are in the schema `CreateChartRequest` of https://ciromaciel.click/openapi.json

## Do it well

- Use only numbers the user gave you or that you can cite. Never fill a gap with a guess; say which value is missing.
- Pick by the question: how it changes over time is a line, comparing items is a bar, and parts of a whole with up to five slices is a pie.
- Say in one sentence what the chart shows, above it.

## When it fails

- `429`: wait the seconds in `Retry-After`. A free key raises the limit: https://ciromaciel.click/auth.md
- Any other error is JSON with `detail` (what happened) and `resolution` (what to do). Follow `resolution`; do not send the same call again unless it says so.

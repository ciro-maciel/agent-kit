---
name: make-favicon
description: Create a complete favicon set (SVG that adapts to dark mode, ICO and PNGs) from initials or an emoji. Use when a site has no icon in the browser tab, or the user asks for a favicon, an app icon or an apple-touch-icon.
license: MIT
---

# Make a favicon

## How to call it

If the MCP server `ciromaciel-tools` (https://mcp.tools.ciromaciel.click/mcp) is connected, use its tool `generate_favicon`. If not, call the API. It needs no key:

```bash
curl -s https://api.ciromaciel.click/v1/favicons -H 'Content-Type: application/json' -d '{"mode":"text","text":"CM"}'
```

## Do it well

- One or two letters read well at 16 pixels; three do not.
- Put the files at the root of the site and add the tags to the `<head>`. Then open the site and look at the tab: browsers keep the old icon for a while, so reload without cache.

## When it fails

- `429`: wait the seconds in `Retry-After`. A free key raises the limit: https://ciromaciel.click/auth.md
- Any other error is JSON with `detail` (what happened) and `resolution` (what to do). Follow `resolution`; do not send the same call again unless it says so.

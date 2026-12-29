---
name: text-to-speech-portuguese
description: Read a text aloud as an MP3, with natural Brazilian Portuguese voices. Use when the user wants an audio version of a text, a narration for a video or a lesson, or to listen instead of read.
license: MIT
---

# Text to speech in Portuguese

## How to call it

If the MCP server `ciromaciel-tools` (https://mcp.tools.ciromaciel.click/mcp) is connected, use its tool `text_to_speech`. If not, call the API. It needs no key:

```bash
curl -s https://api.ciromaciel.click/v1/speeches -H 'Content-Type: application/json' -d '{"text":"Olá! Este é um teste.","voice":"rafael"}'
```

The API answers `202` with a job. Read the address in `Location` every two seconds until `status` is `succeeded` or `failed`. The address of the MP3 is in the result.

## Do it well

- Write numbers, acronyms and symbols the way they are spoken: "vinte e cinco reais", not "R$ 25".
- Show the text to the user before a long narration: hearing a mistake costs more than reading it.
- The voices are generated. Do not use one to pass for a real person.

## When it fails

- `429`: wait the seconds in `Retry-After`. A free key raises the limit: https://ciromaciel.click/auth.md
- Any other error is JSON with `detail` (what happened) and `resolution` (what to do). Follow `resolution`; do not send the same call again unless it says so.

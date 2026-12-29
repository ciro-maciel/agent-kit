---
name: compare-time-zones
description: Show the same moment in several cities, with daylight saving already counted, to find an hour that works for everyone. Use when the user schedules a call across countries or asks what time it is somewhere.
license: MIT
---

# Compare time zones

## How to call it

If the MCP server `ciromaciel-tools` (https://mcp.tools.ciromaciel.click/mcp) is connected, use its tool `compare_timezones`. If not, call the API. It needs no key:

```bash
curl -s https://api.ciromaciel.click/v1/timezone-comparisons -H 'Content-Type: application/json' -d '{"zones":["America/Sao_Paulo","Europe/Lisbon"],"date":"2027-01-05","hour":10}'
```

Zones are IANA names, such as `America/Sao_Paulo`. `hour` is in the first zone.

## Do it well

- Always send the date of the meeting. The difference between two cities changes during the year.
- Answer with the hour in each city and the weekday, because it may be the next day in one of them.

## When it fails

- `429`: wait the seconds in `Retry-After`. A free key raises the limit: https://ciromaciel.click/auth.md
- Any other error is JSON with `detail` (what happened) and `resolution` (what to do). Follow `resolution`; do not send the same call again unless it says so.

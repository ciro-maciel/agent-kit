# @ciromaciel/api

The free API of [ciromaciel.click](https://ciromaciel.click/developers) in JavaScript. No key, no dependencies. Node 18+, Bun, Deno and browsers.

```js
import { createClient } from '@ciromaciel/api'

const api = createClient()
const { pages } = await api.convertPageToMarkdown({ url: 'https://example.com' })

// A speech is a job; this waits for it
const job = await api.waitForJob(await api.createSpeech({ text: 'Olá!', voice: 'rafael' }))
```

`createClient({ isKeyed: true })` gets a free key by itself, which raises the limit from 60 to 300 requests a minute. `createClient({ isSandbox: true })` returns fixed examples, for tests.

An error is an `ApiError` with `status`, `code`, `message` and `resolution`, which says what to do next.

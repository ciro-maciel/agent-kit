import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ApiError, createClient } from './index.js'

const sandbox = createClient({ isSandbox: true })

test('every POST has an example in the sandbox', async () => {
    for (const name of ['createPassword', 'compareTimezones', 'createChart', 'createFavicon', 'createBackground', 'createMindmap', 'convertPageToMarkdown', 'createSpeech', 'runBatch']) assert.equal(typeof (await sandbox[name]({})), 'object', name)
})

test('a refused call says what to do next', async () => {
    await assert.rejects(createClient().convertPageToMarkdown({}), error => error instanceof ApiError && error.status === 400 && error.code === 'invalid_input' && Boolean(error.resolution))
})

test('a keyed client registers once and reads its use', async () => {
    const calls = []
    const api = createClient({ isKeyed: true, fetch: (url, options) => (calls.push(url), fetch(url, options)) })
    await api.getUsage()
    await api.getUsage()
    assert.equal(calls.filter(url => url.endsWith('/agent/identity')).length, 1)
    assert.equal(calls.filter(url => url.endsWith('/oauth2/token')).length, 1)
})

test('waiting for a job stops when it ends, and at the timeout', async () => {
    const answers = ['running', 'succeeded']
    const api = createClient({ fetch: async () => Response.json({ id: 'j', status: answers.shift() ?? 'running' }) })
    assert.equal((await api.waitForJob({ id: 'j', status: 'queued' }, { interval: 1 })).status, 'succeeded')
    await assert.rejects(api.waitForJob({ id: 'j', status: 'queued' }, { interval: 1, timeout: 10 }), { code: 'timeout' })
})

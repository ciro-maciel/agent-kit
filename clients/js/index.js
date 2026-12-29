/** Client for https://api.ciromaciel.click. The contract: https://ciromaciel.click/openapi.json */
const HOST = 'https://api.ciromaciel.click'
const JWT_BEARER = 'urn:ietf:params:oauth:grant-type:jwt-bearer'
const sleep = milliseconds => new Promise(resolve => setTimeout(resolve, milliseconds))

export class ApiError extends Error {
    constructor(status, problem = {}) {
        super(problem.detail ?? problem.error_description ?? `The API answered ${status}`)
        this.name = 'ApiError'
        this.status = status
        this.code = problem.code ?? problem.error ?? 'unknown'
        this.resolution = problem.resolution ?? null
    }
}

export function createClient({ isKeyed = false, isSandbox = false, host = HOST, fetch = globalThis.fetch } = {}) {
    const base = isSandbox ? `${host}/sandbox` : host
    let assertion = null
    let token = null // { value, expiresAt }

    async function send(url, options) {
        const response = await fetch(url, options)
        const body = await response.json().catch(() => ({}))
        if (!response.ok) throw new ApiError(response.status, body)
        return body
    }

    /** A free key: registered once per client, exchanged again a minute before it expires. */
    async function accessToken() {
        if (token && token.expiresAt > Date.now()) return token.value
        if (!assertion) {
            const registration = await send(`${host}/agent/identity`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: '{"type":"anonymous"}' })
            assertion = registration.identity_assertion
        }
        const answer = await send(`${host}/oauth2/token`, { method: 'POST', body: new URLSearchParams({ grant_type: JWT_BEARER, assertion }) })
        token = { value: answer.access_token, expiresAt: Date.now() + (answer.expires_in - 60) * 1000 }
        return token.value
    }

    async function call(method, path, { body, query, idempotencyKey } = {}) {
        const search = new URLSearchParams(Object.entries(query ?? {}).filter(([, value]) => value != null)).toString()
        const headers = { accept: 'application/json' }
        if (body) headers['content-type'] = 'application/json'
        if (idempotencyKey) headers['idempotency-key'] = idempotencyKey
        if (isKeyed) headers.authorization = `Bearer ${await accessToken()}`
        return send(`${base}${path}${search ? `?${search}` : ''}`, { method, headers, body: body && JSON.stringify(body) })
    }

    const post = path => (body, options) => call('POST', path, { ...options, body })
    const get = path => query => call('GET', path, { query })

    return {
        call,
        createPassword: (body = {}, options) => call('POST', '/v1/passwords', { ...options, body }),
        compareTimezones: post('/v1/timezone-comparisons'),
        createChart: post('/v1/charts'),
        createFavicon: post('/v1/favicons'),
        createBackground: post('/v1/backgrounds'),
        createMindmap: post('/v1/mindmaps'),
        convertPageToMarkdown: post('/v1/markdown'),
        createSpeech: post('/v1/speeches'),
        runBatch: post('/v1/batch'),
        getJob: id => call('GET', `/v1/jobs/${encodeURIComponent(id)}`),
        listTools: get('/v1/tools'),
        listBooks: get('/v1/books'),
        getBook: slug => call('GET', `/v1/books/${encodeURIComponent(slug)}`),
        searchSite: get('/v1/search'),
        getUsage: get('/v1/usage'),
        /** Reads a job until it ends. A failed job is returned, not thrown: its `status` says so. */
        async waitForJob(job, { timeout = 120_000, interval = 2_000 } = {}) {
            const deadline = Date.now() + timeout
            let current = job
            while (!['succeeded', 'failed'].includes(current.status)) {
                if (Date.now() > deadline) throw new ApiError(0, { code: 'timeout', detail: `The job ${current.id} did not end in ${timeout / 1000} seconds.`, resolution: 'Read it again later with getJob.' })
                await sleep(interval)
                current = await this.getJob(current.id)
            }
            return current
        },
    }
}

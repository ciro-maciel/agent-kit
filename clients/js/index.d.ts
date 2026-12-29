export class ApiError extends Error {
    status: number
    code: string
    resolution: string | null
}

export interface ClientOptions {
    /** Get a free key by itself: 300 requests a minute instead of 60. */
    isKeyed?: boolean
    /** Fixed examples; nothing runs. */
    isSandbox?: boolean
    host?: string
    fetch?: typeof fetch
}

export interface CallOptions {
    /** The same key with the same body gives back the first answer for 24 hours. */
    idempotencyKey?: string
}

export interface Page {
    limit?: number
    cursor?: string
}

export interface Job {
    id: string
    status: string
    [field: string]: unknown
}

type Answer = Promise<Record<string, any>>
type Post = (body: Record<string, unknown>, options?: CallOptions) => Answer

export interface Client {
    call(method: string, path: string, options?: CallOptions & { body?: unknown; query?: Record<string, unknown> }): Answer
    createPassword(body?: { length?: number; numbers?: boolean; symbols?: boolean }, options?: CallOptions): Answer
    compareTimezones: Post
    createChart: Post
    createFavicon: Post
    createBackground: Post
    createMindmap: Post
    convertPageToMarkdown: Post
    createSpeech(body: { text: string; voice?: string; [field: string]: unknown }, options?: CallOptions): Promise<Job>
    runBatch: Post
    getJob(id: string): Promise<Job>
    listTools(query?: Page): Answer
    listBooks(query?: Page & { level?: number }): Answer
    getBook(slug: string): Answer
    searchSite(query: Page & { q: string; kind?: string }): Answer
    getUsage(): Answer
    waitForJob(job: Job, options?: { timeout?: number; interval?: number }): Promise<Job>
}

export function createClient(options?: ClientOptions): Client

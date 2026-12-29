/** The files an agent installs have to be right before they are published: names, descriptions, versions, JSON. */
import { readFileSync, readdirSync } from 'node:fs'

const root = new URL('../', import.meta.url)
const text = path => readFileSync(new URL(path, root), 'utf8')
const json = path => JSON.parse(text(path))
const problems = []

const versions = ['plugin.json', '.claude-plugin/plugin.json', 'clients/js/package.json'].map(path => [path, json(path).version])
if (new Set(versions.map(([, version]) => version)).size > 1) problems.push(`the versions differ: ${versions.map(pair => pair.join(' ')).join(', ')}`)
if (!text('clients/python/pyproject.toml').includes(`version = "${versions[0][1]}"`)) problems.push('the Python version differs')

const addresses = path => Object.values(json(path).mcpServers).map(server => server.url).sort().join()
if (addresses('mcp.json') !== addresses('.mcp.json')) problems.push('mcp.json and .mcp.json point to different servers')

for (const name of readdirSync(new URL('skills/', root))) {
    const skill = text(`skills/${name}/SKILL.md`)
    const [, front = '', body = ''] = skill.match(/^---\n([\s\S]*?)\n---\n([\s\S]*)$/) ?? []
    const field = key => front.match(new RegExp(`^${key}: (.+)$`, 'm'))?.[1]
    if (field('name') !== name) problems.push(`${name}: the name in the file is ${field('name')}`)
    const description = field('description') ?? ''
    if (description.length < 40 || description.length > 1024 || !/Use when/.test(description)) problems.push(`${name}: the description has to say what it does and "Use when", in 40 to 1024 characters`)
    if (!/^# /m.test(body) || (body.match(/^```/gm) ?? []).length % 2) problems.push(`${name}: no heading, or an open code block`)
    if (!text('README.md').includes(`skills/${name}/SKILL.md`)) problems.push(`${name}: missing from the README`)
}

if (problems.length) {
    console.error(problems.map(line => `✗ ${line}`).join('\n'))
    process.exit(1)
}
console.log('✓ plugin, servers, skills and versions agree')

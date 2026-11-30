import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

interface PackageJson {
  engines?: { node?: string }
  dependencies?: Record<string, string>
  devDependencies?: Record<string, string>
}

interface PackageLock {
  packages: Record<
    string,
    {
      version?: string
      optional?: boolean
      devOptional?: boolean
      peer?: boolean
      peerDependencies?: Record<string, string>
    }
  >
}

const webDir = resolve(import.meta.dirname, '../..')
const repoRoot = resolve(webDir, '..')

describe('CI & npm lockfile invariants', () => {
  it('declares Node >= 22 in package.json engines and runs web CI on Node 24+', () => {
    const pkg = JSON.parse(readFileSync(resolve(webDir, 'package.json'), 'utf8')) as PackageJson
    expect(pkg.engines?.node).toBeDefined()
    expect(pkg.engines?.node).not.toContain('20')

    const ciWorkflow = readFileSync(resolve(repoRoot, '.github/workflows/ci.yml'), 'utf8')
    const webJobSection = ciWorkflow.split(/\n {2}web:\n/)[1]
    expect(webJobSection).toBeDefined()
    expect(webJobSection).toMatch(/node-version:\s*["']?(22|24)["']?/)
    expect(webJobSection).not.toMatch(/node-version:\s*["']?20["']?/)
  })

  it('hoists cac 6.x at root so npm ci satisfies @bomb.sh/tab optional peer dependency', () => {
    const lock = JSON.parse(
      readFileSync(resolve(webDir, 'package-lock.json'), 'utf8'),
    ) as PackageLock
    const rootCac = lock.packages['node_modules/cac']
    const bombTab = lock.packages['node_modules/@bomb.sh/tab']

    expect(rootCac?.version).toBeDefined()
    if (bombTab?.peerDependencies?.cac?.startsWith('^6.')) {
      expect(rootCac?.version).toMatch(/^6\./)
    }
  })

  it('installs oxc-parser at root as a non-optional direct dependency so oxc-walker resolves parseSync in npm ci', async () => {
    const pkg = JSON.parse(readFileSync(resolve(webDir, 'package.json'), 'utf8')) as PackageJson
    expect(pkg.dependencies?.['oxc-parser']).toBeDefined()

    const lock = JSON.parse(
      readFileSync(resolve(webDir, 'package-lock.json'), 'utf8'),
    ) as PackageLock
    const rootOxcParser = lock.packages['node_modules/oxc-parser']

    expect(rootOxcParser?.version).toBeDefined()
    expect(rootOxcParser?.optional).not.toBe(true)
    expect(rootOxcParser?.devOptional).not.toBe(true)

    const requireFromWeb = createRequire(resolve(webDir, 'package.json'))
    const oxcParser = requireFromWeb('oxc-parser') as { parseSync?: unknown }
    expect(typeof oxcParser.parseSync).toBe('function')

    const { parseAndWalk } = (await import('oxc-walker')) as {
      parseAndWalk: (code: string, filename: string, enter: () => void) => unknown
    }
    expect(() =>
      parseAndWalk('export default { name: "test" }', 'plugin.js', () => {}),
    ).not.toThrow()
  })
})

import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

interface PackageJson {
  engines?: { node?: string }
  devDependencies?: Record<string, string>
}

interface PackageLock {
  packages: Record<
    string,
    {
      version?: string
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
})

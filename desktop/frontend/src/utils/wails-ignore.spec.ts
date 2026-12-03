import { describe, expect, it } from 'vitest'
import eslintConfigRaw from '../../eslint.config.mjs?raw'

describe('Wails generated bindings lint/ignore invariants', () => {
  it('ignores Wails auto-generated wailsjs directory and generated artifacts in ESLint config', () => {
    expect(eslintConfigRaw).toContain("'wailsjs/**'")
    expect(eslintConfigRaw).toContain("'src/types/api.d.ts'")
    expect(eslintConfigRaw).toContain("'dist/**'")
  })
})

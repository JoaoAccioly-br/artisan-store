import { defineConfig, devices } from '@playwright/test'

const isLiveApi = process.env.PLAYWRIGHT_LIVE_API === '1'
const defaultPort = isLiveApi ? '3000' : '3100'
const baseURL = process.env.PLAYWRIGHT_BASE_URL || `http://127.0.0.1:${defaultPort}`
const useExternalServer = Boolean(process.env.PLAYWRIGHT_BASE_URL)

export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: 'list',
  use: {
    baseURL,
    trace: 'on-first-retry',
    locale: 'pt-BR',
    timezoneId: 'America/Sao_Paulo',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  webServer: useExternalServer
    ? undefined
    : {
        command: `npm run dev -- --host 127.0.0.1 --port ${defaultPort}`,
        url: baseURL,
        reuseExistingServer: isLiveApi && !process.env.CI,
        timeout: 120_000,
        env: isLiveApi
          ? process.env
          : {
              ...process.env,
              // Isola o SSR do E2E mockado de qualquer Go API local rodando em :8080.
              NUXT_API_BASE_INTERNAL: 'http://127.0.0.1:1',
              NUXT_PUBLIC_API_BASE: 'http://127.0.0.1:8080',
            },
      },
})

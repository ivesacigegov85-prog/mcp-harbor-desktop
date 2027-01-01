import { defineConfig } from '@playwright/test'
export default defineConfig({
  testDir: './tests',
  workers: 1,
  retries: 0,
  timeout: 180_000,
  expect: { timeout: 12_000 },
  reporter: 'list',
  use: {
    actionTimeout: 18_000,
    baseURL: 'http://127.0.0.1:39194',
    viewport: { width: 1360, height: 872 },
    channel: process.env.HARBOR_BROWSER || undefined,
    colorScheme: 'light',
    locale: 'zh-CN',
    reducedMotion: 'reduce',
    screenshot: 'only-on-failure',
  },
  webServer: {
    command: process.platform === 'win32' ? 'build\\harness.exe' : './build/harness',
    url: 'http://127.0.0.1:39194/',
    timeout: 30_000,
    reuseExistingServer: false,
  },
})

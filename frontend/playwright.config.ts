import { defineConfig, devices } from '@playwright/test'
import path from 'node:path'

// Runs against the real stack (speech models + Go API + Claude CLI + Vite), started by ../init.sh.
const fakeMic = path.resolve(import.meta.dirname, 'e2e/fixtures/learner-hello.wav')

export default defineConfig({
  testDir: './e2e',
  timeout: 180_000,
  expect: { timeout: 120_000 },
  workers: 1, // one speech model instance: keep requests sequential
  reporter: [
    ['list'],
    ['json', { outputFile: 'e2e/results/latest.json' }],
    ['html', { outputFolder: 'e2e/results/html', open: 'never' }],
  ],
  use: {
    baseURL: 'http://localhost:5173',
    trace: 'retain-on-failure',
    permissions: ['microphone'],
  },
  projects: [
    {
      name: 'chromium-fake-mic',
      use: {
        ...devices['Desktop Chrome'],
        launchOptions: {
          args: [
            '--use-fake-ui-for-media-stream',
            '--use-fake-device-for-media-stream',
            `--use-file-for-fake-audio-capture=${fakeMic}`,
            '--autoplay-policy=no-user-gesture-required',
          ],
        },
      },
    },
  ],
  webServer: {
    // Own database so test runs never add sessions to the learner's data/speak.db (path is relative to backend/).
    command: 'cd .. && DB_PATH=../data/e2e.db ./init.sh',
    url: 'http://localhost:5173/api/health',
    reuseExistingServer: true,
    timeout: 600_000,
  },
})

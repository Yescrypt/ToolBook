// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { defineConfig, devices } from '@playwright/test';

const port = process.env.TOOLBOOK_E2E_PORT ?? '7799';
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: './e2e',
  globalSetup: './e2e/global-setup.ts',
  timeout: 30_000,
  expect: { timeout: 7_000 },
  workers: 1,
  use: {
    baseURL,
    trace: 'on-first-retry',
    launchOptions: { executablePath: process.env.TOOLBOOK_E2E_CHROMIUM },
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    cwd: '..',
    command: [
      'set -e',
      'make build',
      'fixture_dir=$(mktemp -d "${TMPDIR:-/tmp}/toolbook-e2e.XXXXXX")',
      'trap \'rm -rf -- "$fixture_dir"\' EXIT',
      './toolbook serve --port "$TOOLBOOK_E2E_PORT" --data-dir "$fixture_dir"',
    ].join('; '),
    env: { TOOLBOOK_E2E_PORT: port },
    url: `${baseURL}/api/v1/session`,
    timeout: 240_000,
    reuseExistingServer: false,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5000 },
  },
});

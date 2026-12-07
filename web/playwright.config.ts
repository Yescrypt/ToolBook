// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { defineConfig, devices } from '@playwright/test';

const baseURL = 'http://127.0.0.1:7799';

export default defineConfig({
  testDir: './e2e',
  globalSetup: './e2e/global-setup.ts',
  timeout: 30_000,
  expect: { timeout: 7_000 },
  workers: 1,
  use: { baseURL, trace: 'on-first-retry' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    cwd: '..',
    command:
      'rm -rf /tmp/toolbook-e2e-data && make build && ./toolbook serve --port 7799 --data-dir /tmp/toolbook-e2e-data --data-dir-repo .',
    url: `${baseURL}/api/v1/session`,
    timeout: 240_000,
    reuseExistingServer: !process.env.CI,
  },
});

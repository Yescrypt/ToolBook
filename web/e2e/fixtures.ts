// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test as base } from '@playwright/test';

export { expect };

// English UI + clipboard permission; each test starts with a fresh context.
export const test = base.extend({
  page: async ({ page, context }, run) => {
    await context.grantPermissions(['clipboard-read', 'clipboard-write']);
    await page.addInitScript(() => localStorage.setItem('toolbook.lang', 'en'));
    await run(page);
  },
});

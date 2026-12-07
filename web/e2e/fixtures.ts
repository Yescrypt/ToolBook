// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { expect, test as base, type Page } from '@playwright/test';

export { expect };

export async function dismissDisclaimer(page: Page): Promise<void> {
  const accept = page.getByRole('button', { name: 'I understand and agree' });
  await accept.click();
  await expect(accept).toBeHidden();
}

// English UI + clipboard permission; each test starts with a fresh context.
export const test = base.extend({
  page: async ({ page, context }, run) => {
    await context.grantPermissions(['clipboard-read', 'clipboard-write']);
    await page.addInitScript(() => localStorage.setItem('toolbook.lang', 'en'));
    await run(page);
  },
});

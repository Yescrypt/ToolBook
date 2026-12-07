// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { dismissDisclaimer, expect, test } from './fixtures';

test('pagination moves to page 2 with different rows', async ({ page }) => {
  await page.goto('/tool/?slug=e2e-pagination&page=1', { waitUntil: 'networkidle' });
  await dismissDisclaimer(page);

  const nav = page.getByRole('navigation', { name: 'Pagination' });
  await expect(nav).toBeVisible();
  const first = page.locator('[data-command-row]').first();
  await expect(first).toBeVisible();
  const before = await first.getAttribute('data-command-id');

  await nav.getByRole('button', { name: '2', exact: true }).click();
  await expect(page).toHaveURL(/page=2/);
  await expect(nav.getByRole('button', { name: '2', exact: true })).toHaveAttribute('aria-current', 'page');
  await expect(page.locator('[data-command-row]').first()).not.toHaveAttribute('data-command-id', before ?? '');
});

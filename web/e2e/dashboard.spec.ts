// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import AxeBuilder from '@axe-core/playwright';
import { dismissDisclaimer, expect, test } from './fixtures';

test('dashboard renders section cards and has no serious a11y violations', async ({ page }) => {
  await page.goto('/', { waitUntil: 'networkidle' });
  await dismissDisclaimer(page);
  await expect(page.locator('a[href^="/section"]').first()).toBeVisible();
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')).toEqual([]);
});

// SPEC §9.7: `/` focuses the topbar search from anywhere on the page, and
// is one of P3's explicit acceptance-test targets ("E2E: ... `/`").
test('pressing / focuses the topbar search input', async ({ page }) => {
  await page.goto('/', { waitUntil: 'networkidle' });
  await dismissDisclaimer(page);
  // Focus something else first, so the test actually proves the shortcut
  // moved focus rather than it having landed there by default.
  await page.locator('a[href^="/section"]').first().focus();
  await expect(page.locator('#topbar-search')).not.toBeFocused();

  await page.keyboard.press('/');
  await expect(page.locator('#topbar-search')).toBeFocused();
});

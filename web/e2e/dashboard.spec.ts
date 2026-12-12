// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import AxeBuilder from '@axe-core/playwright';
import { expect, test } from './fixtures';

test('dashboard and full catalogue count Linux entries', async ({ page }) => {
  const response = await page.request.get('/api/v1/sections');
  const sections: { slug: string; tool_count: number }[] = await response.json();
  const total = sections.reduce((sum, section) => sum + section.tool_count, 0);
  expect(sections.find((section) => section.slug === 'linux')?.tool_count).toBeGreaterThan(0);

  await page.goto('/');
  const catalogue = page.locator('main a[href="/section/?s=all"]');
  await expect(catalogue).toContainText(String(total));
  await expect(page.getByRole('link', { name: `All tools ${total}`, exact: true })).toBeVisible();
  await catalogue.click();
  await expect(page.getByText(`${total} tools`, { exact: true })).toBeVisible();

  await page.goto('/section/?s=all&q=xargs');
  await expect(page.locator('[data-tool-card="xargs"]')).toBeVisible();

  await page.goto('/new/?type=command');
  await expect(page.locator('select option[value="xargs"]')).toHaveCount(1);
});

test('dashboard renders section cards and has no serious a11y violations', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');
  await expect(page.locator('main a[href^="/section"]').first()).toBeVisible();
  await expect(page.getByRole('button', { name: 'EN', exact: true })).toHaveAttribute(
    'aria-pressed',
    'true',
  );
  await page.evaluate(() => document.fonts.ready.then(() => undefined));
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')).toEqual([]);
});

// SPEC §9.7: `/` focuses the topbar search from anywhere on the page, and
// is one of P3's explicit acceptance-test targets ("E2E: ... `/`").
test('pressing / focuses the topbar search input', async ({ page }) => {
  await page.goto('/');
  // Focus something else first, so the test actually proves the shortcut
  // moved focus rather than it having landed there by default.
  await page.locator('a[href^="/section"]').first().focus();
  await expect(page.locator('#topbar-search')).not.toBeFocused();

  await page.keyboard.press('/');
  await expect(page.locator('#topbar-search')).toBeFocused();
});

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import AxeBuilder from '@axe-core/playwright';
import { expect, test } from './fixtures';

test('catalogue and global search open the same tool card', async ({ page }) => {
  await page.goto('/section/?s=all&q=E2E%20Pagination');
  const cards = page.locator('[data-tool-card]');
  await expect(cards).toHaveCount(1);
  await expect(cards.first()).toContainText('105 commands');
  await page.getByRole('button', { name: 'Clear search' }).click();
  await expect(page).not.toHaveURL(/[?&]q=/);
  await expect.poll(() => cards.count()).toBeGreaterThan(1);

  await page.goto('/search/?q=E2E%20Pagination');
  await expect(page.getByRole('heading', { name: 'Matching tools' })).toBeVisible();
  await page.locator('[data-tool-card="e2e-pagination"]').click();
  await expect(page.getByRole('heading', { name: 'E2E Pagination' })).toBeVisible();
});

test('Linux reference includes tools from later API pages', async ({ page }) => {
  await page.goto('/linux/');
  const card = page.locator('[data-tool-card="xargs"]');
  await expect(card).toContainText('examples');
});

test('catalogue, global search and Linux match tool descriptions', async ({ page }) => {
  const slug = '[data-tool-card="xargs"]';
  const term = 'argument qilib berish';
  await page.goto(`/section/?s=all&q=${encodeURIComponent(term)}`);
  await expect(page.locator(slug)).toBeVisible();
  await page.goto(`/search/?q=${encodeURIComponent(term)}`);
  await expect(page.locator(slug)).toBeVisible();
  await page.goto('/linux/');
  await page.getByRole('textbox', { name: /Find a command/ }).fill(term);
  await expect(page.locator(slug)).toBeVisible();
});

test('installation methods display all of their alternatives', async ({ page }) => {
  await page.goto('/tool/?slug=clamav');
  const install = page.getByRole('region', { name: 'Install' });
  await install.getByRole('tab', { name: 'url', exact: true }).click();
  await expect(
    install.getByText('https://www.clamav.net/downloads', { exact: true }),
  ).toBeVisible();
  await expect(
    install.getByText('https://docs.clamav.net/manual/Usage/Configuration.html', { exact: true }),
  ).toBeVisible();
});

test('tool page: view, Info, Copy, axe', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/tool/?slug=e2e-pagination');

  const row = page.locator('[data-command-row]').first();
  await expect(row).toBeVisible();

  const info = row.getByRole('button', { name: 'Info' });
  await info.click();
  await expect(info).toHaveAttribute('aria-expanded', 'true');

  const copy = row.getByRole('button', { name: /^(Copy|✓ Copied)$/ });
  await copy.click();
  await expect(copy).toHaveText('✓ Copied');
  expect((await page.evaluate(() => navigator.clipboard.readText())).length).toBeGreaterThan(0);
  await expect(copy).toHaveText('Copy', { timeout: 3_000 });

  await page.mouse.move(0, 0); // avoid hover:opacity-90 skewing contrast on the Copy button
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')).toEqual([]);
});

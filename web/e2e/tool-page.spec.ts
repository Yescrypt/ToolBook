// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import AxeBuilder from '@axe-core/playwright';
import { dismissDisclaimer, expect, test } from './fixtures';

test('tool page: view, Info, Copy, axe', async ({ page }) => {
  await page.goto('/tool/?slug=nmap', { waitUntil: 'networkidle' });
  await dismissDisclaimer(page);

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

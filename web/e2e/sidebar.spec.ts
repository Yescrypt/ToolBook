// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test('desktop sidebar animates and shares its state with the edge and top controls', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.addInitScript(() => sessionStorage.setItem('toolbook.intro_seen', '1'));
  await page.goto('/map/');

  const sidebar = page.locator('#desktop-sidebar');
  const topToggle = page.locator('header button[aria-controls="desktop-sidebar"]');
  const edge = sidebar.locator('.tb-sidebar-edge');
  await expect(topToggle).toHaveAttribute('aria-expanded', 'true');
  await expect(sidebar).toHaveCSS('width', '256px');
  await expect(sidebar).toHaveCSS('transition-duration', '0.42s');

  await topToggle.click();
  await expect(edge).toHaveAttribute('aria-expanded', 'false');
  await expect(sidebar).toHaveCSS('width', '72px');

  const bounds = await edge.boundingBox();
  if (!bounds) throw new Error('Sidebar edge is not visible');
  const x = bounds.x + bounds.width / 2;
  const y = bounds.y + bounds.height / 2;
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x + 60, y, { steps: 5 });
  await page.mouse.up();
  await expect(topToggle).toHaveAttribute('aria-expanded', 'true');
  await expect(sidebar).toHaveCSS('width', '256px');

  await edge.click();
  await expect(topToggle).toHaveAttribute('aria-expanded', 'false');
  await page.reload();
  await expect(topToggle).toHaveAttribute('aria-expanded', 'false');
  await expect(sidebar).toHaveCSS('width', '72px');
});

test('mobile sidebar closes after choosing a page even with a collapsed desktop preference', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 820 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.addInitScript(() => localStorage.setItem('toolbook.sidebar', 'collapsed'));
  await page.goto('/');

  const toggle = page.locator('header button[aria-expanded]:visible').first();
  await toggle.click();
  const sidebar = page.getByRole('dialog', { name: 'ToolBook', exact: true });
  await sidebar.getByRole('link', { name: 'Map', exact: true }).click();
  await expect(sidebar).toBeHidden();
  await expect(page).toHaveURL(/\/map\/?$/);
});

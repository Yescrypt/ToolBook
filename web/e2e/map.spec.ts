// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test.use({ reducedMotion: 'reduce' });

test('a map branch can be retried after a loading error', async ({ page }) => {
  let unavailable = true;
  await page.route((url) => url.pathname === '/api/v1/tools' && url.searchParams.get('section') === 'basic',
    (route) => unavailable ? route.fulfill({ status: 503 }) : route.continue());
  await page.goto('/map/');
  const canvas = page.locator('.tb-map');
  await canvas.getByRole('button', { name: /Basic tools/i }).click();
  const retry = canvas.getByRole('button', { name: /retry|try again/i });
  await expect(retry).toBeVisible();
  unavailable = false;
  await retry.click();
  await expect(canvas.getByRole('button', { name: /E2E Pagination/i })).toBeVisible();
});

test('map fits the full canvas when navigating from the dashboard', async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 960 });
  await page.goto('/');
  // The dashboard has already fetched the sections before the map mounts.
  await expect(page.locator('a[href^="/section"]').first()).toBeVisible();
  await page.getByRole('link', { name: 'Map', exact: true }).click();

  const canvas = page.locator('.tb-map');
  const sections = canvas.locator('[role="button"][data-node]').filter({
    hasNotText: /^ToolBook$/,
  });
  const sectionWidth = async () => (await sections.first().boundingBox())?.width ?? 0;
  const afterLayout = () => page.evaluate(() => new Promise<void>((resolve) => {
    requestAnimationFrame(() => requestAnimationFrame(() => resolve()));
  }));
  await expect(sections.first()).toBeVisible();
  await afterLayout();
  await expect.poll(sectionWidth).toBeGreaterThan(220);

  await page.setViewportSize({ width: 430, height: 820 });
  await expect.poll(sectionWidth).toBeLessThan(205);
  await expect.poll(async () => {
    const bounds = await canvas.boundingBox();
    const last = await sections.last().boundingBox();
    return !!bounds && !!last && last.y + last.height <= bounds.y + bounds.height;
  }).toBe(true);

  const zoomIn = canvas.getByRole('button', { name: 'Zoom in', exact: true });
  await expect(zoomIn).toBeEnabled();
  // The toolbar can refit the canvas after a resize. Read the starting width
  // and click in the same browser task so the ratio uses the same view.
  const compactWidth = await sections.first().evaluate((node) => {
    const width = node.getBoundingClientRect().width;
    node.closest('.tb-map')?.querySelector<HTMLButtonElement>('button[aria-label="Zoom in"]')?.click();
    return width;
  });
  await expect.poll(sectionWidth).toBeCloseTo(compactWidth * 1.25, 0);

  await page.setViewportSize({ width: 1920, height: 960 });
  await afterLayout();
  await expect.poll(sectionWidth).toBeCloseTo(compactWidth * 1.25, 0);
});

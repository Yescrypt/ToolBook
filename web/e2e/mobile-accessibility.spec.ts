// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import AxeBuilder from '@axe-core/playwright';
import { expect, test } from './fixtures';

test('mobile catalogue and coverless books have accessible controls', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  const session = await page.request.get('/api/v1/session');
  const { csrf } = (await session.json()) as { csrf: string };
  const upload = await page.request.post('/api/v1/books', {
    headers: { 'X-ToolBook-CSRF': csrf, Origin: new URL(session.url()).origin },
    multipart: {
      title: 'Portable book',
      author: 'Aziz Karimov',
      uploader: 'Fixture',
      description: 'A local accessibility fixture without a cover.',
      pdf: {
        name: 'fixture.pdf',
        mimeType: 'application/pdf',
        buffer: Buffer.from('%PDF-1.7\nfixture'),
      },
    },
  });
  expect(upload.status(), await upload.text()).toBe(201);

  await page.goto('/');
  await expect(page.locator('main a[href^="/section"]').first()).toBeVisible();
  await expect(page.locator('#target-bar-trigger')).toHaveAccessibleName(/.+/);
  const dashboard = await new AxeBuilder({ page }).analyze();
  expect(dashboard.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')).toEqual([]);

  await page.goto('/books/');
  await expect(page.getByText('Portable book').first()).toBeVisible();
  const books = await new AxeBuilder({ page }).analyze();
  expect(books.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')).toEqual([]);
});

test('automatic dependency checking can be disabled independently', async ({ page }) => {
  await page.goto('/settings/?tab=security');
  const toggle = page.getByRole('switch', { name: 'Check dependencies automatically' });
  await expect(toggle).toHaveAttribute('aria-checked', 'true');
  await toggle.click();
  await expect(toggle).toHaveAttribute('aria-checked', 'false');
  await page.reload();
  await expect(toggle).toHaveAttribute('aria-checked', 'false');
});

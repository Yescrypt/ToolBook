// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test('book editor keeps the draft on backdrop click and Escape', async ({ page }) => {
  await page.goto('/books/');
  await page.getByRole('button', { name: 'Upload book' }).click();
  const dialog = page.getByRole('dialog');
  const title = dialog.locator('input[name="title"]');
  await title.fill('Unsaved book title');
  await expect(dialog.getByText('Up to 500 MiB per PDF')).toBeVisible();

  await page.mouse.click(5, 5);
  await expect(title).toHaveValue('Unsaved book title');
  await page.keyboard.press('Escape');
  await expect(title).toHaveValue('Unsaved book title');
  await dialog.getByRole('button', { name: 'Cancel' }).click();
  await expect(dialog).toBeHidden();
});

test('library shows nine books per page and filters across all pages', async ({ page }) => {
  const books = Array.from({ length: 11 }, (_, index) => ({
    id: index + 1,
    title: `Book ${index + 1}`,
    author: 'Author',
    uploader: 'Fixture',
    category: index === 10 ? 'Selected topic' : 'General',
    description: 'An example book.',
    filename: 'fixture.pdf',
    size: 1024,
    stored_size: 1024,
    updated: '2026-12-12',
    has_cover: index === 0,
    revision: 1,
  }));
  await page.route('**/api/v1/books', (route) => route.fulfill({ json: books }));
  await page.route('**/api/v1/books/1/cover?*', (route) =>
    route.fulfill({
      contentType: 'image/svg+xml',
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="240" height="336"><rect width="240" height="336" fill="#406a86"/></svg>',
    }),
  );
  await page.route('**/api/v1/books/*/pdf*', (route) => route.fulfill({ status: 404 }));
  await page.route('**/api/v1/books/*/annotations', (route) => route.fulfill({ json: [] }));
  await page.goto('/books/');

  const cards = page.locator('main h2');
  const pagination = page.getByRole('navigation', { name: 'Pagination' });
  await expect(cards).toHaveCount(9);
  await expect(page.getByText(/^11 books total/)).toBeVisible();
  const cover = page.getByRole('link', { name: 'Book 1', exact: true }).locator('img');
  await expect(cover).toBeVisible();
  await expect.poll(() => cover.evaluate((img: HTMLImageElement) => img.naturalHeight)).toBe(336);
  const coverBox = await cover.boundingBox();
  expect(coverBox?.height ?? 0).toBeGreaterThan(208);
  expect((coverBox?.width ?? 0) / (coverBox?.height ?? 1)).toBeCloseTo(240 / 336);
  await expect(pagination.getByRole('button', { name: '1' })).toHaveAttribute(
    'aria-current',
    'page',
  );
  await pagination.getByRole('button', { name: 'Next', exact: false }).click();
  await expect(cards).toHaveCount(2);
  await expect(pagination.getByRole('button', { name: '2' })).toHaveAttribute(
    'aria-current',
    'page',
  );

  await page.getByRole('link', { name: 'Read', exact: true }).first().click();
  await expect(page.getByRole('heading', { name: 'Book 10', exact: true })).toBeVisible();
  await page.getByRole('link', { name: 'Back to Books' }).click();
  await expect(cards).toHaveCount(2);

  const search = page.getByRole('textbox', { name: /Search books or authors/ });
  await search.fill('Book 11');
  await expect(cards).toHaveCount(1);
  await expect(cards).toHaveText('Book 11');
  await expect(page.getByText(/^11 books total/)).toBeVisible();
  await expect(pagination).toBeHidden();
  await search.clear();
  await expect(cards).toHaveCount(9);

  await page.getByRole('combobox', { name: 'Category' }).selectOption('Selected topic');
  await expect(cards).toHaveCount(1);
  await expect(cards).toHaveText('Book 11');
});

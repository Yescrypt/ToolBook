// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test.use({ reducedMotion: 'reduce' });

test('a saved note is shared only after confirming its public preview', async ({ page }) => {
  await page.route('**/api/v1/sync/status', (route) => route.fulfill({
    json: { connected: true, running: false, backup: { running: false } },
  }));
  const publications: unknown[] = [];
  await page.route('**/api/v1/notes/*/share', (route) => {
    if (route.request().method() !== 'POST') return route.continue();
    publications.push(route.request().postDataJSON());
    return route.fulfill({
      json: { pr_url: 'https://github.com/Yescrypt/ToolBook/pull/1', already_published: false },
    });
  });

  await page.goto('/notes/');
  await page.getByRole('button', { name: 'New note' }).first().click();
  await page.getByLabel('Title', { exact: true }).fill('A note to review');
  await page.getByLabel('Note', { exact: true }).fill('Only this sentence is selected.');
  await page.getByRole('button', { name: 'Save', exact: true }).click();

  const card = page.locator('article').filter({ hasText: 'A note to review' }).first();
  await expect(card).toBeVisible();
  expect(publications).toHaveLength(0);
  await card.hover();
  await card.getByRole('button', { name: 'Share note', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Share note' });
  await expect(dialog.locator('pre')).toHaveText(/# A note to review\s+Only this sentence is selected\./);
  const submit = dialog.getByRole('button', { name: 'Create public note PR' });
  await expect(submit).toBeDisabled();
  await dialog.getByRole('button', { name: 'Cancel' }).click();
  expect(publications).toHaveLength(0);

  await card.hover();
  await card.getByRole('button', { name: 'Share note', exact: true }).click();
  await dialog.getByRole('checkbox').check();
  await submit.click();
  await expect(dialog.getByRole('link', { name: 'Open note pull request' })).toBeVisible();
  expect(publications).toEqual([{ revision: expect.stringMatching(/^[a-f0-9]{64}$/), confirm_public: true }]);

  await page.goto('/settings/');
  await page.getByRole('tab', { name: 'Help', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Sharing tools and notes on GitHub' })).toBeVisible();
});

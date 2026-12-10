// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test.use({ reducedMotion: 'reduce' });

test('untagged notes open from the graph with the keyboard and protect unsaved edits', async ({
  page,
}) => {
  await page.route(
    (url) => url.pathname === '/api/v1/notes',
    (route) =>
      route.fulfill({
        json: {
          items: [{ id: 1, title: 'Untagged checklist', body: '## Backups', tags: [] }],
          page: 1,
          pages: 1,
          total: 1,
        },
      }),
  );
  await page.goto('/notes/');
  await page.getByRole('button', { name: 'Graph', exact: true }).click();
  const note = page.getByRole('button', { name: 'Untagged checklist' });
  await note.focus();
  await page.keyboard.press('Enter');
  const editor = page.getByRole('dialog', { name: 'Edit note' });
  await expect(editor).toBeVisible();
  await editor.getByLabel('Note', { exact: true }).fill('## Updated checklist');
  await editor.getByRole('button', { name: 'Preview Markdown' }).click();
  await expect(editor.getByRole('heading', { name: 'Updated checklist' })).toBeVisible();
  await editor.getByRole('button', { name: 'Cancel' }).click();
  const confirmation = page.getByRole('dialog', { name: 'Discard unsaved changes?' });
  await confirmation.getByRole('button', { name: 'Keep editing' }).click();
  await expect(editor.getByRole('heading', { name: 'Updated checklist' })).toBeVisible();
  await editor.getByRole('button', { name: 'Cancel' }).click();
  await confirmation.getByRole('button', { name: 'Discard changes' }).click();
  await expect(editor).toBeHidden();
});

test('older notes are available in the list and graph', async ({ page }) => {
  const notes = Array.from({ length: 101 }, (_, index) => ({
    id: index + 1,
    title: index === 100 ? 'Older regression note' : `Fixture note ${index + 1}`,
    body: 'A pagination fixture',
    tags: ['fixture'],
  }));
  await page.route(
    (url) => url.pathname === '/api/v1/notes',
    (route) => {
      const number = Number(new URL(route.request().url()).searchParams.get('page') ?? 1);
      const start = (number - 1) * 100;
      return route.fulfill({
        json: {
          items: notes.slice(start, start + 100),
          page: number,
          pages: 2,
          total: notes.length,
        },
      });
    },
  );
  await page.goto('/notes/');
  await expect(page.getByRole('heading', { name: 'Older regression note' })).toHaveCount(0);
  await page.getByRole('button', { name: 'Load more notes' }).click();
  await expect(page.getByRole('heading', { name: 'Older regression note' })).toBeVisible();
  await page.getByRole('button', { name: 'Graph', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Older regression note' })).toBeVisible();
});

test('a saved note is shared only after confirming its public preview', async ({ page }) => {
  await page.route('**/api/v1/sync/status', (route) =>
    route.fulfill({
      json: { connected: true, running: false, backup: { running: false } },
    }),
  );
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
  await expect(dialog.locator('pre')).toHaveText(
    /# A note to review\s+Only this sentence is selected\./,
  );
  const submit = dialog.getByRole('button', { name: 'Create public note PR' });
  await expect(submit).toBeDisabled();
  await dialog.getByRole('button', { name: 'Cancel' }).click();
  expect(publications).toHaveLength(0);

  await card.hover();
  await card.getByRole('button', { name: 'Share note', exact: true }).click();
  await dialog.getByRole('checkbox').check();
  await submit.click();
  await expect(dialog.getByRole('link', { name: 'Open note pull request' })).toBeVisible();
  expect(publications).toEqual([
    { revision: expect.stringMatching(/^[a-f0-9]{64}$/), confirm_public: true },
  ]);

  await page.goto('/settings/');
  await page.getByRole('tab', { name: 'Help', exact: true }).click();
  await expect(
    page.getByRole('heading', { name: 'Sharing tools and notes on GitHub' }),
  ).toBeVisible();
});

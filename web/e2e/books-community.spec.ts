// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test('community books load separately and only the owner can request removal', async ({ page }) => {
  const owned = {
    id: 'alice-9b65e0330b812b45',
    title: 'Owned community book',
    author: 'Ada',
    category: 'Field guides',
    license: 'CC BY 4.0',
    owner: 'alice',
    pdf_url: 'https://publisher.example.org/guide.pdf',
    source_url: 'https://publisher.example.org/guide',
  };
  const other = {
    ...owned,
    id: 'bob-3acc1148356f2fab',
    title: 'Another community book',
    owner: 'bob',
  };
  const pullRequest = 'https://github.com/Yescrypt/ToolBook/pull/1';
  let requests = 0;
  let removals = 0;
  let pdfRequests = 0;

  await page.route('https://publisher.example.org/guide.pdf', (route) => {
    pdfRequests++;
    return route.abort();
  });
  await page.route('**/api/v1/books/community', (route) => {
    requests++;
    return route.fulfill({ json: { books: [owned, other] } });
  });
  await page.route('**/api/v1/sync/status', (route) =>
    route.fulfill({
      json: { running: false, connected: true, login: 'Alice', backup: { running: false } },
    }),
  );
  await page.route('**/api/v1/books/community/remove', async (route) => {
    removals++;
    expect(route.request().postDataJSON()).toEqual({ id: owned.id });
    await route.fulfill({ json: { pr_url: pullRequest } });
  });

  await page.goto('/books/');
  const community = page.getByRole('link', { name: 'Community library', exact: true });
  await expect(community).toBeVisible();
  expect(requests).toBe(0);
  await community.click();
  await expect(page.getByRole('heading', { name: other.title })).toBeVisible();

  const search = page.getByRole('textbox', { name: 'Search books or authors…' });
  await search.fill(owned.title);
  await expect(page.getByRole('heading', { name: other.title })).toBeHidden();
  await expect(page.getByRole('link', { name: 'Read', exact: true })).toHaveAttribute(
    'href',
    owned.pdf_url,
  );
  await search.clear();

  const action = page.getByRole('button', { name: 'Request removal', exact: true });
  await expect(action).toHaveCount(1);
  await action.click();
  expect(removals).toBe(0);
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByText(owned.title)).toBeVisible();
  await dialog.getByRole('button', { name: 'Request removal', exact: true }).click();
  await expect(dialog.getByRole('link', { name: 'View pull request' })).toHaveAttribute(
    'href',
    pullRequest,
  );
  expect(removals).toBe(1);
  expect(pdfRequests).toBe(0);
});

test('bulk sharing excludes blocked and unchecked books from its preview and PR', async ({
  page,
}) => {
  const metadata = {
    author: 'Book author',
    uploader: 'Contributor',
    category: 'Guides',
    description: 'Approved public summary',
  };
  const local = {
    ...metadata,
    id: 1,
    title: 'Selected example',
    updated: '2026-12-19T08:00:00Z',
    filename: 'not-part-of-the-pr.pdf',
    size: 4000,
    has_cover: false,
    revision: 1,
  };
  let shared = 0;
  await page.route('**/api/v1/books', (route) =>
    route.fulfill({
      json: [
        local,
        { ...local, id: 2, title: 'Blocked example', private_only: true },
        { ...local, id: 3, title: 'Unchecked example' },
      ],
    }),
  );
  await page.route('**/api/v1/sync/status', (route) =>
    route.fulfill({ json: { connected: true, login: 'alice', backup: { running: false } } }),
  );
  await page.route('**/api/v1/books/community/share', (route) => {
    shared++;
    expect(route.request().postDataJSON()).toEqual({
      acknowledged: true,
      books: [
        {
          id: local.id,
          updated: local.updated,
          metadata: { ...metadata, title: local.title },
          cover_url: '',
          pdf_url: 'https://publisher.example.org/guide.pdf',
          source_url: 'https://publisher.example.org/guide',
          license: 'CC BY 4.0',
        },
      ],
    });
    return route.fulfill({ json: { pr_url: 'https://github.com/Yescrypt/ToolBook/pull/2' } });
  });

  await page.goto('/books/');
  await page.getByRole('button', { name: 'Share books', exact: true }).click();
  const dialog = page.getByRole('dialog');
  const blocked = dialog.getByRole('checkbox', { name: /Blocked example/ });
  const selected = dialog.getByRole('checkbox', { name: /Selected example/ });
  await expect(selected).not.toBeChecked();
  await dialog.getByRole('button', { name: 'Select all' }).click();
  await expect(blocked).toBeDisabled();
  await expect(blocked).not.toBeChecked();
  await dialog.getByRole('checkbox', { name: /Unchecked example/ }).uncheck();
  await dialog.getByLabel('Public PDF URL').fill('https://publisher.example.org/guide.pdf');
  await dialog.getByLabel('Official source URL').fill('https://publisher.example.org/guide');
  await dialog.getByLabel('License or permission to redistribute').fill('CC BY 4.0');
  await dialog.getByRole('button', { name: 'Preview public book information' }).click();
  await expect(dialog.getByText(local.title, { exact: true })).toBeVisible();
  await expect(dialog.getByText('Blocked example')).toHaveCount(0);
  await expect(dialog.getByText('Unchecked example')).toHaveCount(0);
  const publish = dialog.getByRole('button', { name: 'Create book PR' });
  await expect(publish).toBeDisabled();
  await dialog.getByRole('checkbox', { name: /I have permission/ }).check();
  await publish.click();
  await expect(dialog.getByRole('link', { name: 'Open book PR' })).toBeVisible();
  expect(shared).toBe(1);
});

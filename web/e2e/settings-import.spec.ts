// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { expect, test } from './fixtures';

test.use({ reducedMotion: 'reduce' });

test('an import preview cannot replace newer editor contents', async ({ page }) => {
  let finish!: () => void;
  const responseReady = new Promise<void>((resolve) => {
    finish = resolve;
  });
  await page.route('**/api/v1/import/parse', async (route) => {
    await responseReady;
    await route.fulfill({
      json: {
        format: 'bundle',
        tool: 'old-preview',
        tool_exists: true,
        repaired_text: '{}',
        fixes: [],
        new_categories: [],
        items: [],
        summary: { total: 0, valid: 0, fixed: 0, duplicate: 0, warning: 0, error: 0 },
      },
    });
  });
  await page.goto('/import/');
  const editor = page.getByRole('textbox', { name: 'JSON', exact: true });
  await editor.fill('{"tool":"old-preview"}');
  const started = page.waitForRequest('**/api/v1/import/parse');
  await page.getByRole('button', { name: 'Check', exact: true }).click();
  await started;
  await editor.fill('{"tool":"new-draft"}');
  finish();
  await expect(page.getByRole('button', { name: 'Check', exact: true })).toBeEnabled();
  await expect(editor).toHaveValue('{"tool":"new-draft"}');
  await expect(page.getByText('old-preview', { exact: true })).toHaveCount(0);
});

test('target defaults wait for saved values and send only edited fields', async ({ page }) => {
  let finish!: () => void;
  const responseReady = new Promise<void>((resolve) => {
    finish = resolve;
  });
  let saved = { port: '9443', output: 'reports/' };
  const writes: unknown[] = [];
  await page.route('**/api/v1/settings', async (route) => {
    if (route.request().method() === 'PUT') {
      const patch = route.request().postDataJSON();
      writes.push(patch);
      saved = { ...saved, ...patch };
    } else {
      await responseReady;
    }
    await route.fulfill({ json: saved });
  });
  await page.goto('/targets/');
  const save = page.getByRole('button', { name: 'Save', exact: true });
  await expect(save).toBeDisabled();
  finish();
  const port = page.locator('#default-port');
  await expect(port).toHaveValue('9443');
  await port.fill('8443');
  await save.click();
  await expect.poll(() => writes).toEqual([{ port: '8443' }]);
  await expect(page.locator('#default-output')).toHaveValue('reports/');
  await expect(save).toBeDisabled();
});

test('restoring a backup refreshes the cached catalogue', async ({ page }) => {
  await page.route('**/api/v1/import/backup?dry_run=*', (route) => {
    const preview = new URL(route.request().url()).searchParams.get('dry_run') === '1';
    return route.fulfill({
      json: {
        dry_run: preview,
        tools_added: 1,
        tools_updated: 0,
        workflows_added: 0,
        workflows_updated: 0,
        icons_restored: 0,
        local_only_restored: false,
        errors: [],
      },
    });
  });
  const initial = page.waitForResponse((response) => response.url().endsWith('/api/v1/sections'));
  await page.goto('/settings/');
  await initial;
  await page.locator('input[accept=".zip"]').setInputFiles({
    name: 'test-backup.zip',
    mimeType: 'application/zip',
    buffer: Buffer.from('fixture'),
  });
  const refreshed = page.waitForResponse((response) => response.url().endsWith('/api/v1/sections'));
  await page.getByRole('button', { name: 'Confirm and restore' }).click();
  await refreshed;
});

test('settings keeps update actions available after dismissing the banner', async ({ page }) => {
  await page.route('**/api/v1/update', (route) =>
    route.fulfill({
      json: {
        current: '0.1.0',
        latest: '0.1.1',
        available: true,
        enabled: true,
        method: 'apt',
        can_apply: false,
        command: 'toolbook update',
      },
    }),
  );
  await page.goto('/settings/');
  await page
    .getByRole('status')
    .filter({ hasText: 'toolbook update' })
    .getByRole('button', { name: 'Dismiss', exact: true })
    .click();
  await page.getByRole('tab', { name: 'Updates' }).click();
  await expect(page.locator('main').getByText('toolbook update', { exact: true })).toBeVisible();
});

test('old workflow URLs open the catalogue and navigation hides the section', async ({ page }) => {
  for (const route of ['/workflows/', '/workflow/?slug=old-entry']) {
    await page.goto(route);
    await expect(page).toHaveURL(/\/section\/\?s=all$/);
    await expect(page.getByRole('heading', { name: 'All tools', exact: true })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Workflows', exact: true })).toHaveCount(0);
  }
});

test('backup shortcuts distinguish catalogue and local data', async ({ page }) => {
  await page.route('**/api/v1/backup/status', (route) =>
    route.fulfill({ json: { remind: true, user_tools: 1, user_commands: 0 } }),
  );
  await page.goto('/');
  await expect(page.getByRole('link', { name: 'Download catalogue ZIP' })).toHaveAttribute(
    'href',
    '/api/v1/export/backup?include_local_only=0',
  );
  await page.getByRole('link', { name: 'Include notes and targets in a backup' }).click();
  await page.getByRole('checkbox', { name: /Include notes, favorites, history/ }).check();
  await expect(page.getByRole('link', { name: 'Download ZIP with local data' })).toHaveAttribute(
    'href',
    '/api/v1/export/backup?include_local_only=1',
  );
});

test('hidden workflow categories cannot be selected for new tools', async ({ page }) => {
  await page.goto('/new/?type=tool');
  const newSection = page.locator('#tool-section');
  await expect(newSection.locator('option[value="basic"]')).toHaveCount(1);
  await expect(newSection.locator('option[value="workflows"]')).toHaveCount(0);

  await page.route('**/api/v1/import/parse', (route) =>
    route.fulfill({
      json: {
        format: 'bundle',
        tool: 'example',
        tool_exists: false,
        repaired_text: '{}',
        tool_info: { name: 'Example', section: 'workflows' },
        fixes: [],
        new_categories: [],
        items: [],
        summary: { total: 0, valid: 0, fixed: 0, duplicate: 0, warning: 0, error: 0 },
      },
    }),
  );
  await page.goto('/import/');
  await page.getByRole('textbox', { name: 'JSON', exact: true }).fill('{}');
  await page.getByRole('button', { name: 'Check', exact: true }).click();
  const importSection = page.getByRole('combobox', { name: 'Section', exact: true });
  await expect(importSection.locator('option[value="basic"]')).toHaveCount(1);
  await expect(importSection.locator('option[value="workflows"]')).toHaveCount(0);
  await expect(importSection).toHaveValue('');
});

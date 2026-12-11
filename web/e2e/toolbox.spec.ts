// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { readFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { expect, test } from './fixtures';

test('Tool Center connects catalogue, inventory, and local preferences', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('toolbook.theme', 'dark');
    localStorage.setItem('toolbook.backup.snoozedUntil', String(Date.now() + 60_000));
    sessionStorage.setItem('toolbook.intro_seen', '1');
  });
  await page.goto('/toolbox/');
  const nav = page.getByRole('navigation', { name: 'Tool Center' });
  await expect(page.getByRole('heading', { name: 'Choose tools' })).toBeVisible();
  await expect(page.getByRole('table').getByText('SBOM, SPDX, CycloneDX')).toBeVisible();
  await nav.getByRole('link', { name: 'Installed tools' }).click();
  await page.getByRole('button', { name: 'Scan system' }).click();
  await expect(page.getByText(/tools detected/)).toBeVisible();
  await expect(page.getByRole('columnheader', { name: 'Executable' })).toBeVisible();
  const result = await page.getByText(/tools detected/).innerText();
  await page.reload();
  await expect(page.getByText(/tools detected/)).toHaveText(result);
  await nav.getByRole('link', { name: 'Compare devices' }).click();
  await page.getByLabel('Device name').fill('Studio desktop');
  await page.getByRole('button', { name: 'Save snapshot' }).click();
  await expect(page.getByText('Studio desktop', { exact: true })).toBeVisible();

  const downloadPromise = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Download JSON' }).click();
  const download = await downloadPromise;
  const path = await download.path();
  await page.getByLabel('Import device snapshot').setInputFiles(path);
  await expect(page.getByText('No differences between these snapshots.')).toBeVisible();

  await nav.getByRole('link', { name: 'Collections' }).click();
  await page.getByLabel('Name', { exact: true }).fill('Filesystem tools');
  await page.getByRole('button', { name: 'Create', exact: true }).click();
  await page.getByRole('combobox', { name: 'Tool', exact: true }).selectOption('imhex');
  await page.getByRole('button', { name: 'Add tool' }).click();
  await expect(page.getByRole('heading', { name: 'Installation plan' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'ImHex' }).first()).toBeVisible();
  await page.reload();
  await expect(page.getByRole('link', { name: 'ImHex' }).first()).toBeVisible();
  await page.getByRole('combobox', { name: 'Platform', exact: true }).selectOption('linux');
  await expect(page.getByRole('link', { name: 'Download page · github.com' })).toHaveAttribute(
    'href',
    'https://github.com/WerWolv/ImHex/releases',
  );
  await page.getByRole('combobox', { name: 'Platform', exact: true }).selectOption('windows');
  await page.getByRole('link', { name: 'ImHex · winget' }).click();
  await expect(page.getByRole('tab', { name: 'winget' })).toHaveAttribute('aria-selected', 'true');
  await page.goBack();

  await nav.getByRole('link', { name: 'Version compatibility' }).click();
  await page.getByRole('combobox', { name: 'Tool', exact: true }).selectOption('imhex');
  await page.getByLabel('Tool version').fill('1.38.0');
  await expect(page.getByText('This version is below the feature’s requirement.')).toBeVisible();
  await page.getByLabel('Tool version').fill('1.38.1');
  await expect(page.getByText('This version meets the feature’s requirement.')).toBeVisible();

  await nav.getByRole('link', { name: 'Saved searches' }).click();
  await page.getByLabel('Name', { exact: true }).fill('Hex editor');
  await page.getByLabel('Keyword').fill('imhex');
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByRole('link', { name: 'ImHex' })).toBeVisible();

  await nav.getByRole('link', { name: 'Release watch' }).click();
  await page.getByRole('combobox', { name: 'Tool', exact: true }).selectOption('imhex');
  await page.getByRole('button', { name: 'Watch', exact: true }).click();
  await page.route('**/api/v1/toolbox/releases/imhex', (route) =>
    route.request().method() === 'POST'
      ? route.fulfill({
          json: {
            tag_name: 'v1.40.0',
            archived: false,
            url: 'https://github.com/WerWolv/ImHex/releases/tag/v1.40.0',
            checked_at: '2026-12-11T00:00:00Z',
          },
        })
      : route.continue(),
  );
  await page.getByRole('button', { name: 'Check release' }).click();
  await expect(page.getByRole('link', { name: 'v1.40.0' })).toBeVisible();

  await nav.getByRole('link', { name: 'Catalogue changes' }).click();
  const manifest: { previous: string; version: string } = JSON.parse(
    await readFile(resolve(__dirname, '../../data/catalogue-changes.json'), 'utf8'),
  );
  await expect(
    page.getByText(`${manifest.previous} → ${manifest.version}`, { exact: true }),
  ).toBeVisible();
  await nav.getByRole('link', { name: 'My contributions' }).click();
  await expect(page.getByText('+ data/tools/e2e-pagination.json')).toBeVisible();
  await expect(page.getByRole('link', { name: 'Settings → GitHub' })).toHaveAttribute(
    'href',
    '/settings/?tab=github',
  );
  await nav.getByRole('link', { name: 'Sources and docs' }).click();
  await page.getByRole('combobox', { name: 'Tool', exact: true }).selectOption('imhex');
  await expect(page.getByRole('link', { name: 'Version source · --file-info' })).toBeVisible();
});

test('Tool Center fits a mobile screen and switches views', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.addInitScript(() => {
    localStorage.setItem('toolbook.backup.snoozedUntil', String(Date.now() + 60_000));
    sessionStorage.setItem('toolbook.intro_seen', '1');
  });
  await page.goto('/toolbox/');
  await expect(page.getByRole('listitem').getByText('SBOM, SPDX, CycloneDX')).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
  await page.getByRole('combobox', { name: 'Tool Center' }).selectOption('inventory');
  await expect(page.getByRole('heading', { name: 'Installed tools' })).toBeVisible();
});

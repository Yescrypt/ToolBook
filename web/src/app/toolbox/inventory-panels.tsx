// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import Link from 'next/link';
import { Download, ScanLine } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import type { ToolListItem } from '@/lib/types';
import {
  External,
  Field,
  Hint,
  Panel,
  PickTool,
  StatusLabel,
  ToolLink,
  fieldRow,
  tableClass,
  tableHeader,
} from './shared';
import { githubRepo, platform, safeWebUrl, statuses, toolHref } from './model';
import type { Device, Inventory, Preferences, SavePreferences, ToolIndex } from './model';

export function InventoryPanel({
  inventory,
  tools,
  scan,
  scanning,
  failed,
  loading,
}: {
  inventory?: Inventory;
  tools: readonly ToolListItem[];
  scan: () => void;
  scanning: boolean;
  failed: boolean;
  loading: boolean;
}) {
  const { t, lang } = useI18n();
  const [query, setQuery] = useState('');
  const [status, setStatus] = useState('');
  const [limit, setLimit] = useState(40);
  const entries = inventory?.tools ?? {};
  const detected = Object.values(entries).filter(
    (item) => item.status === 'found' || item.status === 'package',
  ).length;
  const term = query.trim().toLowerCase();
  const rows = tools.flatMap((tool) => {
    const item = Object.hasOwn(entries, tool.slug) ? entries[tool.slug] : undefined;
    if (!item || (status && item.status !== status)) return [];
    const searchable = `${tool.name} ${tool.slug} ${item.binary ?? ''}`.toLowerCase();
    return !term || searchable.includes(term) ? [{ tool, item }] : [];
  });
  return (
    <Panel
      title={t('toolbox.inventory')}
      text={t('toolbox.inventory_hint')}
      action={
        <Button onClick={scan} disabled={scanning} className="min-h-11">
          <ScanLine size={16} aria-hidden="true" />
          {t(scanning ? 'toolbox.scanning' : 'toolbox.scan')}
        </Button>
      }
    >
      {failed && (
        <p role="alert" className="text-sm text-risk-attack">
          {t('toolbox.load_error')}
        </p>
      )}
      {!inventory ? (
        <Hint>{t(loading ? 'toolbox.loading' : 'toolbox.scan_first')}</Hint>
      ) : (
        <>
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-surface-2/40 px-4 py-3 text-sm">
            <div>
              <p className="font-medium text-text">
                {platform(inventory.os)} · {inventory.arch} {inventory.container && '· Docker'}
              </p>
              <p className="text-text-muted">
                {detected} / {Object.keys(entries).length} {t('toolbox.detected')} ·{' '}
                {new Date(inventory.scanned_at).toLocaleString(lang)}
              </p>
            </div>
            <Link
              href="/toolbox/?view=devices"
              className="font-medium text-primary hover:underline"
            >
              {t('toolbox.snapshot')}
            </Link>
          </div>
          {inventory.container && <Hint>{t('toolbox.container_hint')}</Hint>}
          <div className={fieldRow}>
            <Field label={t('toolbox.query')}>
              <Input
                value={query}
                onChange={(event) => {
                  setQuery(event.target.value);
                  setLimit(40);
                }}
              />
            </Field>
            <Field label={t('toolbox.status')}>
              <Select
                value={status}
                onChange={(event) => {
                  setStatus(event.target.value);
                  setLimit(40);
                }}
              >
                <option value="">{t('toolbox.all_statuses')}</option>
                {statuses.map((item) => (
                  <option key={item} value={item}>
                    {t(`toolbox.status_${item}`)}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          {rows.length ? (
            <div className="overflow-x-auto">
              <table className={tableClass}>
                <thead className={tableHeader}>
                  <tr>
                    <th>{t('toolbox.tool')}</th>
                    <th>{t('toolbox.status')}</th>
                    <th>{t('toolbox.binary')}</th>
                    <th>{t('toolbox.package_version')}</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border">
                  {rows.slice(0, limit).map(({ tool, item }) => {
                    return (
                      <tr key={tool.slug}>
                        <td>
                          <ToolLink slug={tool.slug} name={tool.name} icon />
                        </td>
                        <td>
                          <StatusLabel detection={item} />
                        </td>
                        <td className="font-mono">{item.binary ?? '—'}</td>
                        <td className="font-mono">{item.version ?? '—'}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          ) : (
            <Hint>{t('toolbox.no_matches')}</Hint>
          )}
          {rows.length > limit && (
            <Button size="sm" variant="secondary" onClick={() => setLimit(limit + 40)}>
              {t('toolbox.more')} ({rows.length - limit})
            </Button>
          )}
        </>
      )}
    </Panel>
  );
}

function exportDevice(device: Device) {
  const file = { format: 'toolbook-inventory-v1', name: device.name, inventory: device.inventory };
  const url = URL.createObjectURL(
    new Blob([JSON.stringify(file, null, 2)], { type: 'application/json' }),
  );
  const link = document.createElement('a');
  link.href = url;
  link.download = 'toolbook-inventory.json';
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function DevicesPanel({
  devices,
  inventory,
  save,
  saving,
  index,
}: {
  devices: Device[];
  inventory?: Inventory;
  save: SavePreferences;
  saving: boolean;
  index: ToolIndex;
}) {
  const { t, lang } = useI18n();
  const [name, setName] = useState('');
  const [first, setFirst] = useState('');
  const [second, setSecond] = useState('');
  const [importError, setImportError] = useState(false);
  const [onlyDifferences, setOnlyDifferences] = useState(true);
  const [limit, setLimit] = useState(40);
  const a = devices.find((device) => device.id === first);
  const b = devices.find((device) => device.id === second);
  const slugs =
    a && b
      ? [...new Set([...Object.keys(a.inventory.tools), ...Object.keys(b.inventory.tools)])].sort()
      : [];
  const rows =
    a && b
      ? slugs.filter((slug) => {
          const left = a.inventory.tools[slug];
          const right = b.inventory.tools[slug];
          return (
            !onlyDifferences ||
            left?.status !== right?.status ||
            left?.version !== right?.version ||
            left?.binary !== right?.binary
          );
        })
      : [];

  async function importDevice(file: File) {
    setImportError(false);
    try {
      if (file.size > 350_000) throw new Error('size');
      const value = JSON.parse(await file.text());
      if (
        value?.format !== 'toolbook-inventory-v1' ||
        typeof value.name !== 'string' ||
        !value.inventory
      )
        throw new Error('format');
      const item: Device = {
        id: crypto.randomUUID(),
        name: value.name,
        inventory: value.inventory,
      };
      if (await save({ devices: [...devices, item] })) {
        if (first) setSecond(item.id);
        else setFirst(item.id);
      }
    } catch {
      setImportError(true);
    }
  }

  return (
    <Panel title={t('toolbox.devices')} text={t('toolbox.devices_hint')}>
      <form
        className={fieldRow}
        onSubmit={async (event) => {
          event.preventDefault();
          if (!inventory || !name.trim()) return;
          const item = { name: name.trim(), id: crypto.randomUUID(), inventory };
          if (await save({ devices: [...devices, item] })) {
            setName('');
            if (first) setSecond(item.id);
            else setFirst(item.id);
          }
        }}
      >
        <Field label={t('toolbox.device_name')}>
          <Input
            value={name}
            maxLength={50}
            disabled={!inventory}
            onChange={(event) => setName(event.target.value)}
          />
        </Field>
        <Button
          type="submit"
          disabled={saving || !name.trim() || !inventory || devices.length >= 8}
          className="min-h-11"
        >
          {t('toolbox.snapshot')}
        </Button>
      </form>
      {!inventory && (
        <Link
          href="/toolbox/?view=inventory"
          className="block text-sm font-medium text-primary hover:underline"
        >
          {t('toolbox.scan_first')}
        </Link>
      )}
      <Field label={t('toolbox.import_snapshot')}>
        <input
          type="file"
          accept=".json,application/json"
          className="block w-full text-sm text-text-muted file:mr-2 file:rounded-md file:border file:border-border file:bg-surface-2 file:px-3 file:py-2 file:text-text"
          disabled={saving || devices.length >= 8}
          onChange={(event) => {
            const file = event.target.files?.[0];
            event.target.value = '';
            if (file) void importDevice(file);
          }}
        />
      </Field>
      {importError && (
        <p role="alert" className="text-sm text-risk-attack">
          {t('toolbox.import_error')}
        </p>
      )}
      {devices.length >= 8 && <Hint>{t('toolbox.device_limit')}</Hint>}
      {devices.length === 0 && <Hint>{t('toolbox.no_devices')}</Hint>}
      <ul className="divide-y divide-border">
        {devices.map((device) => (
          <li key={device.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
            <div>
              <p className="text-sm font-medium text-text">{device.name}</p>
              <p className="text-xs text-text-muted">
                {platform(device.inventory.os)} · {device.inventory.arch} ·{' '}
                {new Date(device.inventory.scanned_at).toLocaleString(lang)}
              </p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" variant="secondary" onClick={() => exportDevice(device)}>
                <Download size={14} aria-hidden="true" />
                {t('toolbox.export')}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                disabled={saving}
                aria-label={`${t('toolbox.remove')} ${device.name}`}
                onClick={() =>
                  void save({ devices: devices.filter((item) => item.id !== device.id) })
                }
              >
                {t('toolbox.remove')}
              </Button>
            </div>
          </li>
        ))}
      </ul>
      {devices.length >= 2 && (
        <div className="space-y-4 border-t border-border pt-4">
          <div className={fieldRow}>
            {[
              { label: 'first_device', value: first, other: second, change: setFirst },
              { label: 'second_device', value: second, other: first, change: setSecond },
            ].map(({ label, value, other, change }) => (
              <Field key={label} label={t(`toolbox.${label}`)}>
                <Select
                  value={devices.some((item) => item.id === value) ? value : ''}
                  onChange={(event) => {
                    change(event.target.value);
                    setLimit(40);
                  }}
                >
                  <option value="">{t('toolbox.select_device')}</option>
                  {devices.map((device) => (
                    <option key={device.id} value={device.id} disabled={device.id === other}>
                      {device.name}
                    </option>
                  ))}
                </Select>
              </Field>
            ))}
          </div>
          <label className="flex items-center gap-2 text-sm text-text-muted">
            <input
              type="checkbox"
              checked={onlyDifferences}
              className="accent-primary"
              onChange={(event) => {
                setOnlyDifferences(event.target.checked);
                setLimit(40);
              }}
            />
            {t('toolbox.differences')}
          </label>
          {a &&
            b &&
            (rows.length ? (
              <div className="overflow-x-auto">
                <table className={tableClass}>
                  <thead className={tableHeader}>
                    <tr>
                      <th>{t('toolbox.tool')}</th>
                      <th>{a.name}</th>
                      <th>{b.name}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-border">
                    {rows.slice(0, limit).map((slug) => (
                      <tr key={slug}>
                        <td>
                          {index.has(slug) ? (
                            <ToolLink slug={slug} name={index.get(slug)?.name} />
                          ) : (
                            slug
                          )}
                        </td>
                        {[a, b].map((device) => {
                          const detection = device.inventory.tools[slug];
                          return (
                            <td key={device.id}>
                              <StatusLabel detection={detection} />
                              <span className="ml-2 text-xs text-text-muted">
                                {[detection?.binary, detection?.version]
                                  .filter(Boolean)
                                  .join(' · ')}
                              </span>
                            </td>
                          );
                        })}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ) : (
              <Hint>{t('toolbox.no_differences')}</Hint>
            ))}
          {rows.length > limit && (
            <Button size="sm" variant="secondary" onClick={() => setLimit(limit + 40)}>
              {t('toolbox.more')}
            </Button>
          )}
        </div>
      )}
    </Panel>
  );
}

const installPlatforms: Record<string, string[]> = {
  apt: ['linux'],
  brew: ['linux', 'macos'],
  winget: ['windows'],
  scoop: ['windows'],
  choco: ['windows'],
};

export function CollectionsPanel({
  tools,
  index,
  collections,
  inventory,
  save,
  saving,
}: {
  tools: readonly ToolListItem[];
  index: ToolIndex;
  collections: Preferences['collections'];
  inventory?: Inventory;
  save: SavePreferences;
  saving: boolean;
}) {
  const { t } = useI18n();
  const [name, setName] = useState('');
  const [active, setActive] = useState('');
  const [slug, setSlug] = useState('');
  const [selectedOS, setSelectedOS] = useState('');
  const runtimeOS = inventory?.os === 'darwin' ? 'macos' : inventory?.os;
  const os =
    selectedOS ||
    (runtimeOS && ['linux', 'macos', 'windows'].includes(runtimeOS) ? runtimeOS : 'linux');
  const collection = collections.find((item) => item.id === active) ?? collections[0];
  const planned =
    collection?.slugs.flatMap((item) => {
      const tool = index.get(item);
      if (!tool || !tool.os.some((platform) => platform === os)) return [];
      const detection = os === runtimeOS ? inventory?.tools[item] : undefined;
      if (detection?.status === 'found' || detection?.status === 'package') return [];
      const methods = [
        ...new Set(
          tool.install?.flatMap(({ method, command }) => {
            if (
              method === 'url' ||
              (installPlatforms[method] && !installPlatforms[method].includes(os))
            )
              return [];
            if (method === 'brew' && os !== 'macos' && /(?:^|\s)--cask(?:\s|$)/.test(command))
              return [];
            return [method];
          }),
        ),
      ];
      const downloads = [
        ...new Set(
          tool.install?.flatMap(({ method, command }) => {
            const url =
              method === 'url' && !/\s/.test(command.trim())
                ? safeWebUrl(command.trim())
                : undefined;
            return url ? [url] : [];
          }),
        ),
      ];
      const project = githubRepo(tool.repo) ?? githubRepo(tool.homepage);
      const fallback = project
        ? `${project}/releases`
        : (safeWebUrl(tool.homepage) ?? safeWebUrl(tool.repo));
      return [{ tool, methods, downloads, fallback, detection }];
    }) ?? [];

  return (
    <div className="grid gap-4 xl:grid-cols-2">
      <Panel title={t('toolbox.collections')} text={t('toolbox.collections_hint')}>
        <form
          className={fieldRow}
          onSubmit={async (event) => {
            event.preventDefault();
            if (!name.trim()) return;
            const item = { id: crypto.randomUUID(), name: name.trim(), slugs: [] };
            if (await save({ collections: [...collections, item] })) {
              setActive(item.id);
              setName('');
            }
          }}
        >
          <Field label={t('toolbox.name')}>
            <Input
              required
              maxLength={50}
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
          </Field>
          <Button type="submit" disabled={saving || !name.trim()} className="min-h-11">
            {t('toolbox.create')}
          </Button>
        </form>
        {!collection ? (
          <Hint>{t('toolbox.no_collections')}</Hint>
        ) : (
          <>
            <div className={fieldRow}>
              <Field label={t('toolbox.collection')}>
                <Select
                  value={collection.id}
                  onChange={(event) => {
                    setActive(event.target.value);
                    setSlug('');
                  }}
                >
                  {collections.map((item) => (
                    <option key={item.id} value={item.id}>
                      {item.name}
                    </option>
                  ))}
                </Select>
              </Field>
              <Button
                variant="ghost"
                className="min-h-11"
                disabled={saving}
                aria-label={`${t('toolbox.remove')} ${collection.name}`}
                onClick={() =>
                  void save({
                    collections: collections.filter((item) => item.id !== collection.id),
                  })
                }
              >
                {t('toolbox.remove')}
              </Button>
            </div>
            <form
              className={fieldRow}
              onSubmit={async (event) => {
                event.preventDefault();
                if (!slug || collection.slugs.includes(slug)) return;
                if (
                  await save({
                    collections: collections.map((item) =>
                      item.id === collection.id ? { ...item, slugs: [...item.slugs, slug] } : item,
                    ),
                  })
                )
                  setSlug('');
              }}
            >
              <PickTool
                tools={tools.filter((item) => !collection.slugs.includes(item.slug))}
                value={slug}
                onChange={setSlug}
              />
              <Button
                type="submit"
                className="min-h-11"
                variant="secondary"
                disabled={!slug || saving}
              >
                {t('toolbox.add_tool')}
              </Button>
            </form>
            {!collection.slugs.length && <Hint>{t('toolbox.empty_collection')}</Hint>}
            <ul className="divide-y divide-border">
              {collection.slugs.map((item) => (
                <li
                  key={item}
                  className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm"
                >
                  {index.has(item) ? (
                    <ToolLink slug={item} name={index.get(item)?.name} icon />
                  ) : (
                    <span>{item}</span>
                  )}
                  <Button
                    size="sm"
                    variant="ghost"
                    aria-label={`${t('toolbox.remove')} ${index.get(item)?.name ?? item}`}
                    disabled={saving}
                    onClick={() =>
                      void save({
                        collections: collections.map((entry) =>
                          entry.id === collection.id
                            ? { ...entry, slugs: entry.slugs.filter((member) => member !== item) }
                            : entry,
                        ),
                      })
                    }
                  >
                    {t('toolbox.remove')}
                  </Button>
                </li>
              ))}
            </ul>
          </>
        )}
      </Panel>
      <Panel title={t('toolbox.plan')} text={t('toolbox.plan_hint')}>
        <Field label={t('toolbox.platform')}>
          <Select value={os} onChange={(event) => setSelectedOS(event.target.value)}>
            <option value="linux">Linux</option>
            <option value="macos">macOS</option>
            <option value="windows">Windows</option>
          </Select>
        </Field>
        {(!inventory || os !== runtimeOS) && <Hint>{t('toolbox.plan_no_scan')}</Hint>}
        {planned.length === 0 && (
          <Hint>{t(collection ? 'toolbox.no_plan' : 'toolbox.no_collections')}</Hint>
        )}
        <ul className="divide-y divide-border">
          {planned.map(({ tool, methods, downloads, fallback, detection }) => (
            <li key={tool.slug} className="space-y-2 py-3 text-sm">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <ToolLink slug={tool.slug} name={tool.name} icon install={methods.length > 0} />
                <StatusLabel detection={detection} />
              </div>
              {methods.length ? (
                <div className="flex flex-wrap gap-2">
                  {methods.map((method) => (
                    <Link
                      key={method}
                      href={`${toolHref(tool.slug)}&install=${encodeURIComponent(method)}#installation`}
                      aria-label={`${tool.name} · ${method}`}
                      className="rounded-md border border-border bg-surface-2 px-2.5 py-1 text-xs text-text hover:border-primary hover:text-primary"
                    >
                      {method}
                    </Link>
                  ))}
                </div>
              ) : downloads.length === 0 && !fallback ? (
                <p className="text-xs text-text-muted">{t('toolbox.no_method')}</p>
              ) : null}
              {downloads.length > 0 ? (
                <ul className="space-y-1">
                  {downloads.map((href) => (
                    <li key={href}>
                      <External href={href}>
                        {t('toolbox.download_source')} · {new URL(href).hostname}
                      </External>
                    </li>
                  ))}
                </ul>
              ) : methods.length === 0 && fallback ? (
                <External href={fallback}>{t('toolbox.project_docs')}</External>
              ) : null}
            </li>
          ))}
        </ul>
      </Panel>
    </div>
  );
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import { useI18n } from '@/lib/i18n';
import { CodeBlock } from '@/components/ui/CodeBlock';
import { Tabs } from '@/components/ui/Tabs';

type Os = 'linux' | 'windows';

// toolbook desktop has no Windows equivalent: install.ps1 already creates the
// Start Menu shortcut, no extra command needed.
const RUN: Record<Os, [string, string][]> = {
  linux: [
    ['toolbook', 'help.cmd_start'],
    ['toolbook start --app', 'help.cmd_app'],
    ['toolbook desktop', 'help.cmd_desktop'],
    ['toolbook stop', 'help.cmd_stop'],
    ['toolbook start --port 8080', 'help.cmd_port'],
  ],
  windows: [
    ['toolbook', 'help.cmd_start'],
    ['toolbook start --app', 'help.cmd_app'],
    ['toolbook stop', 'help.cmd_stop'],
    ['toolbook start --port 8080', 'help.cmd_port'],
  ],
};

const UPDATE: Record<Os, [string, string][]> = {
  linux: [
    ['sudo apt update && sudo apt upgrade', 'help.cmd_upgrade'],
    ['toolbook version', 'help.cmd_version'],
  ],
  windows: [
    ['irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex', 'help.cmd_update_win'],
    ['toolbook version', 'help.cmd_version'],
  ],
};

// Same on every OS, so it is not split per-tab.
const DATA_GROUP: [string, string][] = [
  ['toolbook backup NEW_DIRECTORY', 'help.cmd_backup'],
  ['toolbook restore FILE.zip', 'help.cmd_restore'],
  ['toolbook sync', 'help.cmd_sync'],
  ['toolbook validate data/', 'help.cmd_validate'],
];

function detectOs(): Os {
  if (typeof navigator === 'undefined') return 'linux';
  return /windows/i.test(navigator.userAgent) ? 'windows' : 'linux';
}

/** Plain-language cheat-sheet for running, updating and rescuing ToolBook. */
export function HelpSection() {
  const { t } = useI18n();
  const [os, setOs] = useState<Os>(detectOs);

  const groups: { title: string; items: [string, string][] }[] = [
    { title: 'help.group_run', items: RUN[os] },
    { title: 'help.group_update', items: UPDATE[os] },
    { title: 'help.group_data', items: DATA_GROUP },
  ];

  return (
    <div className="space-y-6">
      <section className="space-y-3 rounded-lg border border-border bg-surface p-4">
        <h2 className="text-lg font-medium text-text">{t('help.share_title')}</h2>
        <p className="text-sm text-text-muted">{t('help.share_local')}</p>
        <p className="text-sm text-text-muted">{t('help.share_connect')}</p>
        <div className="grid gap-4 lg:grid-cols-2">
          <div className="space-y-2">
            <h3 className="font-medium text-text">{t('help.share_tools')}</h3>
            <ol className="list-decimal space-y-1 pl-5 text-sm text-text-muted">
              <li>{t('help.share_tools_1')}</li>
              <li>{t('help.share_tools_2')}</li>
            </ol>
          </div>
          <div className="space-y-2">
            <h3 className="font-medium text-text">{t('help.share_note')}</h3>
            <ol className="list-decimal space-y-1 pl-5 text-sm text-text-muted">
              <li>{t('help.share_note_1')}</li>
              <li>{t('help.share_note_2')}</li>
            </ol>
          </div>
        </div>
      </section>

      <section className="space-y-5">
        <div>
          <h2 className="text-lg font-medium text-text">{t('help.commands_title')}</h2>
          <p className="text-sm text-text-muted">
            {t('help.commands_sub')} {t('help.copy_hint')}
          </p>
        </div>
        <Tabs
          items={[
            { id: 'linux', label: t('help.os_linux') },
            { id: 'windows', label: t('help.os_windows') },
          ]}
          activeId={os}
          onChange={(id) => setOs(id as Os)}
        />
        {groups.map((g) => (
          <div key={g.title} className="space-y-2">
            <h3 className="tb-eyebrow">{t(g.title)}</h3>
            <ul className="grid gap-3 lg:grid-cols-2">
              {g.items.map(([cmd, key]) => (
                <li
                  key={cmd}
                  className="space-y-2 rounded-lg border border-border bg-surface p-3.5 transition-colors hover:border-primary/40"
                >
                  <CodeBlock code={cmd} />
                  <p className="text-sm text-text-muted">{t(key)}</p>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </section>

      <div className="grid gap-4 lg:grid-cols-2">
        <section className="space-y-3 rounded-lg border border-border bg-surface p-4">
          <h2 className="font-medium text-text">{t('help.where_title')}</h2>
          <ul className="space-y-1 font-mono text-xs text-text">
            <li>Linux: ~/.config/ToolBook/</li>
            <li>macOS: ~/Library/Application Support/ToolBook/</li>
            <li>Windows: %AppData%\ToolBook\</li>
          </ul>
          <p className="text-sm text-text-muted">{t('help.where_body')}</p>
        </section>

        <section className="space-y-2 rounded-lg border border-border bg-surface p-4">
          <h2 className="font-medium text-text">{t('help.lost_title')}</h2>
          <ol className="list-decimal space-y-1 pl-5 text-sm text-text-muted">
            <li>{t('help.lost_1')}</li>
            <li>{t('help.lost_2')}</li>
            <li>{t('help.lost_3')}</li>
          </ol>
        </section>
      </div>
    </div>
  );
}

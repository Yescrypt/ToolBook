// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

'use client';

import { useI18n } from '@/lib/i18n';
import { CodeBlock } from '@/components/ui/CodeBlock';

// [command, i18n key of "what it does and when you need it"]
const COMMANDS: [string, string][] = [
  ['toolbook', 'help.cmd_start'],
  ['toolbook start --app', 'help.cmd_app'],
  ['toolbook desktop', 'help.cmd_desktop'],
  ['toolbook stop', 'help.cmd_stop'],
  ['toolbook start --port 8080', 'help.cmd_port'],
  ['sudo apt update && sudo apt upgrade', 'help.cmd_upgrade'],
  ['toolbook restore FILE.zip', 'help.cmd_restore'],
  ['toolbook sync', 'help.cmd_sync'],
  ['toolbook validate data/', 'help.cmd_validate'],
  ['toolbook version', 'help.cmd_version'],
];

/** Plain-language cheat-sheet for running, updating and rescuing ToolBook. */
export function HelpSection() {
  const { t } = useI18n();
  return (
    <div className="space-y-6">
      <section className="space-y-3 rounded-lg border border-border bg-surface p-4">
        <h2 className="font-medium text-text">{t('help.commands_title')}</h2>
        <p className="text-sm text-text-muted">{t('help.commands_sub')}</p>
        <ul className="space-y-4">
          {COMMANDS.map(([cmd, key]) => (
            <li key={cmd} className="space-y-1.5">
              <CodeBlock code={cmd} />
              <p className="text-sm text-text-muted">{t(key)}</p>
            </li>
          ))}
        </ul>
      </section>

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
  );
}

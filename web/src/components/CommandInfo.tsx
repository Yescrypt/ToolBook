// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import ReactMarkdown from 'react-markdown';
import { useI18n } from '@/lib/i18n';
import { osKey, targetKey } from '@/lib/labels';
import type { Command } from '@/lib/types';

export function CommandInfo({ command }: { command: Command }) {
  const { t, lang } = useI18n();
  const body = command.explanation[lang] ?? command.explanation.uz ?? command.explanation.en;
  if (!body) return null;

  return (
    <div className="space-y-3 border-t border-border px-4 py-3 text-sm">
      <p>
        <span className="font-medium text-text">{t('command.what_it_does')}: </span>
        <span className="text-text-muted">{body.summary}</span>
      </p>
      {body.flags && body.flags.length > 0 && (
        <div>
          <span className="font-medium text-text">{t('command.flags')}:</span>
          <dl className="mt-1 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
            {body.flags.map((f, i) => (
              <div className="contents" key={`${f.flag}-${i}`}>
                <dt className="font-mono text-text">{f.flag}</dt>
                <dd className="text-text-muted">{f.desc}</dd>
              </div>
            ))}
          </dl>
        </div>
      )}
      {body.example && (
        <p className="flex flex-wrap items-baseline gap-2">
          <span className="font-medium text-text">{t('command.example')}: </span>
          <code className="font-mono text-text-muted">{body.example}</code>
        </p>
      )}
      {body.notes && (
        <div className="prose-sm text-text-muted">
          <span className="font-medium text-text">{t('command.notes')}: </span>
          <ReactMarkdown skipHtml>{body.notes}</ReactMarkdown>
        </div>
      )}
      <p className="text-text-muted">
        {command.targets && command.targets.length > 0 && (
          <span>
            {t('command.targets')}: {command.targets.map((tk) => t(targetKey(tk))).join(', ')}
          </span>
        )}
        {command.os && command.os.length > 0 && (
          <span>
            {' · '}
            {t('command.os')}: {command.os.map((o) => t(osKey(o))).join(', ')}
          </span>
        )}
        {command.author && (
          <span>
            {' · '}
            {t('command.author')}: {command.author}
          </span>
        )}
      </p>
    </div>
  );
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import { Tabs } from '@/components/ui/Tabs';
import { CodeBlock } from '@/components/ui/CodeBlock';
import { useI18n } from '@/lib/i18n';
import type { Install } from '@/lib/types';

// A reference-only web tool's install command is just its own URL (no shell syntax).
const BARE_URL = /^https?:\/\/\S+$/;

export function InstallTabs({
  install,
  initialMethod,
}: {
  install: Install[];
  initialMethod?: string;
}) {
  const { t } = useI18n();
  const [active, setActive] = useState(initialMethod ?? install[0]?.method ?? '');
  const section = useRef<HTMLElement>(null);
  useEffect(() => {
    if (window.location.hash === '#installation')
      section.current?.scrollIntoView({ block: 'start' });
  }, []);
  const methods = [...new Set(install.map((entry) => entry.method))];
  const firstMethod = methods[0];
  if (firstMethod === undefined) return null;
  const current = methods.includes(active) ? active : firstMethod;
  const commands = [
    ...new Set(install.filter((entry) => entry.method === current).map((entry) => entry.command)),
  ];
  return (
    <section
      id="installation"
      ref={section}
      aria-labelledby="tool-install-heading"
      className="scroll-mt-4 rounded-xl border border-border bg-surface p-4 sm:p-5"
    >
      <h2 id="tool-install-heading" className="mb-2 text-base font-semibold text-text">
        {t('form.install')}
      </h2>
      <Tabs
        items={methods.map((method) => ({ id: method, label: method }))}
        activeId={current}
        onChange={setActive}
      />
      <div className="mt-3 space-y-2">
        {commands.map((command) => (
          <CodeBlock
            key={command}
            code={command.split(' && ').join(' &&\n')}
            copyText={command}
            openUrl={BARE_URL.test(command.trim()) ? command.trim() : undefined}
          />
        ))}
      </div>
    </section>
  );
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import { Tabs } from '@/components/ui/Tabs';
import { CodeBlock } from '@/components/ui/CodeBlock';
import type { Install } from '@/lib/types';

export function InstallTabs({ install }: { install: Install[] }) {
  const [active, setActive] = useState(install[0]?.method ?? '');
  if (install.length === 0) return null;
  const current = install.find((i) => i.method === active) ?? install[0]!;
  return (
    <div>
      <Tabs
        items={install.map((i) => ({ id: i.method, label: i.method }))}
        activeId={active || current.method}
        onChange={setActive}
      />
      <CodeBlock
        code={current.command.split(' && ').join(' &&\n')}
        copyText={current.command}
        className="mt-2"
      />
    </div>
  );
}

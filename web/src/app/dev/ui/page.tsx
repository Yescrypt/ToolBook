// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import { notFound } from 'next/navigation';
import { useI18n } from '@/lib/i18n';
import { Button } from '@/components/ui/Button';
import { IconButton } from '@/components/ui/IconButton';
import { Badge } from '@/components/ui/Badge';
import { RiskBadge } from '@/components/ui/RiskBadge';
import { TagChip } from '@/components/ui/TagChip';
import { Input } from '@/components/ui/Input';
import { Textarea } from '@/components/ui/Textarea';
import { Select } from '@/components/ui/Select';
import { Checkbox } from '@/components/ui/Checkbox';
import { Radio } from '@/components/ui/Radio';
import { Switch } from '@/components/ui/Switch';
import { Tabs } from '@/components/ui/Tabs';
import { Modal } from '@/components/ui/Modal';
import { Drawer } from '@/components/ui/Drawer';
import { Skeleton } from '@/components/ui/Skeleton';
import { EmptyState } from '@/components/ui/EmptyState';
import { Pagination } from '@/components/ui/Pagination';
import { CodeBlock } from '@/components/ui/CodeBlock';
import { Kbd } from '@/components/ui/Kbd';
import { useToast } from '@/components/ui/Toast';

export default function DevUiPage() {
  // Dev-only showcase (SPEC §20 P0) — blocked in the production export.
  if (process.env.NODE_ENV === 'production') {
    notFound();
  }

  const { t } = useI18n();
  const toast = useToast();
  const [modalOpen, setModalOpen] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [switchOn, setSwitchOn] = useState(false);
  const [tab, setTab] = useState('a');
  const [page, setPage] = useState(6);

  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-semibold text-text">{t('devui.title')}</h1>

      <section className="flex flex-wrap items-center gap-2">
        <Button variant="primary">Primary</Button>
        <Button variant="secondary">Secondary</Button>
        <Button variant="ghost">Ghost</Button>
        <Button variant="danger">Danger</Button>
        <Button size="sm">Small</Button>
        <IconButton aria-label={t('code.copy')} onClick={() => toast.show(t('code.copied'))}>
          ⧉
        </IconButton>
      </section>

      <section className="flex flex-wrap items-center gap-2">
        <Badge>Badge</Badge>
        <RiskBadge risk="passive" label="passive" />
        <RiskBadge risk="noisy" label="noisy" />
        <RiskBadge risk="attack" label="attack" />
        <TagChip>recon</TagChip>
        <Kbd>Ctrl</Kbd>
      </section>

      <section className="grid max-w-md gap-2">
        <Input placeholder="Input" />
        <Textarea placeholder="Textarea" rows={2} />
        <Select defaultValue="">
          <option value="" disabled>
            Select…
          </option>
          <option value="x">X</option>
        </Select>
        <Checkbox id="dev-checkbox" label="Checkbox" />
        <Radio id="dev-radio" name="dev-radio" label="Radio" />
        <Switch checked={switchOn} onChange={setSwitchOn} label="Switch" />
      </section>

      <section>
        <Tabs
          items={[
            { id: 'a', label: 'Tab A' },
            { id: 'b', label: 'Tab B' },
          ]}
          activeId={tab}
          onChange={setTab}
        />
      </section>

      <section className="flex flex-wrap items-center gap-2">
        <Button onClick={() => setModalOpen(true)}>Open modal</Button>
        <Button onClick={() => setDrawerOpen(true)}>Open drawer</Button>
      </section>
      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title="Demo modal">
        <p className="text-text">Modal content.</p>
      </Modal>
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} title="Demo drawer">
        <p className="text-text">Drawer content.</p>
      </Drawer>

      <section className="max-w-sm space-y-2">
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-2/3" />
      </section>

      <section>
        <EmptyState title="Bo'sh holat" description="Hali hech narsa yo'q." />
      </section>

      <section>
        <CodeBlock code="nmap -sV -p 1-1000 10.0.0.1" />
      </section>

      <section>
        <Pagination page={page} totalPages={19} onPageChange={setPage} />
      </section>
    </div>
  );
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

'use client';

import Link from 'next/link';
import { Workflow as WorkflowIcon } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { langText, riskKey } from '@/lib/labels';
import { useWorkflows } from '@/hooks/useWorkflows';
import { Skeleton } from '@/components/ui/Skeleton';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { RiskBadge } from '@/components/ui/RiskBadge';

export function WorkflowsPageClient() {
  const { t, lang } = useI18n();
  const { data: workflows, isLoading, isError, refetch } = useWorkflows();

  if (isLoading) {
    return (
      <div className="space-y-3">
        {Array.from({ length: 3 }, (_, i) => (
          <Skeleton key={i} className="h-20 w-full" />
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <EmptyState
        title={t('error.load_failed')}
        action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
      />
    );
  }

  if (!workflows || workflows.length === 0) {
    return <EmptyState icon={<WorkflowIcon size={32} />} title={t('workflows.empty')} />;
  }

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-semibold text-text">{t('nav.workflows')}</h1>
      <div className="space-y-2">
        {workflows.map((wf) => (
          <Link
            key={wf.slug}
            href={`/workflow?slug=${encodeURIComponent(wf.slug)}`}
            className="flex items-center justify-between gap-3 rounded-lg border border-border bg-surface p-4 hover:bg-surface-2"
          >
            <div>
              <p className="font-medium text-text">{langText(wf.title, lang)}</p>
              {wf.description && (
                <p className="text-sm text-text-muted">{langText(wf.description, lang)}</p>
              )}
            </div>
            <RiskBadge risk={wf.risk} label={t(riskKey(wf.risk))} />
          </Link>
        ))}
      </div>
    </div>
  );
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useSearchParams } from 'next/navigation';
import { useQueries } from '@tanstack/react-query';
import { useI18n } from '@/lib/i18n';
import { langText, riskKey, targetKey } from '@/lib/labels';
import { apiGet } from '@/lib/api';
import { useWorkflow } from '@/hooks/useWorkflows';
import { useActiveTarget } from '@/hooks/useTargets';
import { usePlaceholderDefaults } from '@/hooks/useSettings';
import { fillCommand, valuesFor } from '@/lib/placeholders';
import { useToast } from '@/components/ui/Toast';
import { Skeleton } from '@/components/ui/Skeleton';
import { NotFoundState } from '@/components/NotFoundState';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { Badge } from '@/components/ui/Badge';
import { RiskBadge } from '@/components/ui/RiskBadge';
import { WorkflowStepRow } from '@/components/WorkflowStepRow';
import type { Command } from '@/lib/types';

export function WorkflowPageClient() {
  const { t, lang } = useI18n();
  const { show } = useToast();
  const searchParams = useSearchParams();
  const slug = searchParams.get('slug') ?? '';
  const { data: workflow, isLoading, isError } = useWorkflow(slug);
  const activeTarget = useActiveTarget();
  const placeholderDefaults = usePlaceholderDefaults();

  const commandIds = (workflow?.steps ?? [])
    .map((s) => s.command_id)
    .filter((id): id is string => !!id);
  const commandQueries = useQueries({
    queries: commandIds.map((id) => ({
      queryKey: ['command', id],
      queryFn: () => apiGet<Command>(`/commands/${encodeURIComponent(id)}`),
    })),
  });

  if (!slug) return <NotFoundState title={t('workflow.not_found')} />;
  if (isLoading) return <Skeleton className="h-64 w-full" />;
  if (isError || !workflow) return <NotFoundState title={t('workflow.not_found')} />;

  function handleCopyAll() {
    if (!workflow) return;
    const byId = new Map<string, Command>();
    for (const q of commandQueries) {
      if (q.data) byId.set(q.data.id, q.data);
    }
    const values = valuesFor(activeTarget, placeholderDefaults);
    const lines: string[] = [];
    let anyUnfilled = false;
    for (const step of [...workflow.steps].sort((a, b) => a.order - b.order)) {
      const raw = step.command_id ? byId.get(step.command_id)?.command : step.inline?.command;
      if (!raw) continue;
      const { filled, unfilled } = fillCommand(raw, values);
      if (unfilled.length > 0) anyUnfilled = true;
      lines.push(filled);
    }
    void navigator.clipboard.writeText(lines.join('\n'));
    show(anyUnfilled ? t('command.placeholder_unfilled') : t('code.copied'));
  }

  const description = workflow.description ? langText(workflow.description, lang) : '';

  return (
    <div className="space-y-4">
      <div className="space-y-2 border-b border-border pb-4">
        <h1 className="text-xl font-semibold text-text">{langText(workflow.title, lang)}</h1>
        {description && <p className="text-text-muted">{description}</p>}
        <div className="flex flex-wrap items-center gap-1.5">
          <RiskBadge risk={workflow.risk} label={t(riskKey(workflow.risk))} />
          {workflow.targets?.map((tk) => (
            <Badge key={tk}>{t(targetKey(tk))}</Badge>
          ))}
        </div>
        <Button size="sm" onClick={handleCopyAll}>
          {t('workflow.copy_all')}
        </Button>
      </div>
      <div className="space-y-3">
        {[...workflow.steps]
          .sort((a, b) => a.order - b.order)
          .map((step) => (
            <WorkflowStepRow key={step.order} step={step} />
          ))}
      </div>
    </div>
  );
}

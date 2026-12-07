// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useSearchParams } from 'next/navigation';
import { useI18n } from '@/lib/i18n';
import { useTool } from '@/hooks/useTools';
import { useCommand } from '@/hooks/useCommands';
import { CommandForm } from '@/components/CommandForm';
import { ToolForm } from '@/app/new/ToolForm';
import { Skeleton } from '@/components/ui/Skeleton';
import { NotFoundState } from '@/components/NotFoundState';
import { EmptyState } from '@/components/ui/EmptyState';

function EditCommand({ id, toolSlug }: { id: string; toolSlug: string }) {
  const { t } = useI18n();
  const { data: command, isLoading, isError } = useCommand(id);
  if (isLoading) return <Skeleton className="h-64 w-full max-w-4xl" />;
  if (isError || !command) return <EmptyState title={t('error.load_failed')} />;
  return <CommandForm toolSlug={toolSlug} command={command} />;
}

function EditTool({ slug }: { slug: string }) {
  const { t } = useI18n();
  const { data: tool, isLoading, isError } = useTool(slug);
  if (isLoading) return <Skeleton className="h-64 w-full max-w-4xl" />;
  if (isError || !tool) return <NotFoundState title={t('tool.not_found')} />;
  return <ToolForm tool={tool} />;
}

export function EditPageClient() {
  const { t } = useI18n();
  const searchParams = useSearchParams();
  const id = searchParams.get('id');
  const toolSlug = searchParams.get('tool') ?? '';

  if (id && toolSlug) return <EditCommand id={id} toolSlug={toolSlug} />;
  if (toolSlug) return <EditTool slug={toolSlug} />;
  return <EmptyState title={t('error.load_failed')} />;
}

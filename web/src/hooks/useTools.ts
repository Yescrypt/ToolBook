// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import { useQuery } from '@tanstack/react-query';
import { apiGet, toQuery } from '@/lib/api';
import type { Page, SectionSummary, ToolDetail, ToolListItem } from '@/lib/types';

export function useSections() {
  return useQuery({
    queryKey: ['sections'],
    queryFn: () => apiGet<SectionSummary[]>('/sections'),
    staleTime: 60_000,
  });
}

export function useTools(section: string, q: string, page: number, enabled = true) {
  return useQuery({
    queryKey: ['tools', section, q, page],
    queryFn: () => apiGet<Page<ToolListItem>>(`/tools${toQuery({ section, q, page })}`),
    enabled,
    staleTime: 30_000,
  });
}

export function useTool(slug: string) {
  return useQuery({
    queryKey: ['tool', slug],
    queryFn: () => apiGet<ToolDetail>(`/tools/${encodeURIComponent(slug)}`),
    enabled: slug !== '',
    staleTime: 30_000,
  });
}

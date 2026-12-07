// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPatch, apiPost, toQuery } from '@/lib/api';
import type {
  Command,
  Explanation,
  LangText,
  OS,
  Page,
  Risk,
  SearchResult,
  Tag,
  TargetKind,
} from '@/lib/types';

export interface CommandFilters {
  category?: string;
  q?: string;
  tags?: Tag[];
  risk?: Risk;
  // P4: wired through to the API already, but no UI sets these yet — the
  // "faqat targetga moslar" switch needs TargetBar's active-target concept
  // (SPEC §9.3), which doesn't exist until P4.
  target?: TargetKind;
  matchOnly?: boolean;
}

export interface SearchFilters {
  section?: string;
  tool?: string;
  tags?: Tag[];
  risk?: Risk;
  target?: TargetKind;
}

/** Shared shape so CommandList can prefetch the next page with the exact
 * same key/fetch a live useCommands() call would use. */
export function commandsQueryOptions(toolSlug: string, filters: CommandFilters, page: number) {
  const query = toQuery({
    category: filters.category,
    q: filters.q,
    tags: filters.tags?.join(','),
    risk: filters.risk,
    target: filters.target,
    match_only: filters.matchOnly,
    page,
  });
  return {
    queryKey: ['commands', toolSlug, filters, page] as const,
    queryFn: () => apiGet<Page<Command>>(`/tools/${encodeURIComponent(toolSlug)}/commands${query}`),
  };
}

export function useCommands(toolSlug: string, filters: CommandFilters, page: number) {
  return useQuery({
    ...commandsQueryOptions(toolSlug, filters, page),
    enabled: toolSlug !== '',
    staleTime: 15_000,
  });
}

export function useCommand(id: string) {
  return useQuery({
    queryKey: ['command', id],
    queryFn: () => apiGet<Command>(`/commands/${encodeURIComponent(id)}`),
    enabled: id !== '',
  });
}

export function searchQueryOptions(q: string, filters: SearchFilters, page: number) {
  const query = toQuery({
    q,
    section: filters.section,
    tool: filters.tool,
    tags: filters.tags?.join(','),
    risk: filters.risk,
    target: filters.target,
    page,
  });
  return {
    queryKey: ['search', q, filters, page] as const,
    queryFn: () => apiGet<Page<SearchResult>>(`/search${query}`),
  };
}

export function useSearch(q: string, filters: SearchFilters, page: number) {
  return useQuery({
    ...searchQueryOptions(q, filters, page),
    enabled: q.trim() !== '',
    staleTime: 15_000,
  });
}

export interface CommandInput {
  category: string;
  title: LangText;
  command: string;
  explanation: Explanation;
  targets?: TargetKind[];
  tags?: Tag[];
  risk: Risk;
  os?: OS[];
  author?: string;
}

function invalidateCommandQueries(
  qc: ReturnType<typeof useQueryClient>,
  toolSlug: string,
  id?: string,
) {
  void qc.invalidateQueries({ queryKey: ['commands', toolSlug] });
  void qc.invalidateQueries({ queryKey: ['search'] });
  // category tab counts, tool cards and sidebar counters all derive from command counts
  void qc.invalidateQueries({ queryKey: ['tool', toolSlug] });
  void qc.invalidateQueries({ queryKey: ['tools'] });
  void qc.invalidateQueries({ queryKey: ['sections'] });
  if (id) void qc.invalidateQueries({ queryKey: ['command', id] });
}

export function useCreateCommand(toolSlug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CommandInput) =>
      apiPost<Command>(`/tools/${encodeURIComponent(toolSlug)}/commands`, input),
    onSuccess: () => invalidateCommandQueries(qc, toolSlug),
  });
}

export function usePatchCommand(toolSlug: string, id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: Partial<CommandInput>) =>
      apiPatch<Command>(`/commands/${encodeURIComponent(id)}`, input),
    onSuccess: () => invalidateCommandQueries(qc, toolSlug, id),
  });
}

export function useDeleteCommand(toolSlug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiDelete(`/commands/${encodeURIComponent(id)}`),
    onSuccess: () => invalidateCommandQueries(qc, toolSlug),
  });
}

export interface DuplicateCheckResult {
  duplicate: string | null;
  near: string[];
}

export function useCheckDuplicate() {
  return useMutation({
    mutationFn: (input: { tool: string; command: string }) =>
      apiPost<DuplicateCheckResult>('/commands/check-duplicate', input),
  });
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { bumpIconRev } from '@/components/ToolIcon';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPatch, apiPost, apiUpload, toQuery } from '@/lib/api';
import type {
  Category,
  Icon,
  Install,
  LangText,
  OS,
  Page,
  SectionSummary,
  Tag,
  ToolDetail,
  ToolListItem,
} from '@/lib/types';

export function useSections() {
  return useQuery({
    queryKey: ['sections'],
    queryFn: () => apiGet<SectionSummary[]>('/sections'),
    staleTime: 60_000,
  });
}

export function toolListQueryOptions(section: string, q: string, page: number) {
  return {
    queryKey: ['tools', section, q, page],
    queryFn: () => apiGet<Page<ToolListItem>>(`/tools${toQuery({ section, q, page })}`),
    staleTime: 30_000,
  };
}

export function useTools(section: string, q: string, page: number, enabled = true) {
  return useQuery({ ...toolListQueryOptions(section, q, page), enabled });
}

export function useToolDirectory(section = '') {
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: ['tools', 'directory', section],
    queryFn: async ({ signal }) => {
      const load = (page: number) =>
        queryClient.fetchQuery({
          ...toolListQueryOptions(section, '', page),
          staleTime: 0,
        });
      const first = await load(1);
      const tools = [...first.items];
      for (let page = 2; page <= first.pages; page++) {
        signal.throwIfAborted();
        tools.push(...(await load(page)).items);
      }
      return tools;
    },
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

export interface CreateToolInput {
  slug: string;
  name: string;
  section: string;
  extra_sections?: string[];
  description: LangText;
  homepage?: string;
  repo?: string;
  os?: OS[];
  tags?: Tag[];
  install?: Install[];
}

export type PatchToolInput = Partial<Omit<CreateToolInput, 'slug'>> & { icon?: Icon };

function invalidateIcon(qc: ReturnType<typeof useQueryClient>, slug: string) {
  bumpIconRev();
  invalidateToolQueries(qc, slug);
}

function invalidateToolQueries(qc: ReturnType<typeof useQueryClient>, slug?: string) {
  void qc.invalidateQueries({ queryKey: ['tools'] });
  void qc.invalidateQueries({ queryKey: ['sections'] });
  if (slug) void qc.invalidateQueries({ queryKey: ['tool', slug] });
}

export function useCreateTool() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateToolInput) => apiPost<ToolDetail>('/tools', input),
    onSuccess: (tool) => invalidateToolQueries(qc, tool.slug),
  });
}

export function usePatchTool(slug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: PatchToolInput) =>
      apiPatch<ToolDetail>(`/tools/${encodeURIComponent(slug)}`, input),
    onSuccess: () => invalidateToolQueries(qc, slug),
  });
}

export function useDeleteTool() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (slug: string) => apiDelete(`/tools/${encodeURIComponent(slug)}`),
    onSuccess: () => invalidateToolQueries(qc),
  });
}

export function useCreateCategory(toolSlug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { slug: string; order: number; name: LangText }) =>
      apiPost<Category>(`/tools/${encodeURIComponent(toolSlug)}/categories`, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tool', toolSlug] }),
  });
}

export function useUploadToolIcon(slug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (file: File) => {
      const form = new FormData();
      form.append('file', file);
      return apiUpload<{ type: string; value: string }>(
        `/tools/${encodeURIComponent(slug)}/icon`,
        form,
      );
    },
    onSuccess: () => invalidateIcon(qc, slug),
  });
}

export function useSetToolIconFromUrl(slug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (url: string) =>
      apiPost<{ type: string; value: string }>(`/tools/${encodeURIComponent(slug)}/icon/url`, {
        url,
      }),
    onSuccess: () => invalidateIcon(qc, slug),
  });
}

export function useSetToolIcon(slug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (icon: Icon) =>
      apiPatch<ToolDetail>(`/tools/${encodeURIComponent(slug)}`, { icon }),
    onSuccess: () => invalidateIcon(qc, slug),
  });
}

export function useSearchSimpleIcons(query: string) {
  return useQuery({
    queryKey: ['simpleicons-search', query],
    queryFn: () =>
      apiGet<{ items: string[] }>(`/icons/simpleicons/search${toQuery({ q: query, limit: 24 })}`),
    enabled: query.trim() !== '',
    staleTime: 60_000,
  });
}

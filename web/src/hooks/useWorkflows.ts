// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPatch, apiPost } from '@/lib/api';
import type { Workflow } from '@/lib/types';

export function useWorkflows() {
  return useQuery({
    queryKey: ['workflows'],
    queryFn: () => apiGet<Workflow[]>('/workflows'),
    staleTime: 30_000,
  });
}

export function useWorkflow(slug: string) {
  return useQuery({
    queryKey: ['workflow', slug],
    queryFn: () => apiGet<Workflow>(`/workflows/${encodeURIComponent(slug)}`),
    enabled: slug !== '',
    staleTime: 30_000,
  });
}

export type WorkflowInput = Omit<Workflow, 'created' | 'updated'>;

function invalidateWorkflowQueries(qc: ReturnType<typeof useQueryClient>, slug?: string) {
  void qc.invalidateQueries({ queryKey: ['workflows'] });
  if (slug) void qc.invalidateQueries({ queryKey: ['workflow', slug] });
}

export function useCreateWorkflow() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: WorkflowInput) => apiPost<Workflow>('/workflows', input),
    onSuccess: (wf) => invalidateWorkflowQueries(qc, wf.slug),
  });
}

export function usePatchWorkflow(slug: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: Partial<WorkflowInput>) =>
      apiPatch<Workflow>(`/workflows/${encodeURIComponent(slug)}`, input),
    onSuccess: () => invalidateWorkflowQueries(qc, slug),
  });
}

export function useDeleteWorkflow() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (slug: string) => apiDelete(`/workflows/${encodeURIComponent(slug)}`),
    onSuccess: () => invalidateWorkflowQueries(qc),
  });
}

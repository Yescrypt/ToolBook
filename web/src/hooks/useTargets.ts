// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiPost, apiPut, apiUpload, apiGet } from '@/lib/api';
import type { Target, TargetKind } from '@/lib/types';

const TARGETS_KEY = ['targets'];

export function useTargets() {
  return useQuery({
    queryKey: TARGETS_KEY,
    queryFn: () => apiGet<Target[]>('/targets'),
    staleTime: 10_000,
  });
}

export function useActiveTarget(): Target | null {
  const { data } = useTargets();
  return data?.find((t) => t.active) ?? null;
}

export function useAddTarget() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { kind: TargetKind; value: string; label?: string }) =>
      apiPost<Target>('/targets', input),
    onSuccess: () => qc.invalidateQueries({ queryKey: TARGETS_KEY }),
  });
}

export function useActivateTarget() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiPut<Target>(`/targets/${id}/activate`),
    onSuccess: () => qc.invalidateQueries({ queryKey: TARGETS_KEY }),
  });
}

export function useDeleteTarget() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiDelete(`/targets/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: TARGETS_KEY }),
  });
}

export interface UploadDomainsResult {
  accepted: number;
  rejected: number;
  target: Target;
}

export function useUploadDomainsFile() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (file: File) => {
      const form = new FormData();
      form.append('file', file);
      return apiUpload<UploadDomainsResult>('/targets/file', form);
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: TARGETS_KEY }),
  });
}

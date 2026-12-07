// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiGet, apiPost, apiPut } from '@/lib/api';

export interface UpdateInfo {
  current: string;
  latest?: string;
  available: boolean;
  method: 'apt' | 'standalone' | 'docker' | 'dev' | 'off';
  command?: string;
  release_url?: string;
  can_apply: boolean;
  check_error?: boolean;
  enabled: boolean;
}

const KEY = ['update'];

export function useUpdateInfo() {
  return useQuery({
    queryKey: KEY,
    queryFn: () => apiGet<UpdateInfo>('/update'),
    staleTime: 60 * 60 * 1000,
    retry: false,
  });
}

/** Manual "check now": bypasses the server's 24 h cache. */
export function useCheckUpdateNow() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiGet<UpdateInfo>('/update?force=1'),
    onSuccess: (d) => qc.setQueryData(KEY, d),
  });
}

export function useSetUpdateCheck() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (enabled: boolean) => apiPut<void>('/settings/update', { enabled }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  });
}

export function useApplyUpdate() {
  return useMutation({
    mutationFn: () => apiPost<{ restart_required: boolean }>('/update/apply'),
  });
}

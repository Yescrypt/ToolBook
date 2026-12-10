// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { useIsMutating, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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
const APPLY_KEY = ['apply-update'];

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
  const client = useQueryClient();
  const pending = useIsMutating({ mutationKey: APPLY_KEY }) > 0;
  const mutation = useMutation({
    mutationKey: APPLY_KEY,
    mutationFn: () => apiPost<{ restart_required: boolean }>('/update/apply'),
    onSuccess: ({ restart_required }) => {
      if (restart_required) reloadWhenRestarted(client.getQueryData<UpdateInfo>(KEY)?.current);
    },
  });
  return { ...mutation, isPending: pending };
}
/** After a one-click update the server restarts itself; reload once the new version answers. */
function reloadWhenRestarted(oldVersion: string | undefined) {
  const started = Date.now();
  const timer = window.setInterval(() => {
    if (Date.now() - started > 90_000) {
      window.clearInterval(timer); // give up: the banner already says how to restart by hand
      return;
    }
    fetch('/api/v1/health')
      .then((r) => (r.ok ? (r.json() as Promise<{ version?: string }>) : null))
      .then((h) => {
        if (h?.version && h.version !== oldVersion) {
          window.clearInterval(timer);
          window.location.reload();
        }
      })
      .catch(() => undefined); // server is between versions
  }, 1500);
}

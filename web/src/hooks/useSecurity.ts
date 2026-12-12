// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiGet, apiPost, apiPut } from '@/lib/api';

export interface SecurityComponent {
  name: string;
  ecosystem: 'Go' | 'npm';
  version: string;
  kind: 'toolchain' | 'server' | 'web';
  latest?: string;
  outdated: boolean;
  /** its version is set by this other module (updated together with it) */
  pinned_by?: string;
  vulns?: string[];
}

export interface SecurityVuln {
  id: string;
  aliases?: string[];
  summary: string;
  component: string;
  fixed?: string;
  url: string;
}

export interface SecurityReport {
  components: SecurityComponent[];
  vulns: SecurityVuln[];
  checked_at?: string;
  error?: string;
  /** a check is running right now (the server checks by itself daily) */
  checking: boolean;
  auto_enabled: boolean;
}

const KEY = ['security'];

/** The component list and the last check. The server re-checks daily on its
 *  own; while a check runs (or none has finished yet) this polls for the result. */
export function useSecurityReport() {
  return useQuery({
    queryKey: KEY,
    queryFn: () => apiGet<SecurityReport>('/security'),
    refetchInterval: (q) =>
      q.state.data?.checking || (q.state.data?.auto_enabled && !q.state.data.checked_at)
        ? 4000
        : false,
  });
}

/** Checks OSV.dev and the package registries (sends only package names + versions). */
export function useSecurityCheck() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiPost<SecurityReport>('/security/check?force=1'),
    onSuccess: (d) => qc.setQueryData(KEY, d),
  });
}


export function useSetSecurityCheck() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (enabled: boolean) => apiPut<void>('/settings/security', { enabled }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  });
}

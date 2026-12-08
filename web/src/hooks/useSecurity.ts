// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiGet, apiPost } from '@/lib/api';

export interface SecurityComponent {
  name: string;
  ecosystem: 'Go' | 'npm';
  version: string;
  kind: 'toolchain' | 'server' | 'web';
  latest?: string;
  outdated: boolean;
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
}

const KEY = ['security'];

/** The component list and the last check — never goes online by itself. */
export function useSecurityReport() {
  return useQuery({ queryKey: KEY, queryFn: () => apiGet<SecurityReport>('/security') });
}

/** Checks OSV.dev and the package registries (sends only package names + versions). */
export function useSecurityCheck() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiPost<SecurityReport>('/security/check?force=1'),
    onSuccess: (d) => qc.setQueryData(KEY, d),
  });
}

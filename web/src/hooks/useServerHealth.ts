// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useQuery } from '@tanstack/react-query';
import { apiGet } from '@/lib/api';
import { APP_VERSION } from '@/lib/version';

// Polls GET /health so the topbar can show "server unreachable" (SPEC
// §9.8) instead of every list silently failing with no explanation.
export function useServerHealth() {
  const { isError } = useQuery({
    queryKey: ['health'],
    queryFn: () => apiGet<{ status: string; version?: string }>('/health'),
    refetchInterval: 15_000,
    retry: false,
  });
  return { unreachable: isError };
}

/** The running binary's version (from /health); dev builds report "dev". */
export function useAppVersion(): string {
  const { data } = useQuery({
    queryKey: ['health'],
    queryFn: () => apiGet<{ status: string; version?: string }>('/health'),
    refetchInterval: 15_000,
    retry: false,
  });
  return !data?.version || data.version === 'dev' ? APP_VERSION : data.version.replace(/^v/, '');
}

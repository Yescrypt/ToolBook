// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import { useQuery } from '@tanstack/react-query';
import { apiGet } from '@/lib/api';

// Polls GET /health so the topbar can show "server unreachable" (SPEC
// §9.8) instead of every list silently failing with no explanation.
export function useServerHealth() {
  const { isError } = useQuery({
    queryKey: ['health'],
    queryFn: () => apiGet<{ status: string }>('/health'),
    refetchInterval: 15_000,
    retry: false,
  });
  return { unreachable: isError };
}

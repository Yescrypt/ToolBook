// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useQuery } from '@tanstack/react-query';
import { apiGet } from '@/lib/api';

export interface BackupStatus {
  user_commands: number;
  user_tools: number;
  last_export: string;
  remind: boolean;
}

export function useBackupStatus() {
  return useQuery({
    queryKey: ['backup', 'status'],
    queryFn: () => apiGet<BackupStatus>('/backup/status'),
    staleTime: 10 * 60 * 1000,
    retry: false,
  });
}

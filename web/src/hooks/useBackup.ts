// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation } from '@tanstack/react-query';
import { apiUpload } from '@/lib/api';

export interface ImportReport {
  manifest?: {
    app_version: string;
    schema_version: number;
    created: string;
    includes_local_only: boolean;
  };
  tools_added: number;
  tools_updated: number;
  workflows_added: number;
  workflows_updated: number;
  icons_restored: number;
  local_only_restored: boolean;
  errors: { file: string; message: string }[];
  dry_run: boolean;
}

export function useImportBackup() {
  return useMutation({
    mutationFn: ({ file, dryRun }: { file: File; dryRun: boolean }) => {
      const form = new FormData();
      form.append('file', file);
      return apiUpload<ImportReport>(`/import/backup?dry_run=${dryRun ? '1' : '0'}`, form);
    },
  });
}

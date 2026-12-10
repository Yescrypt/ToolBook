// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiUpload } from '@/lib/api';
import { bumpIconRev } from '@/components/ToolIcon';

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
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ file, dryRun }: { file: File; dryRun: boolean }) => {
      const form = new FormData();
      form.append('file', file);
      return apiUpload<ImportReport>(`/import/backup?dry_run=${dryRun ? '1' : '0'}`, form);
    },
    onSuccess: async (report, { dryRun }) => {
      if (dryRun) return;
      if (report.icons_restored > 0) bumpIconRev();
      await client.invalidateQueries();
    },
  });
}

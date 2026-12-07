// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiGet, apiPost, toQuery } from '@/lib/api';
import type { Category, Command, Page, Risk, Tool, ToolListItem } from '@/lib/types';

export type ImportStatus = 'valid' | 'fixed' | 'duplicate' | 'warning' | 'error';

export interface ImportItem {
  index: number;
  status: ImportStatus;
  command: Command;
  reasons: string[];
  duplicate_of?: string;
}

export interface ImportFix {
  line: number;
  col: number;
  msg: string;
}

export interface ImportParsed {
  format: 'tool_file' | 'bundle' | 'array';
  repaired_text: string;
  fixes: ImportFix[];
  tool: string;
  tool_exists: boolean;
  tool_info?: Tool;
  new_categories: Category[];
  items: ImportItem[];
  summary: {
    total: number;
    valid: number;
    fixed: number;
    duplicate: number;
    warning: number;
    error: number;
  };
}

export interface ImportParseInput {
  text: string;
  tool?: string;
  default_category?: string;
  default_risk?: Risk | '';
}

export interface ImportCommitInput {
  tool: string;
  tool_info?: Tool;
  categories: Category[];
  items: Command[];
  on_duplicate: 'skip' | 'overwrite';
}

export interface ImportCommitResult {
  added: number;
  overwritten: number;
  skipped: number;
  errors: { index: number; message: string }[];
  tool: string;
}

export function useImportParse() {
  return useMutation({
    mutationFn: (input: ImportParseInput) => apiPost<ImportParsed>('/import/parse', input),
  });
}

export function useImportFormat() {
  return useMutation({
    mutationFn: (text: string) =>
      apiPost<{ formatted_text: string; fixes: ImportFix[] }>('/import/format', { text }),
  });
}

export function useImportCommit() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: ImportCommitInput) => apiPost<ImportCommitResult>('/import/commit', input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['tools'] });
      void qc.invalidateQueries({ queryKey: ['tool'] });
      void qc.invalidateQueries({ queryKey: ['sections'] });
      void qc.invalidateQueries({ queryKey: ['commands'] });
    },
  });
}

export function useAiPrompt(tool: string, lang: 'uz' | 'en', enabled: boolean) {
  return useQuery({
    queryKey: ['ai-prompt', tool, lang],
    queryFn: () => apiGet<{ prompt: string }>(`/import/ai-prompt${toQuery({ tool, lang })}`),
    enabled,
    staleTime: 0,
  });
}

/** Every tool (first 100), for destination pickers. */
export function useAllTools() {
  return useQuery({
    queryKey: ['tools', 'all'],
    queryFn: () => apiGet<Page<ToolListItem>>('/tools?page=1'),
    staleTime: 30_000,
  });
}

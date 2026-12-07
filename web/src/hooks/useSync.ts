// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPost, apiPut } from '@/lib/api';

export interface SyncSettings {
  enabled: boolean;
  repo_path: string;
  remote: string;
  base: string;
  branch: string;
  upstream: string;
  time: string;
  has_token: boolean;
}

export type SyncSettingsInput = Partial<Omit<SyncSettings, 'has_token'>>;

export interface SyncLogEntry {
  id: number;
  started: string;
  finished: string;
  status: 'success' | 'error' | string;
  commit_sha?: string;
  pr_url?: string;
  message?: string;
}

export interface SyncStatus {
  running: boolean;
  last?: SyncLogEntry;
}

const SYNC_SETTINGS_KEY = ['settings', 'sync'];
const SYNC_STATUS_KEY = ['sync', 'status'];

export function useSyncSettings() {
  return useQuery({
    queryKey: SYNC_SETTINGS_KEY,
    queryFn: () => apiGet<SyncSettings>('/settings/sync'),
    staleTime: 10_000,
  });
}

export function useUpdateSyncSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: SyncSettingsInput) => apiPut<SyncSettings>('/settings/sync', input),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_SETTINGS_KEY }),
  });
}

export function useSetGithubToken() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (token: string) =>
      apiPut<{ has_token: boolean }>('/settings/github-token', { token }),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_SETTINGS_KEY }),
  });
}

export function useClearGithubToken() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiDelete('/settings/github-token'),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_SETTINGS_KEY }),
  });
}

/** Polls GET /sync/status so the topbar can show a warning dot on a failed run. */
export function useSyncStatus(enabled: boolean) {
  return useQuery({
    queryKey: SYNC_STATUS_KEY,
    queryFn: () => apiGet<SyncStatus>('/sync/status'),
    enabled,
    refetchInterval: (query) => (query.state.data?.running ? 5_000 : 30_000),
  });
}

export function useTriggerSync() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiPost<void>('/sync/run'),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_STATUS_KEY }),
  });
}

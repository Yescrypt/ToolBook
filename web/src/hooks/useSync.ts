// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPost, apiPut } from '@/lib/api';
import type { ImportReport } from './useBackup';

export interface SyncSettings {
  enabled: boolean;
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

export interface DeviceCode {
  user_code: string;
  verification_uri: string;
  expires_at: string;
}

export interface BackupState {
  running: boolean;
  at?: string;
  status?: 'success' | 'no_changes' | 'error' | string;
  error?: string;
  repo_url?: string;
}

export interface SyncStatus {
  /** a share (fork + PR) run is in progress */
  running: boolean;
  last?: SyncLogEntry;
  login_configured: boolean;
  connected: boolean;
  login?: string;
  device?: DeviceCode;
  device_error?: string;
  backup: BackupState;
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
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: SYNC_SETTINGS_KEY });
      qc.invalidateQueries({ queryKey: SYNC_STATUS_KEY });
    },
  });
}

/** Polls GET /sync/status so the topbar can show a warning dot on a failed run. */
export function useSyncStatus(enabled: boolean) {
  return useQuery({
    queryKey: SYNC_STATUS_KEY,
    queryFn: () => apiGet<SyncStatus>('/sync/status'),
    enabled,
    // fast while something is in flight (a login waiting for approval, a backup, a share)
    refetchInterval: (query) => {
      const d = query.state.data;
      return d?.running || d?.device || d?.backup?.running ? 2_000 : 30_000;
    },
  });
}

export function useTriggerSync() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiPost<void>('/sync/run'),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_STATUS_KEY }),
  });
}

export function useGithubLogin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiPost<DeviceCode>('/github/login'),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_STATUS_KEY }),
  });
}

export function useCancelGithubLogin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiDelete('/github/login'),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_STATUS_KEY }),
  });
}

export function useGithubBackup() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiPost<void>('/github/backup'),
    onSuccess: () => qc.invalidateQueries({ queryKey: SYNC_STATUS_KEY }),
  });
}

export function useGithubRestore() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (dryRun: boolean) =>
      apiPost<ImportReport>(`/github/restore${dryRun ? '?dry_run=1' : ''}`),
    onSuccess: (_d, dryRun) => {
      if (!dryRun) qc.invalidateQueries();
    },
  });
}

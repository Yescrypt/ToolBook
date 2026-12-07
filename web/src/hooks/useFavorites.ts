// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPost } from '@/lib/api';
import type { FavoriteItem, HistoryItem, Page } from '@/lib/types';

export function useFavorites(page: number) {
  return useQuery({
    queryKey: ['favorites', page],
    queryFn: () => apiGet<Page<FavoriteItem>>(`/favorites?page=${page}`),
    staleTime: 10_000,
  });
}

// shortcut: only the first 100 favorites are checked for "is this command
// favorited" (CommandRow's star) — fine past that count only in the rare
// case of 100+ favorites, where a few stars may under-report. Upgrade with
// a dedicated ids-only endpoint if that turns out to matter in practice.
export function useFavoriteIds() {
  const { data } = useFavorites(1);
  return new Set(data?.items.map((item) => item.id) ?? []);
}

export function useAddFavorite() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (commandId: string) => apiPost(`/favorites`, { command_id: commandId }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['favorites'] }),
  });
}

export function useRemoveFavorite() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (commandId: string) => apiDelete(`/favorites/${encodeURIComponent(commandId)}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['favorites'] }),
  });
}

export function useHistory(page: number) {
  return useQuery({
    queryKey: ['history', page],
    queryFn: () => apiGet<Page<HistoryItem>>(`/history?page=${page}`),
    staleTime: 10_000,
  });
}

export function useLogHistory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (commandId: string) => apiPost(`/history`, { command_id: commandId }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['history'] }),
  });
}

export function useClearHistory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiDelete(`/history`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['history'] }),
  });
}

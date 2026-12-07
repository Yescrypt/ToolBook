// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMemo } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiGet, apiPut } from '@/lib/api';
import { defaultSettings } from '@/lib/placeholders';
import type { PlaceholderDefaults } from '@/lib/types';

const SETTINGS_KEY = ['settings'];

export function useSettings() {
  return useQuery({
    queryKey: SETTINGS_KEY,
    queryFn: () => apiGet<PlaceholderDefaults>('/settings'),
    staleTime: 10_000,
  });
}

/** The active placeholder defaults: server settings merged over the built-in defaults. */
export function usePlaceholderDefaults(): PlaceholderDefaults {
  const { data } = useSettings();
  // stable identity so callers can memoize on it
  return useMemo(() => ({ ...defaultSettings(), ...data }), [data]);
}

export function useUpdateSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: Partial<PlaceholderDefaults>) =>
      apiPut<PlaceholderDefaults>('/settings', input),
    onSuccess: () => qc.invalidateQueries({ queryKey: SETTINGS_KEY }),
  });
}

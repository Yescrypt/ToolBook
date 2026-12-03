// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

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
  return { ...defaultSettings(), ...data };
}

export function useUpdateSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: Partial<PlaceholderDefaults>) =>
      apiPut<PlaceholderDefaults>('/settings', input),
    onSuccess: () => qc.invalidateQueries({ queryKey: SETTINGS_KEY }),
  });
}

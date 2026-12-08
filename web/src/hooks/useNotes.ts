// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiDelete, apiGet, apiPost, apiPut, toQuery } from '@/lib/api';
import type { Note, Page } from '@/lib/types';

export interface NoteFilters {
  tag?: string;
  q?: string;
}

export interface NoteInput {
  title: string;
  body: string;
  tags: string[];
}

function notesKey(filters: NoteFilters) {
  return ['notes', filters.tag ?? '', filters.q ?? ''] as const;
}

export function useNotes(filters: NoteFilters = {}) {
  return useQuery({
    queryKey: notesKey(filters),
    queryFn: () => apiGet<Page<Note>>(`/notes${toQuery({ tag: filters.tag, q: filters.q })}`),
    staleTime: 10_000,
  });
}

export function useNote(id: number | null) {
  return useQuery({
    queryKey: ['note', id],
    queryFn: () => apiGet<Note>(`/notes/${id}`),
    enabled: id !== null,
  });
}

export function useNoteTags() {
  return useQuery({
    queryKey: ['note-tags'],
    queryFn: () => apiGet<string[]>('/notes/tags'),
    staleTime: 10_000,
  });
}

function invalidateNoteQueries(qc: ReturnType<typeof useQueryClient>, id?: number) {
  void qc.invalidateQueries({ queryKey: ['notes'] });
  void qc.invalidateQueries({ queryKey: ['note-tags'] });
  if (id !== undefined) void qc.invalidateQueries({ queryKey: ['note', id] });
}

export function useCreateNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: NoteInput) => apiPost<Note>('/notes', input),
    onSuccess: () => invalidateNoteQueries(qc),
  });
}

export function useUpdateNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: number; input: NoteInput }) =>
      apiPut<Note>(`/notes/${id}`, input),
    onSuccess: (_note, vars) => invalidateNoteQueries(qc, vars.id),
  });
}

export function useDeleteNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiDelete(`/notes/${id}`),
    onSuccess: () => invalidateNoteQueries(qc),
  });
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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

interface NoteSharePreview {
  markdown: string;
  upstream: string;
  base: string;
  revision: string;
}

interface NoteShareResult {
  pr_url?: string;
  already_published: boolean;
}

function notesKey(filters: NoteFilters) {
  return ['notes', filters.tag ?? '', filters.q ?? ''] as const;
}

function loadNotes(page: number, filters: NoteFilters = {}) {
  return apiGet<Page<Note>>(`/notes${toQuery({ page, tag: filters.tag, q: filters.q })}`);
}

export function useNotes(filters: NoteFilters, enabled: boolean) {
  return useInfiniteQuery({
    queryKey: notesKey(filters),
    enabled,
    initialPageParam: 1,
    queryFn: ({ pageParam }) => loadNotes(pageParam, filters),
    getNextPageParam: (page) => page.page < page.pages ? page.page + 1 : undefined,
    staleTime: 10_000,
  });
}

export function useNotesGraph(enabled: boolean) {
  return useQuery({
    queryKey: ['notes', 'graph'],
    enabled,
    queryFn: async ({ signal }) => {
      const first = await loadNotes(1);
      const notes = new Map(first.items.map((note) => [note.id, note]));
      for (let page = 2; page <= first.pages; page++) {
        signal.throwIfAborted();
        const next = await loadNotes(page);
        for (const note of next.items) notes.set(note.id, note);
      }
      return [...notes.values()];
    },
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

export function useNoteSharePreview(id: number) {
  return useQuery({
    queryKey: ['note-share-preview', id],
    queryFn: () => apiGet<NoteSharePreview>(`/notes/${id}/share`),
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
}

export function useShareNote(id: number) {
  return useMutation({
    mutationFn: (revision: string) =>
      apiPost<NoteShareResult>(`/notes/${id}/share`, { revision, confirm_public: true }),
  });
}

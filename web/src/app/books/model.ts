// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

export type Book = {
  id: number;
  title: string;
  author: string;
  uploader: string;
  category: string;
  description: string;
  filename: string;
  size: number;
  stored_size?: number;
  updated: string;
  has_cover: boolean;
  revision: number;
  community_id?: string;
  community_pr?: string;
  private_only?: boolean;
};

export const bookColors = {
  amber: '#eab308',
  mint: '#34d399',
  sky: '#38bdf8',
  rose: '#fb7185',
};

export type BookColor = keyof typeof bookColors;
export type HighlightRect = [number, number, number, number];
export type SelectionDraft = { page: number; quote: string; rects: HighlightRect[] };
export type NoteStyle = { color: BookColor; note: string };
export type BookAnnotation = SelectionDraft & NoteStyle & { id: number; revision: number };

export const bookLinkStyle =
  'inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 text-sm font-medium text-text hover:border-primary/60 hover:text-primary';

export const pdfHref = (id: number) => `/api/v1/books/${id}/pdf`;
export const coverHref = (book: Book) =>
  `/api/v1/books/${book.id}/cover?v=${encodeURIComponent(book.updated)}`;

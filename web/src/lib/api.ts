// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import type { Problem } from './types';

export const API_BASE = '/api/v1';
const CSRF_HEADER = 'X-ToolBook-CSRF';
const MUTATING_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

export class ApiError extends Error {
  status: number;
  problem: Problem;

  constructor(problem: Problem) {
    super(problem.detail || problem.title);
    this.status = problem.status;
    this.problem = problem;
  }
}

// The server generates one CSRF token per process lifetime (SPEC §12.2), so
// it only needs to be fetched once and cached for the tab's session — but
// a failed fetch (server down) or a server restart (new token) must not
// poison the cache forever, so both clear it rather than keeping a
// rejected promise or a now-wrong token around.
let cachedCsrf: string | null = null;
let csrfPromise: Promise<string> | null = null;

async function getCsrf(): Promise<string> {
  if (cachedCsrf) return cachedCsrf;
  csrfPromise ??= fetch(`${API_BASE}/session`, { cache: 'no-store' })
    .then((r) => {
      if (!r.ok) throw new Error(`GET /session: ${r.status}`);
      return r.json() as Promise<{ csrf: string }>;
    })
    .then((d) => {
      cachedCsrf = d.csrf;
      return d.csrf;
    })
    .catch((err) => {
      csrfPromise = null;
      throw err;
    });
  return csrfPromise;
}

async function doFetch(
  path: string,
  method: string,
  init: RequestInit,
  csrf?: string,
): Promise<Response> {
  const headers = new Headers(init.headers);
  if (csrf !== undefined) {
    headers.set(CSRF_HEADER, csrf);
    // The server's CSRF check requires a Content-Type on every mutating
    // request, even a bodyless DELETE/PUT (SPEC §12.2) — so this is set
    // unconditionally, not just when init.body is present. FormData bodies
    // must keep the browser-generated multipart boundary instead, so they
    // never get this header forced on them.
    if (!(init.body instanceof FormData) && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }
  }
  return fetch(`${API_BASE}${path}`, { ...init, method, headers });
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const method = (init.method ?? 'GET').toUpperCase();
  const mutating = MUTATING_METHODS.has(method);
  let res = await doFetch(path, method, init, mutating ? await getCsrf() : undefined);
  if (mutating && res.status === 403) {
    // The cached token is probably stale (server restarted since it was
    // fetched) — clear it and retry once with a fresh one.
    cachedCsrf = null;
    csrfPromise = null;
    res = await doFetch(path, method, init, await getCsrf());
  }
  if (res.status === 204) return undefined as T;
  const data: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    throw new ApiError(
      (data as Problem | null) ?? {
        type: 'about:blank',
        title: res.statusText,
        status: res.status,
      },
    );
  }
  return data as T;
}

export function apiGet<T>(path: string): Promise<T> {
  return request<T>(path);
}

export function apiPost<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
}

export function apiPatch<T>(path: string, body: unknown): Promise<T> {
  return request<T>(path, { method: 'PATCH', body: JSON.stringify(body) });
}

export function apiPut<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'PUT',
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
}

export function apiDelete<T>(path: string): Promise<T> {
  return request<T>(path, { method: 'DELETE' });
}

export function apiUpload<T>(
  path: string,
  form: FormData,
  method: 'POST' | 'PATCH' = 'POST',
): Promise<T> {
  return request<T>(path, { method, body: form });
}

/** Builds a query string from a plain object, skipping empty/undefined values. */
export function toQuery(params: Record<string, string | number | boolean | undefined>): string {
  const q = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === '') continue;
    q.set(key, String(value));
  }
  const s = q.toString();
  return s ? `?${s}` : '';
}

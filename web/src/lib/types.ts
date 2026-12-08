// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Mirrors the Go API's JSON shapes (internal/model, internal/api) — SPEC §6, §8.

export type Risk = 'passive' | 'noisy' | 'attack';
export type OS = 'linux' | 'macos' | 'windows';
export type Tag = 'real' | 'beginner' | 'noisy' | 'stealth';
export type TargetKind = 'ip' | 'cidr' | 'domain' | 'subdomain' | 'url' | 'file';

export interface LangText {
  uz?: string;
  en?: string;
}

export interface Flag {
  flag: string;
  desc: string;
}

export interface ExplanationBody {
  summary: string;
  flags?: Flag[];
  example?: string;
  notes?: string;
}

export interface Explanation {
  uz?: ExplanationBody;
  en?: ExplanationBody;
}

export interface Install {
  method: string;
  command: string;
}

export interface Icon {
  type: 'simpleicons' | 'upload' | 'letter' | 'core';
  value?: string;
}

export interface Tool {
  slug: string;
  name: string;
  section: string;
  extra_sections?: string[];
  description: LangText;
  homepage?: string;
  repo?: string;
  icon?: Icon;
  os: OS[];
  install?: Install[];
  tags?: Tag[];
}

export interface Category {
  slug: string;
  order: number;
  name: LangText;
}

export interface Command {
  id: string;
  category: string;
  title: LangText;
  command: string;
  explanation: Explanation;
  targets?: TargetKind[];
  tags?: Tag[];
  risk: Risk;
  os?: OS[];
  author?: string;
  created?: string;
  updated?: string;
}

export interface InlineStep {
  command: string;
  title?: LangText;
}

export interface WorkflowStep {
  order: number;
  command_id?: string;
  inline?: InlineStep;
  note?: LangText;
}

export interface Workflow {
  slug: string;
  title: LangText;
  description?: LangText;
  targets?: TargetKind[];
  risk: Risk;
  tags?: Tag[];
  steps: WorkflowStep[];
  author?: string;
  created?: string;
  updated?: string;
}

export interface SectionSummary {
  slug: string;
  uz: string;
  en: string;
  order: number;
  tool_count: number;
}

export interface ToolListItem extends Tool {
  command_count: number;
}

export interface CategoryDetail extends Category {
  command_count: number;
}

export interface ToolDetail extends Tool {
  categories: CategoryDetail[];
}

export interface SearchResult extends Command {
  tool_slug: string;
  tool_name: string;
}

export interface FavoriteItem extends Command {
  tool_slug: string;
  tool_name: string;
  added: string;
}

export interface HistoryItem extends Command {
  tool_slug: string;
  tool_name: string;
  history_id: number;
  copied_at: string;
}

export interface Page<T> {
  items: T[];
  page: number;
  per_page: number;
  total: number;
  pages: number;
  warnings: string[];
  truncated?: boolean;
}

export interface FieldError {
  field: string;
  code: string;
  message: string;
}

export interface Target {
  id: number;
  kind: TargetKind;
  value: string;
  label?: string;
  active: boolean;
  created: string;
}

export interface Note {
  id: number;
  title: string;
  body: string;
  tags: string[];
  created: string;
  updated: string;
}

export interface PlaceholderDefaults {
  port?: string;
  ports?: string;
  wordlist?: string;
  output?: string;
  lhost?: string;
  lport?: string;
  user?: string;
  userlist?: string;
  passlist?: string;
  threads?: string;
}

export interface Problem {
  type: string;
  title: string;
  status: number;
  detail?: string;
  errors?: FieldError[];
}

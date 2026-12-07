// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

import {
  Bot,
  Bug,
  Building2,
  Globe,
  KeyRound,
  List,
  Mail,
  Microscope,
  Network,
  Radar,
  ScanLine,
  Search,
  Swords,
  Terminal,
  Wifi,
  Workflow,
  type LucideIcon,
} from 'lucide-react';

export const SECTION_ICONS: Record<string, LucideIcon> = {
  recon: Radar,
  scanning: ScanLine,
  web: Globe,
  exploitation: Swords,
  bugbounty: Bug,
  workflows: Workflow,
  basic: Terminal,
  wordlists: List,
  osint: Search,
  ad: Building2,
  passwords: KeyRound,
  wireless: Wifi,
  network: Network,
  social: Mail,
  forensics: Microscope,
  ai: Bot,
};

/** Workflows aren't tools, so their section card/link goes to the workflows page. */
export function sectionHref(slug: string): string {
  return slug === 'workflows' ? '/workflows' : `/section?s=${slug}`;
}

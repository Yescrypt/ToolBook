// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import { Bug, Globe, List, Radar, ScanLine, Swords, Terminal, Workflow, type LucideIcon } from 'lucide-react';

export const SECTION_ICONS: Record<string, LucideIcon> = {
  recon: Radar,
  scanning: ScanLine,
  web: Globe,
  exploitation: Swords,
  bugbounty: Bug,
  workflows: Workflow,
  basic: Terminal,
  wordlists: List,
};

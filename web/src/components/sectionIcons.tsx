// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import {
  Bot,
  Crosshair,
  Layers,
  Shield,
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
  SquareTerminal,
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
  linux: SquareTerminal,
};

export function isVisibleSection(slug: string): boolean {
  return slug !== 'workflows';
}

/** Linux has its own reference page. Legacy workflow categories lead to the catalogue. */
export function sectionHref(slug: string): string {
  if (slug === 'workflows') return '/section/?s=all';
  if (slug === 'linux') return '/linux';
  return `/section?s=${slug}`;
}

export interface SectionGroup {
  key: string;
  uz: string;
  en: string;
  icon: LucideIcon;
  hue: number;
  sections: string[];
}

/** Sidebar and form grouping of the (flat) sections; purely a UI concern. */
export const SECTION_GROUPS: SectionGroup[] = [
  {
    key: 'basics',
    hue: 40,
    uz: 'Asosiy',
    en: 'Essentials',
    icon: Layers,
    sections: ['linux', 'basic', 'wordlists', 'workflows'],
  },
  {
    key: 'recon',
    hue: 205,
    uz: 'Razvedka va OSINT',
    en: 'Recon & OSINT',
    icon: Radar,
    sections: ['recon', 'osint'],
  },
  {
    key: 'webscan',
    hue: 160,
    uz: 'Skaner va Web',
    en: 'Scanning & Web',
    icon: ScanLine,
    sections: ['scanning', 'web', 'bugbounty'],
  },
  {
    key: 'attack',
    hue: 8,
    uz: 'Hujum va parollar',
    en: 'Attack & passwords',
    icon: Crosshair,
    sections: ['exploitation', 'passwords', 'social'],
  },
  {
    key: 'infra',
    hue: 270,
    uz: 'Tarmoq va Windows',
    en: 'Network & Windows',
    icon: Network,
    sections: ['network', 'wireless', 'ad'],
  },
  {
    key: 'analysis',
    hue: 320,
    uz: 'Tahlil va AI',
    en: 'Analysis & AI',
    icon: Shield,
    sections: ['forensics', 'ai'],
  },
];

/** Groups the given sections; sections no group lists fall into the last group. */
export function groupSections<T extends { slug: string }>(
  sections: T[],
): { group: SectionGroup; items: T[] }[] {
  const known = new Set(SECTION_GROUPS.flatMap((g) => g.sections));
  return SECTION_GROUPS.map((group, i) => ({
    group,
    items: [
      ...group.sections
        .map((slug) => sections.find((s) => s.slug === slug))
        .filter((s): s is T => !!s),
      ...(i === SECTION_GROUPS.length - 1 ? sections.filter((s) => !known.has(s.slug)) : []),
    ],
  })).filter((g) => g.items.length > 0);
}

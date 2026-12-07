// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import {
  Activity,
  Archive,
  FilePen,
  FileText,
  FolderTree,
  HardDrive,
  Lock,
  Network,
  Package,
  Search,
  Settings2,
  Shield,
  Type,
  Users,
  type LucideIcon,
} from 'lucide-react';

export interface LinuxTopic {
  key: string;
  uz: string;
  en: string;
  icon: LucideIcon;
  slugs: string[];
}

/** Learning order of the /linux page; a command no topic lists lands in "other". */
export const LINUX_TOPICS: LinuxTopic[] = [
  {
    key: 'files',
    uz: 'Fayl va papkalar',
    en: 'Files & directories',
    icon: FolderTree,
    slugs: [
      'pwd',
      'ls',
      'cd',
      'mkdir',
      'touch',
      'cp',
      'mv',
      'rm',
      'ln',
      'tree',
      'stat',
      'file',
      'basename',
    ],
  },
  {
    key: 'view',
    uz: "Fayllarni ko'rish",
    en: 'Viewing files',
    icon: FileText,
    slugs: ['cat', 'less', 'head', 'tail', 'wc', 'echo'],
  },
  {
    key: 'text',
    uz: 'Matn bilan ishlash',
    en: 'Text processing',
    icon: Type,
    slugs: [
      'grep',
      'sed',
      'awk',
      'cut',
      'sort',
      'uniq',
      'tr',
      'diff',
      'xargs',
      'tee',
      'comm',
      'paste',
      'column',
      'split',
      'strings',
      'xxd',
      'base64',
      'sha256sum',
    ],
  },
  {
    key: 'search',
    uz: 'Fayl qidirish',
    en: 'Finding files',
    icon: Search,
    slugs: ['find', 'locate', 'which', 'whereis'],
  },
  {
    key: 'perms',
    uz: 'Ruxsatlar va egalar',
    en: 'Permissions & ownership',
    icon: Lock,
    slugs: ['chmod', 'chown', 'chgrp', 'umask', 'sudo', 'su', 'visudo', 'getfacl', 'chattr'],
  },
  {
    key: 'proc',
    uz: 'Jarayonlar va xizmatlar',
    en: 'Processes & services',
    icon: Activity,
    slugs: [
      'ps',
      'top',
      'kill',
      'jobs',
      'nohup',
      'systemctl',
      'htop',
      'pgrep',
      'lsof',
      'watch',
      'nice',
      'at',
    ],
  },
  {
    key: 'disk',
    uz: 'Disk va xotira',
    en: 'Disk & memory',
    icon: HardDrive,
    slugs: ['df', 'du', 'free', 'mount', 'lsblk', 'fdisk', 'dd'],
  },
  {
    key: 'archive',
    uz: 'Arxivlar',
    en: 'Archives',
    icon: Archive,
    slugs: ['tar', 'gzip', 'zip'],
  },
  {
    key: 'packages',
    uz: 'Paketlar',
    en: 'Packages',
    icon: Package,
    slugs: ['apt', 'dpkg'],
  },
  {
    key: 'editors',
    uz: 'Matn muharrirlari',
    en: 'Text editors',
    icon: FilePen,
    slugs: ['nano', 'vim'],
  },
  {
    key: 'net',
    uz: 'Tarmoq',
    en: 'Networking',
    icon: Network,
    slugs: [
      'ip',
      'ss',
      'ping',
      'dig',
      'traceroute',
      'netstat',
      'ifconfig',
      'nslookup',
      'whois',
      'scp',
      'ftp',
    ],
  },
  {
    key: 'firewall',
    uz: 'Firewall',
    en: 'Firewall',
    icon: Shield,
    slugs: ['iptables', 'ufw'],
  },
  {
    key: 'users',
    uz: 'Foydalanuvchilar',
    en: 'Users',
    icon: Users,
    slugs: ['whoami', 'id', 'who', 'useradd', 'passwd'],
  },
  {
    key: 'system',
    uz: 'Tizim',
    en: 'System',
    icon: Settings2,
    slugs: [
      'uname',
      'hostname',
      'uptime',
      'date',
      'lscpu',
      'inxi',
      'dmesg',
      'journalctl',
      'crontab',
      'history',
      'env',
      'alias',
      'source',
      'shutdown',
      'man',
    ],
  },
];

/** Groups tools by topic in learning order; unlisted tools go to a trailing "other" group. */
export function groupByTopic<T extends { slug: string }>(
  tools: T[],
): { topic: LinuxTopic | null; items: T[] }[] {
  const bySlug = new Map(tools.map((t) => [t.slug, t]));
  const used = new Set<string>();
  const groups: { topic: LinuxTopic | null; items: T[] }[] = LINUX_TOPICS.map((topic) => ({
    topic,
    items: topic.slugs.flatMap((s) => {
      const t = bySlug.get(s);
      if (!t) return [];
      used.add(s);
      return [t];
    }),
  }));
  groups.push({ topic: null, items: tools.filter((t) => !used.has(t.slug)) });
  return groups.filter((g) => g.items.length > 0);
}

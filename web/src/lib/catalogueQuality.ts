// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { safeWebUrl } from '@/app/toolbox/model';
import type { Tool } from '@/lib/types';

export const qualityChecks = {
  sources: (tool: Tool) => !safeWebUrl(tool.homepage) && !safeWebUrl(tool.repo),
  install: (tool: Tool) =>
    tool.section !== 'linux' &&
    !(tool.install ?? []).some(({ method, command }) =>
      method === 'url' ? !!safeWebUrl(command.trim()) : !!command.trim(),
    ),
  icon: (tool: Tool) => !tool.icon || tool.icon.type === 'letter' || !tool.icon.value,
  translation: (tool: Tool) => !tool.description.uz?.trim() || !tool.description.en?.trim(),
};

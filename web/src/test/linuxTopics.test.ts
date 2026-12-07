// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { describe, expect, it } from 'vitest';
import { groupByTopic } from '@/lib/linuxTopics';

describe('groupByTopic', () => {
  it('keeps learning order, drops empty topics and collects the rest', () => {
    const g = groupByTopic([{ slug: 'grep' }, { slug: 'zzz' }, { slug: 'ls' }, { slug: 'pwd' }]);
    expect(g.map((x) => x.topic?.key ?? 'other')).toEqual(['files', 'text', 'other']);
    expect(g[0]?.items.map((t) => t.slug)).toEqual(['pwd', 'ls']);
  });
});

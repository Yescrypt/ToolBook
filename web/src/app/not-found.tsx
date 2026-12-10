// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { usePathname } from 'next/navigation';
import { NotFoundState } from '@/components/NotFoundState';

export default function NotFound() {
  return <NotFoundState path={usePathname() ?? undefined} />;
}

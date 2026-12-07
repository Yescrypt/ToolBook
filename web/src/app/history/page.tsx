// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { Suspense } from 'react';
import { Skeleton } from '@/components/ui/Skeleton';
import { HistoryPageClient } from './HistoryPageClient';

export default function HistoryPage() {
  return (
    <Suspense fallback={<Skeleton className="h-32 w-full" />}>
      <HistoryPageClient />
    </Suspense>
  );
}

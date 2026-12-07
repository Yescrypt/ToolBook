// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { Suspense } from 'react';
import { Skeleton } from '@/components/ui/Skeleton';
import { ToolPageClient } from './ToolPageClient';

export default function ToolPage() {
  return (
    <Suspense fallback={<Skeleton className="h-32 w-full" />}>
      <ToolPageClient />
    </Suspense>
  );
}

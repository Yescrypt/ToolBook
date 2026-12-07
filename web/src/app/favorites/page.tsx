// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { Suspense } from 'react';
import { Skeleton } from '@/components/ui/Skeleton';
import { FavoritesPageClient } from './FavoritesPageClient';

export default function FavoritesPage() {
  return (
    <Suspense fallback={<Skeleton className="h-32 w-full" />}>
      <FavoritesPageClient />
    </Suspense>
  );
}

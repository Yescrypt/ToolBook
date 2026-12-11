// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { Suspense } from 'react';
import { BooksPage } from './BooksPage';

export default function Page() {
  return (
    <Suspense>
      <BooksPage />
    </Suspense>
  );
}

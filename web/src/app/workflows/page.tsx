// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useI18n } from '@/lib/i18n';

const CATALOGUE = '/section/?s=all';

export default function LegacyWorkflowPage() {
  const router = useRouter();
  const { t } = useI18n();

  useEffect(() => {
    router.replace(CATALOGUE);
  }, [router]);

  return (
    <Link href={CATALOGUE} className="text-secondary underline">
      {t('sidebar.all')}
    </Link>
  );
}

// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useI18n } from '@/lib/i18n';
import { Modal } from '@/components/ui/Modal';
import { Kbd } from '@/components/ui/Kbd';

const SHORTCUTS: { keys: string[]; labelKey: string }[] = [
  { keys: ['/'], labelKey: 'shortcuts.focus_search' },
  { keys: ['Esc'], labelKey: 'shortcuts.close' },
  { keys: ['j', 'k'], labelKey: 'shortcuts.next_prev_row' },
  { keys: ['c'], labelKey: 'shortcuts.copy' },
  { keys: ['i'], labelKey: 'shortcuts.info' },
  { keys: ['f'], labelKey: 'shortcuts.favorite' },
  { keys: ['[', ']'], labelKey: 'shortcuts.prev_next_page' },
  { keys: ['t'], labelKey: 'shortcuts.target_bar' },
  { keys: ['?'], labelKey: 'shortcuts.show_this' },
];

export function KeyboardShortcutsModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useI18n();
  return (
    <Modal open={open} onClose={onClose} title={t('shortcuts.title')}>
      <h2 className="mb-4 text-lg font-semibold text-text">{t('shortcuts.title')}</h2>
      <dl className="space-y-2">
        {SHORTCUTS.map(({ keys, labelKey }) => (
          <div key={labelKey} className="flex items-center justify-between gap-4">
            <dt className="text-sm text-text-muted">{t(labelKey)}</dt>
            <dd className="flex gap-1">
              {keys.map((key) => (
                <Kbd key={key}>{key}</Kbd>
              ))}
            </dd>
          </div>
        ))}
      </dl>
    </Modal>
  );
}

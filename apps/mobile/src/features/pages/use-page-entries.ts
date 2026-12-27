import { t } from '@lingui/core/macro';
import { Monitor } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { usePageOffer } from './offer-page';
import { usePageComputers } from './page-computers';
import { openPageSheet } from './page-sheet';

export function usePageEntries(links: readonly string[]): readonly MenuItem[] {
  const computers = usePageComputers(links.length > 0);
  const offer = usePageOffer();
  const [link] = links;
  const [computer] = computers;
  if (!link || !computer) return [];
  const isClear = links.length === 1 && computers.length === 1;
  return [
    {
      name: 'open elsewhere',
      label: isClear ? t`Open on ${{ name: computer.name }}` : t`Open on a computer`,
      icon: Monitor,
      run: () => (isClear ? offer(link, computer) : openPageSheet(links)),
    },
  ];
}

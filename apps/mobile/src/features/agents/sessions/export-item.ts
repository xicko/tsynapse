import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { FileDown } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

export function exportItem({ id: sessionId }: AgentSession): MenuItem {
  return {
    name: 'export',
    label: t`Export as Markdown`,
    icon: FileDown,
    run: () => void openSheet('export-sheet', { sessionId }),
  };
}

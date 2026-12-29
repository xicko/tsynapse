import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { FileDown } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { useSaveToFiles } from '../artifacts/save-to-files';

export function useExportItem({ id: sessionId }: AgentSession): MenuItem {
  const { save } = useSaveToFiles();
  return {
    name: 'export',
    label: t`Save as Markdown`,
    icon: FileDown,
    run: () => void save([{ sessionId }]),
  };
}

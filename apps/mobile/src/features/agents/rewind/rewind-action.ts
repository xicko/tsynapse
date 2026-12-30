import { t } from '@lingui/core/macro';
import { Undo2 } from '@tamagui/lucide-icons';
import type { AgentEvent } from '@tsynapse/api';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';

import { openSheet } from '@/sheets/open-sheet';

type Rewind = {
  readonly sessionId: string;
  readonly message: AgentEvent;
  readonly mayGoBack: boolean;
};

export const rewindTo = ({ sessionId, message, mayGoBack }: Rewind): QuietAction => ({
  name: 'rewind',
  words: t`Rewind`,
  label: t`Rewind to here`,
  icon: Undo2,
  opensDialog: true,
  disabled: !mayGoBack,
  run: () => void openSheet('rewind-sheet', { sessionId, message }),
});

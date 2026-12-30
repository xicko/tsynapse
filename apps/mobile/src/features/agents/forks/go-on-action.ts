import { t } from '@lingui/core/macro';
import { Split } from '@tamagui/lucide-icons';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';

import type { Answer } from './fork-queries';
import { openFork } from './open-fork';

export const goOnFrom = (answer: Answer, offered: boolean): QuietAction => ({
  name: 'fork',
  words: t`Continue`,
  label: t`Continue from here in a new session`,
  icon: Split,
  opensDialog: true,
  disabled: !offered,
  run: () => openFork(answer),
});

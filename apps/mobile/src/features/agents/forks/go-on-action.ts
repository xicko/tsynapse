import { t } from '@lingui/core/macro';
import { GitFork } from '@tamagui/lucide-icons';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';

import type { Answer } from './fork-queries';
import { openFork } from './open-fork';

export const goOnFrom = (answer: Answer, offered: boolean): QuietAction => ({
  name: 'fork',
  words: t`Fork`,
  label: t`Fork: continue from here in a new session`,
  icon: GitFork,
  opensDialog: true,
  disabled: !offered,
  run: () => openFork(answer),
});

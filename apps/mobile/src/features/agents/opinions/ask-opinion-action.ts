import { t } from '@lingui/core/macro';
import { Scale } from '@tamagui/lucide-icons';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';

import { openAskOpinion } from './open-ask-opinion';
import type { Judged } from './opinion-queries';

export const askOpinionOn = (judged: Judged, offered: boolean): QuietAction => ({
  name: 'ask',
  words: t`Second opinion`,
  label: t`Ask the other agent for a second opinion`,
  icon: Scale,
  opensDialog: true,
  disabled: !offered,
  run: () => openAskOpinion(judged),
});

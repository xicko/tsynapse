import { t } from '@lingui/core/macro';
import { confirm } from '@tsynapse/ui';

import type { ConfigQuestion } from './config-choice';

export const agentUse: ConfigQuestion<'agentUse'> = {
  setting: 'agentUse',
  label: t`What agents may do`,
  options: [
    {
      value: 'ask',
      label: t`Ask me first`,
      explanation: t`You are asked before one wakes it or sends a file.`,
    },
    {
      value: 'allow',
      label: t`Use it without asking`,
      explanation: t`Agents may wake it and send files to it.`,
    },
    {
      value: 'never',
      label: t`Nothing`,
      explanation: t`Agents do not see it.`,
    },
  ],
  givesMore: ['never', 'ask', 'allow'],
  agrees: (value, { displayName }) =>
    value === 'allow'
      ? confirm({
          title: t`Let agents use ${displayName}?`,
          message: t`They may then wake it and send files to it without asking you.`,
          confirmLabel: t`Allow`,
          icon: 'agree',
          because: 'access',
        })
      : Promise.resolve(true),
};

import { confirm } from '@tsynapse/ui';

import type { ConfigQuestion } from './config-choice';

export const agentUse: ConfigQuestion<'agentUse'> = {
  setting: 'agentUse',
  label: 'What agents may do',
  options: [
    {
      value: 'ask',
      label: 'Ask me first',
      explanation: 'You are asked before one wakes it or sends a file.',
    },
    {
      value: 'allow',
      label: 'Use it without asking',
      explanation: 'Agents may wake it and send files to it.',
    },
    {
      value: 'never',
      label: 'Nothing',
      explanation: 'Agents do not see it.',
    },
  ],
  agrees: (value, { displayName }) =>
    value === 'allow'
      ? confirm({
          title: `Let agents use ${displayName}?`,
          message: 'They may then wake it and send files to it without asking you.',
          confirmLabel: 'Allow',
          icon: 'agree',
        })
      : Promise.resolve(true),
};

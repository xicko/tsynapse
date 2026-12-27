import { t } from '@lingui/core/macro';

import type { ConfigQuestion } from './config-choice';

export const alwaysOn: ConfigQuestion<'alwaysOn'> = {
  setting: 'alwaysOn',
  label: t`Always on`,
  options: [
    {
      value: 'automatic',
      label: t`Automatic`,
    },
    {
      value: 'yes',
      label: t`Yes`,
      explanation: t`You get a message when it is offline for 10 minutes.`,
    },
    {
      value: 'no',
      label: t`No`,
    },
  ],
};

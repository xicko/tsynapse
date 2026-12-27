import type { ConfigQuestion } from './config-choice';

export const alwaysOn: ConfigQuestion<'alwaysOn'> = {
  setting: 'alwaysOn',
  label: 'Always on',
  options: [
    {
      value: 'automatic',
      label: 'Automatic',
    },
    {
      value: 'yes',
      label: 'Yes',
      explanation: 'You hear about it when it is gone for 10 minutes.',
    },
    {
      value: 'no',
      label: 'No',
    },
  ],
};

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
      explanation:
        'You hear about it when it is gone for 10 minutes. Not when you turned it off with tsynapse.',
    },
    {
      value: 'no',
      label: 'No',
      explanation: 'It may be off, so nobody misses it.',
    },
  ],
};

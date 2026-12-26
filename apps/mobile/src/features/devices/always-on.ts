import type { DeviceConfig } from '@tsynapse/api';

import type { ConfigOption } from './config-choice';

type AlwaysOn = NonNullable<DeviceConfig['alwaysOn']>;

export const alwaysOnOptions: readonly ConfigOption<AlwaysOn>[] = [
  {
    value: 'automatic',
    title: 'Automatic',
    explanation: 'Yes when it was on nearly all the time in the last 7 days.',
  },
  {
    value: 'yes',
    title: 'Yes',
    explanation: 'You hear about it when it is gone for 10 minutes.',
  },
  {
    value: 'no',
    title: 'No',
    explanation: 'It may be off, so nobody misses it.',
  },
];

export function alwaysOnTitle(chosen: AlwaysOn): string | undefined {
  return alwaysOnOptions.find(({ value }) => value === chosen)?.title;
}

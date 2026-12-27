import type { AppTrial } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at } from './basics.ts';

const trial: AppTrial = {
  state: 'trying',
  version: '2026.1.1',
  versionCode: 200,
  triedBy: { deviceId: 'tablet', name: 'tablet' },
  installed: true,
  onScreenSeconds: 190,
  neededSeconds: 300,
  passesAt: at(9 * 60),
  waiting: [{ deviceId: 'phone', name: 'phone' }],
};

export const appTrialAnswers = { '/app-trial': trial } satisfies Partial<EveryAnswer>;

import type { AgentSession } from '@tsynapse/api';

import { at, idOf } from './basics.ts';

export const loops: AgentSession['loops'] = [
  {
    id: idOf(71),
    prompt: 'Look at the build, and repair what broke since the last look',
    everySeconds: 1_800,
    schedule: '*/30 * * * *',
    nextAt: at(18),
  },
  {
    id: idOf(72),
    prompt: '/loop go through the open reviews',
    pacesItself: true,
    nextAt: at(95),
  },
];

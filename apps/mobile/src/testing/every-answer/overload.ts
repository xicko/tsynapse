import type { AgentSession } from '@tsynapse/api';

import { at, idOf } from './basics.ts';
import { sessionOf } from './session-of.ts';

export const overloadIds = { ended: idOf(1201), tries: idOf(1202), switched: idOf(1203) };

const sessionWith = (id: string, more: Partial<AgentSession>) =>
  sessionOf(id, 'Repair the cart', { role: 'manager', updatedAt: at(-2), ...more });

export const answersOfOverload = {
  [`/agent-sessions/${overloadIds.ended}`]: sessionWith(overloadIds.ended, {
    state: 'failed',
    failure: 'The model is at capacity.',
    overload: { model: 'claude-example' },
  }),
  [`/agent-sessions/${overloadIds.tries}`]: sessionWith(overloadIds.tries, {
    state: 'working',
    model: 'claude-small',
    overload: { model: 'claude-small', tries: true },
  }),
  [`/agent-sessions/${overloadIds.switched}`]: sessionWith(overloadIds.switched, {
    model: 'claude-small',
    switchedFrom: 'claude-example',
  }),
};

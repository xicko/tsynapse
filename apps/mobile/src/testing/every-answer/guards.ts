import type { AgentStepGuard } from '@tsynapse/api';

const guard: AgentStepGuard = { isOn: true, knowsKey: false, program: '/usr/local/bin/tsyn' };

export const answersOfGuards = { '/agent-step-guards/laptop/question': guard };

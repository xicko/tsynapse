import type { AgentSession } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { useStopSession } from './session-queries';

type Reason = 'asked' | 'waits' | 'older';

function questionFor(reason: Reason, computer: string) {
  switch (reason) {
    case 'waits':
      return {
        title: 'Do not wait?',
        message: 'The agent does not go on by itself. A message can start it again later.',
        confirmLabel: 'Do not wait',
        icon: 'stop',
      } as const;
    case 'older':
      return {
        title: 'End the whole agent?',
        message: 'This ends the agent, not only its turn. A message can start it again later.',
        confirmLabel: 'End',
        icon: 'power',
        destroys: true,
      } as const;
    case 'asked':
      return {
        title: 'End this agent?',
        message: `What it does on ${computer} ends at once. A message can start it again later.`,
        confirmLabel: 'End',
        icon: 'power',
        destroys: true,
      } as const;
  }
}

export function useEndingAgent({ id }: AgentSession, computer: string) {
  const { mutate, error, isPending } = useStopSession(id);
  return {
    error,
    isPending,
    askAndEnd: async (reason: Reason) => {
      if (await confirm(questionFor(reason, computer))) mutate(undefined);
    },
  };
}

export type EndingAgent = ReturnType<typeof useEndingAgent>;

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
      };
    case 'older':
      return {
        title: 'End the whole agent?',
        message: `${computer} or the hub runs an older version of tsyn, which cannot stop only this turn. A message can start the agent again later.`,
        confirmLabel: 'End',
      };
    case 'asked':
      return {
        title: 'End this agent?',
        message: `What it does on ${computer} ends at once. A message can start it again later.`,
        confirmLabel: 'End',
      };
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

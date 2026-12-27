import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { useStopSession } from './session-queries';

type Reason = 'asked' | 'waits' | 'older';

function questionFor(reason: Reason, computer: string) {
  switch (reason) {
    case 'waits':
      return {
        title: t`Do not wait?`,
        message: t`The agent does not continue by itself. A message can start it again later.`,
        confirmLabel: t`Do not wait`,
        icon: 'stop',
        because: 'lost',
      } as const;
    case 'older':
      return {
        title: t`End the whole agent?`,
        message: t`This ends the agent, not only its turn. A message can start it again later.`,
        confirmLabel: t`End`,
        icon: 'power',
        because: 'lost',
      } as const;
    case 'asked':
      return {
        title: t`End this agent?`,
        message: t`What it does on ${computer} ends immediately. A message can start it again later.`,
        confirmLabel: t`End`,
        icon: 'power',
        because: 'lost',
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

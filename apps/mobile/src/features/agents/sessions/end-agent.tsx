import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Power } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Failure } from '@/components/failure';

import { hasEnded } from '../overview/arrange-sessions';

import { useEndingAgent } from './use-ending-agent';

type EndAgentProps = { readonly session: AgentSession; readonly computer: string };

export function EndAgent({ session, computer }: EndAgentProps) {
  const { error, isPending, askAndEnd } = useEndingAgent(session, computer);
  if (hasEnded(session) || session.continues !== undefined) return null;
  return (
    <YStack items="flex-start" gap="$2" pt="$2">
      <Button icon={Power} busy={isPending} onPress={() => void askAndEnd('asked')}>
        {t`End the agent`}
      </Button>
      <Failure what={t`End the agent`} error={error} />
    </YStack>
  );
}

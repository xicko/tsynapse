import type { AgentPrompt } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { Text } from 'tamagui';

import { openSession } from '../agents/open-agent';
import { useComputers } from '../agents/use-computers';

import { newSessionText } from './prompt-text';

export function SessionLink({ sessionId }: { readonly sessionId: string }) {
  return (
    <Button look="ghost" self="flex-start" px="$2" onPress={() => openSession(sessionId)}>
      Open the session
    </Button>
  );
}

export function PromptTarget({ agent }: { readonly agent: AgentPrompt }) {
  const { sessionId } = agent;
  const computers = useComputers();
  if (sessionId) return <SessionLink sessionId={sessionId} />;
  return (
    <Text fontSize="$2" color="$textMuted">
      {newSessionText(agent, computers.nameOf)}
    </Text>
  );
}

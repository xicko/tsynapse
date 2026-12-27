import { t } from '@lingui/core/macro';
import type { AgentPrompt } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';

import { openSession } from '../agents/open-agent';
import { useComputers } from '../agents/use-computers';

import { newSessionText } from './prompt-text';

export function SessionLink({ sessionId }: { readonly sessionId: string }) {
  return (
    <Button look="outline" self="flex-start" onPress={() => openSession(sessionId)}>
      {t`Open the session`}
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

import { t } from '@lingui/core/macro';
import type { AgentPrompt } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { ArrowUpRight } from '@tamagui/lucide-icons';

import { QuietButton, QuietButtons } from '@/components/quiet-button';

import { openSession } from '../agents/open-agent';
import { useComputers } from '../agents/use-computers';

import { newSessionText } from './prompt-text';

export function SessionLink({ sessionId }: { readonly sessionId: string }) {
  return (
    <QuietButtons>
      <QuietButton icon={ArrowUpRight} onPress={() => openSession(sessionId)}>
        {t`Open the session`}
      </QuietButton>
    </QuietButtons>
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

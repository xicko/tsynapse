import { t } from '@lingui/core/macro';
import type { AgentPrompt } from '@tsynapse/api';
import { QuietButton, Text } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { ArrowUpRight } from '@tamagui/lucide-icons';

import { openSession } from '../agents/open-agent';
import { useComputers } from '../agents/use-computers';

import { newSessionText } from './prompt-text';

export function SessionLink({ sessionId }: { readonly sessionId: string }) {
  return (
    <QuietActions more={t`More`}>
      <QuietButton icon={ArrowUpRight} onPress={() => openSession(sessionId)}>
        {t`Open the session`}
      </QuietButton>
    </QuietActions>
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

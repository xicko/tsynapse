import type { AgentPrompt } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { Text } from 'tamagui';

import { folderName, policyInShort, providerName } from '../agents/names';
import { openSession } from '../agents/open-agent';
import { useComputers } from '../agents/use-computers';

export function SessionLink({ sessionId }: { readonly sessionId: string }) {
  return (
    <Button look="ghost" self="flex-start" px="$2" onPress={() => openSession(sessionId)}>
      Open the session
    </Button>
  );
}

export function PromptTarget({ agent }: { readonly agent: AgentPrompt }) {
  const { sessionId, nodeId = '', provider = '', directory = '', approvalPolicy = 'ask' } = agent;
  const computers = useComputers();
  if (sessionId) return <SessionLink sessionId={sessionId} />;
  const words = [
    computers.nameOf(nodeId),
    folderName(directory),
    `${providerName(provider)} ${policyInShort(approvalPolicy)}`,
  ];
  return (
    <Text fontSize="$2" color="$textMuted">
      {words.join(' · ')}
    </Text>
  );
}

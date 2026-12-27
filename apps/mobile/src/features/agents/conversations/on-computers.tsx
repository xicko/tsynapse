import type { AgentConversationHit, Node } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { ComputerAnswer } from '@/features/nodes/computer-answer';
import { SearchedComputers } from '@/features/nodes/searched-computers';
import type { Host } from '@/features/terminals/hosts';
import type { ShownItem } from '@/navigation/details/shown-item';

import { conversationKey } from '../agent-routes';
import { CardRow } from '../overview/card-row';

import { ConversationCard } from './conversation-card';
import { useConversationsOn } from './conversation-queries';
import { countOf, noteOf } from './conversation-words';

const shownAtFirst = 4;

type ShownProps = {
  readonly columns: number;
  readonly now: number;
  readonly conversations: ShownItem;
};

type FoundProps = ShownProps & {
  readonly node: Node;
  readonly hits: readonly AgentConversationHit[];
};

function Found({ node, hits, columns, now, conversations }: FoundProps) {
  const [all, setAll] = useState(false);
  const shown = all ? hits : hits.slice(0, Math.max(shownAtFirst, columns));
  const rows = Array.from({ length: Math.ceil(shown.length / columns) }, (_, row) =>
    shown.slice(row * columns, (row + 1) * columns),
  );
  if (hits.length === 0) return null;
  return (
    <YStack gap="$3">
      {rows.map((row) => (
        <CardRow key={row.map(({ conversation }) => conversation.id).join()} columns={columns}>
          {row.map((hit) => (
            <ConversationCard
              key={hit.conversation.id}
              nodeId={node.id}
              hit={hit}
              now={now}
              shown={conversations.isShown(conversationKey(node.id, hit.conversation.id))}
            />
          ))}
        </CardRow>
      ))}
      {shown.length < hits.length ? (
        <Button
          look="outline"
          self="flex-start"
          aria-label={`Show all ${hits.length} on ${node.displayName}`}
          onPress={() => setAll(true)}
        >
          {`Show all ${hits.length}`}
        </Button>
      ) : null}
    </YStack>
  );
}

type ConversationsOnProps = ShownProps & { readonly node: Node; readonly words: string };

function ConversationsOn({ node, words, ...shown }: ConversationsOnProps) {
  return (
    <ComputerAnswer
      node={node}
      query={useConversationsOn(node.id, words)}
      countOf={countOf}
      noteOf={noteOf}
    >
      {({ items }) => <Found key={words} {...shown} node={node} hits={items} />}
    </ComputerAnswer>
  );
}

function ConversationQuestion({ node, words }: Pick<ConversationsOnProps, 'node' | 'words'>) {
  useConversationsOn(node.id, words);
  return null;
}

type OnComputersProps = ShownProps & { readonly hosts: readonly Host[]; readonly words: string };

export function OnComputers({ hosts, ...props }: OnComputersProps) {
  return (
    <YStack gap="$5" mt="$2">
      <YStack px="$1" gap="$1">
        <Text role="heading" fontSize="$2" fontWeight="600" color="$textMuted">
          On your computers
        </Text>
        <Text fontSize="$2" color="$textMuted">
          Conversations that were not started in tsynapse, for example in a terminal.
        </Text>
      </YStack>
      <SearchedComputers
        hosts={hosts}
        words={props.words}
        renderQuestion={(node) => <ConversationQuestion node={node} words={props.words} />}
        renderAnswer={(node) => <ConversationsOn {...props} node={node} />}
      />
    </YStack>
  );
}

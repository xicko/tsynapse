import { EmptyState } from '@tsynapse/ui';
import type { Node } from '@tsynapse/api';
import { YStack } from 'tamagui';

import { obstacleTo, usefulFirst } from '@/features/nodes/capabilities';
import { FirstComputer } from '@/features/nodes/first-computer';
import { HowToOffer, UnusableComputer } from '@/features/nodes/unusable-computer';

import { notOffered } from '../start/start-options';

function lackingAgents(nodes: readonly Node[]) {
  const lacking = nodes.flatMap((node) => {
    const obstacle = obstacleTo(node, 'agent', notOffered);
    return obstacle ? [{ node, obstacle }] : [];
  });
  return lacking.length === nodes.length ? usefulFirst(lacking, notOffered) : [];
}

type NoAgentComputerProps = {
  readonly nodes: readonly Node[];
  readonly title: string;
  readonly message: string;
};

export function NoAgentComputer({ nodes, title, message }: NoAgentComputerProps) {
  const present = nodes.filter(({ leftTailnet }) => !leftTailnet);
  if (present.length === 0) return <FirstComputer title={title} message={message} />;
  const lacking = lackingAgents(present);
  return (
    <EmptyState title={title} message={message}>
      <YStack self="stretch" gap="$3" pt="$2">
        {lacking.map(({ node, obstacle }) => (
          <UnusableComputer
            key={node.id}
            node={node}
            obstacle={obstacle}
            notOffered={notOffered}
            outlook={undefined}
          />
        ))}
        <HowToOffer offers={lacking} notOffered={notOffered} />
      </YStack>
    </EmptyState>
  );
}

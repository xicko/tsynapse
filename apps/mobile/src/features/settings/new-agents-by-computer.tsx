import { t } from '@lingui/core/macro';
import type { Node, Settings } from '@tsynapse/api';
import { Group, Reveal, Row } from '@tsynapse/ui';

import { policies, type ApprovalPolicy } from '@/features/agents/names';
import { useComputers } from '@/features/agents/use-computers';
import { openDeviceSettings } from '@/features/devices/open-device';
import { isForAgents } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';

type Exceptions = NonNullable<Settings['agentPolicyExceptions']>;

const titleOf = (policy: ApprovalPolicy | undefined) =>
  policies.find(({ value }) => value === policy)?.title ?? t`Like all others`;

function withPage(exceptions: Exceptions, nodes: readonly Node[] | undefined): readonly string[] {
  if (!nodes) return Object.keys(exceptions);
  return nodes
    .filter((node) => !node.leftTailnet && (isForAgents(node) || node.id in exceptions))
    .map(({ id }) => id);
}

type NewAgentsByComputerProps = {
  readonly exceptions: Exceptions;
  readonly onForget: (nodeId: string) => void;
};

export function NewAgentsByComputer({ exceptions, onForget }: NewAgentsByComputerProps) {
  const { data: nodes } = useNodes();
  const { nameOf } = useComputers();
  const here = withPage(exceptions, nodes);
  const gone = Object.keys(exceptions).filter((nodeId) => !here.includes(nodeId));
  return (
    <Reveal open={here.length + gone.length > 0} inGap="$4" follows>
      <Group>
        {here.map((nodeId) => (
          <Row
            key={nodeId}
            title={nameOf(nodeId)}
            detail={titleOf(exceptions[nodeId])}
            icon="oneComputer"
            onPress={() => openDeviceSettings({ id: nodeId })}
          />
        ))}
        {gone.map((nodeId) => {
          const name = nameOf(nodeId);
          return (
            <Row
              key={nodeId}
              title={t`Forget the choice for ${name}`}
              detail={titleOf(exceptions[nodeId])}
              icon="delete"
              trailing={null}
              onPress={() => onForget(nodeId)}
            />
          );
        })}
      </Group>
    </Reveal>
  );
}

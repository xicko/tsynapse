import type { Device, Node } from '@tsynapse/api';
import { Card, Problem, Reveal, Section, SmoothHeight, Text } from '@tsynapse/ui';
import { View, YStack } from 'tamagui';

import { capabilityName, sentence, type Lack } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { isRemovable, RemoveComputer } from '@/features/nodes/remove-computer';
import { Allowed, Withheld } from '@/features/nodes/trust';
import { UpdateNote, UpdateSwitch } from '@/features/nodes/updates';
import { useTellMissing } from '@/queries/missing-parts';
import { timeAgo } from '@/time/format-time';

import { isComputer } from './device-facts';
import { FactRow } from './fact-section';

export function linkOf({ connected, disconnectedAt }: Node, now: number): string {
  if (connected) return 'Connected';
  return disconnectedAt ? `Last seen ${timeAgo(disconnectedAt, now)}` : 'Not connected';
}

function Unavailable({ capability, reason }: Lack) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" fontWeight="500" color="$warningText">
        {`Not available: ${capabilityName(capability)}`}
      </Text>
      <Text fontSize="$2" color="$textMuted" select="text">
        {sentence(reason)}
      </Text>
    </YStack>
  );
}

type ComputerProps = { readonly node: Node; readonly now: number };

function Computer({ node, now }: ComputerProps) {
  return (
    <Section label="tsynapse on this computer">
      <YStack gap="$3">
        <Card p={0}>
          <SmoothHeight>
            <YStack px="$4" py="$2" gap="$3">
              <View gap="$1">
                <FactRow label="State" icon="state" value={linkOf(node, now)} />
                <FactRow label="Version" icon="version" value={node.version} />
              </View>
              {node.problem ? <Problem lasts>{node.problem}</Problem> : null}
              <UpdateNote node={node} />
              {node.withheldCapabilities.map((withheld) => (
                <Withheld key={withheld.capability} node={node} withheld={withheld} />
              ))}
              {node.unavailableCapabilities?.map((lack) => (
                <Unavailable key={lack.capability} {...lack} />
              ))}
              {node.trust?.given.map((given) => (
                <Allowed key={given.capability} node={node} given={given} now={now} />
              ))}
            </YStack>
          </SmoothHeight>
        </Card>
        <UpdateSwitch node={node} />
        {isRemovable(node, now) ? <RemoveComputer node={node} /> : null}
      </YStack>
    </Section>
  );
}

type ComputerSectionProps = { readonly device: Pick<Device, 'id' | 'os'>; readonly now: number };

export function ComputerSection({ device, now }: ComputerSectionProps) {
  const nodes = useNodes();
  const node = nodes.data?.find(({ id }) => id === device.id);
  useTellMissing(nodes, 'tsynapse on this computer', isComputer(device));
  return (
    <Reveal open={node !== undefined} inGap="$4">
      {node ? <Computer node={node} now={now} /> : null}
    </Reveal>
  );
}

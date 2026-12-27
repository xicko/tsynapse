import { t } from '@lingui/core/macro';
import type { Device, Node } from '@tsynapse/api';
import { Card, Problem, Reveal, RoomForPictures, Section, SmoothHeight } from '@tsynapse/ui';
import { View, YStack } from 'tamagui';

import { capabilityIcon, capabilityName } from '@/features/nodes/capabilities';
import { NodeNote } from '@/features/nodes/node-note';
import { useNodes } from '@/features/nodes/nodes-queries';
import { isRemovable, RemoveComputer } from '@/features/nodes/remove-computer';
import { Allowed, Withheld } from '@/features/nodes/trust';
import { UpdateNote, UpdateSwitch } from '@/features/nodes/updates';
import { useTellMissing } from '@/queries/missing-parts';
import { sentence } from '@/sentences/sentence';
import { timeAgo } from '@/time/format-time';

import { isComputer } from './device-facts';
import { FactRow, leastLetters } from './fact-section';

export function linkOf({ connected, disconnectedAt }: Node, now: number): string {
  if (connected) return t`Connected`;
  return disconnectedAt
    ? t`Last seen ${{ timeAgo: timeAgo(disconnectedAt, now) }}`
    : t`Not connected`;
}

type ComputerProps = { readonly node: Node; readonly now: number };

function Computer({ node, now }: ComputerProps) {
  return (
    <Section label={t`tsynapse on this computer`}>
      <YStack gap="$3">
        <Card p={0}>
          <SmoothHeight>
            <RoomForPictures leastLetters={leastLetters}>
              <YStack px="$4" py="$2" gap="$3">
                <View gap="$1">
                  <FactRow label={t`State`} icon="state" value={linkOf(node, now)} />
                  <FactRow label={t`Version`} icon="version" value={node.version} />
                </View>
                {node.problem ? <Problem lasts>{node.problem}</Problem> : null}
                <UpdateNote node={node} />
                {node.withheldCapabilities.map((withheld) => (
                  <Withheld key={withheld.capability} node={node} withheld={withheld} />
                ))}
                {node.unavailableCapabilities?.map((lack) => (
                  <NodeNote
                    key={lack.capability}
                    icon={capabilityIcon(lack.capability)}
                    title={t`Not available: ${{ capabilityName: capabilityName(lack.capability) }}`}
                    tone="$warningText"
                    detail={sentence(lack.reason)}
                  />
                ))}
                {node.trust?.given.map((given) => (
                  <Allowed key={given.capability} node={node} given={given} now={now} />
                ))}
              </YStack>
            </RoomForPictures>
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
  useTellMissing(nodes, t`tsynapse on this computer`, isComputer(device));
  return (
    <Reveal open={node !== undefined} inGap="$4">
      {node ? <Computer node={node} now={now} /> : null}
    </Reveal>
  );
}

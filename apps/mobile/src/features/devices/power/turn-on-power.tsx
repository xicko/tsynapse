import type { Device } from '@tsynapse/api';
import { CircleHelp } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, View, YStack } from 'tamagui';

import { useNode } from '@/features/nodes/nodes-queries';

import { CopyRow } from '../copy-button';
import { isComputer } from '../device-facts';
import { offersPower } from './power-view';
import { commandToTurnOn, howToTurnOn } from './turn-on';

export function TurnOnPower({ device }: { readonly device: Device }) {
  const node = useNode(device.id);
  const [helps, setHelps] = useState(false);
  if (!node || !isComputer(device) || device.hostsHub || offersPower(device, node)) return null;
  const command = commandToTurnOn(node);
  return (
    <View>
      <Group>
        <Row
          title="Turn on sleep and shutdown"
          icon={CircleHelp}
          onPress={() => setHelps(!helps)}
        />
      </Group>
      <Reveal open={helps} inGap="$2">
        <YStack gap="$2" pt="$2">
          <Text fontSize="$2" color="$textMuted">
            {howToTurnOn(device, node)}
          </Text>
          <Text fontSize="$2" color="$color" select="text">
            {command}
          </Text>
          <Group>
            <CopyRow label="Copy the command" text={command} />
          </Group>
        </YStack>
      </Reveal>
    </View>
  );
}

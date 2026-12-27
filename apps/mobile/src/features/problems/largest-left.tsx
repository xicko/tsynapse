import type { Device } from '@tsynapse/api';
import { Button, Reveal } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Text, YStack } from 'tamagui';

import { useLeftByAgents } from '@/features/devices/left-by-agents/left-by-agents-queries';
import { largestOf, leftByAgents } from '@/features/devices/left-by-agents/left-by-agents-words';
import { useNode } from '@/features/nodes/nodes-queries';

export function LargestLeft({ deviceId }: { readonly deviceId: Device['id'] }) {
  const node = useNode(deviceId);
  const isAsked = node?.connected === true && node.capabilities.includes('agent');
  const { data } = useLeftByAgents(deviceId, isAsked);
  const largest = data && largestOf(data);
  return (
    <Reveal open={largest !== undefined} inGap="$2.5">
      <YStack gap="$2.5" items="flex-start">
        <Text color="$color">{`The largest that agents left there: ${largest}.`}</Text>
        <Button
          aria-label={`${leftByAgents} on ${node?.displayName}`}
          onPress={() =>
            router.push({ pathname: '/devices/left/[deviceId]', params: { deviceId } })
          }
        >
          {leftByAgents}
        </Button>
      </YStack>
    </Reveal>
  );
}

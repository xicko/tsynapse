import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { largeCachesOf } from '@/features/devices/left-by-agents/build-cache-words';
import { useLeftByAgents } from '@/features/devices/left-by-agents/left-by-agents-queries';
import { largestOf, leftByAgents } from '@/features/devices/left-by-agents/left-by-agents-words';
import { isTooOld } from '@/features/devices/vitals/vital-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

export function LargestLeft({ deviceId }: { readonly deviceId: Device['id'] }) {
  const nodes = useNodes();
  useTellMissing(nodes, t`computers`);
  const node = nodes.data?.find(({ id }) => id === deviceId);
  const isAsked = node?.connected === true && node.capabilities.includes('agent');
  const query = useLeftByAgents(deviceId, isAsked);
  useTellMissing(query, t`what agents left`, !isTooOld(query.error));
  const largest = query.data && largestOf(query.data);
  const caches = query.data && largeCachesOf(query.data);
  const computer = node?.displayName ?? '';
  return (
    <Reveal open={largest !== undefined || caches !== undefined} inGap="$2.5">
      <YStack gap="$2.5" items="flex-start">
        {largest ? (
          <Text color="$color">{t`The largest that agents left there: ${largest}.`}</Text>
        ) : null}
        {caches ? <Text color="$color">{t`Large caches of builds there: ${caches}.`}</Text> : null}
        <Button
          aria-label={t`Left by agents on ${computer}`}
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

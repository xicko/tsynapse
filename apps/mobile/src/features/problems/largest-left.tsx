import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Reveal, Text } from '@tsynapse/ui';
import { FolderGit2 } from '@tamagui/lucide-icons';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { QuietButton, QuietButtons } from '@/components/quiet-button';
import { largeCachesOf } from '@/features/devices/left-by-agents/build-cache-words';
import { useLeftByAgents } from '@/features/devices/left-by-agents/left-by-agents-queries';
import {
  isMeasuring,
  largestOf,
  leftByAgents,
} from '@/features/devices/left-by-agents/left-by-agents-words';
import { isTooOld } from '@/features/devices/vitals/vital-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useCameLate } from '@/queries/arrives-together';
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
  const isSomething = largest !== undefined || caches !== undefined;
  const isComing = query.isLoading || (query.data !== undefined && isMeasuring(query.data));
  const isLate = useCameLate(isSomething);
  const staysOpen = useCameLate(isAsked && !isComing && !isSomething);
  const computer = node?.displayName ?? '';
  return (
    <Reveal open={isAsked && (isComing || isSomething || staysOpen)} inGap="$2.5">
      <YStack gap="$2.5" items="flex-start">
        {largest && !isLate ? (
          <Text color="$color">{t`The largest that agents left there: ${largest}.`}</Text>
        ) : null}
        {caches && !isLate ? (
          <Text color="$color">{t`Large caches of builds there: ${caches}.`}</Text>
        ) : null}
        <QuietButtons>
          <QuietButton
            icon={FolderGit2}
            aria-label={t`Left by agents on ${computer}`}
            onPress={() =>
              router.push({ pathname: '/devices/left/[deviceId]', params: { deviceId } })
            }
          >
            {leftByAgents}
          </QuietButton>
        </QuietButtons>
      </YStack>
    </Reveal>
  );
}

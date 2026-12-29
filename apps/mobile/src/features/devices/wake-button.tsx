import { t } from '@lingui/core/macro';
import { Problem, Reveal, Row } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { problemOf } from '@/hub/failure';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { useDevices } from './devices-queries';
import { useWake, type Sleeper } from './use-wake';
import { whoWakes, whyNobodyWakes } from './wake-help';

export function WakeButton({ device }: { readonly device: Sleeper }) {
  const { wake, sending, waking, result, error } = useWake(device);
  const devices = useItemsOf(useDevices(), t`devices`);
  const now = useNow();
  const before = [whoWakes(device, devices, now), result?.text].filter(Boolean).join('. ');
  return (
    <YStack>
      <Row
        title={waking ? t`Waking…` : t`Wake on LAN`}
        detail={sending ? undefined : waking ? result?.text : before}
        icon="power"
        busy={waking}
        disabled={!waking && whyNobodyWakes(device) !== undefined}
        trailing={null}
        onPress={wake}
      />
      <Reveal open={error !== null}>
        <YStack px="$4" pb="$2.5" bg="$surface">
          <Problem>{problemOf(error)}</Problem>
        </YStack>
      </Reveal>
    </YStack>
  );
}

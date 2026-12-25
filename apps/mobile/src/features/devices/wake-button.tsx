import { Power } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useNow } from '@/time/use-now';

import { Problem } from './problem';
import { useDevices } from './devices-queries';
import { useWake, type Sleeper } from './use-wake';
import { whoWakes, whyNobodyWakes } from './wake-help';

export function WakeButton({ device }: { readonly device: Sleeper }) {
  const { wake, sending, waking, result, error } = useWake(device);
  const { data: devices = [] } = useDevices();
  const now = useNow();
  const before = [whoWakes(device, devices, now), result?.text].filter(Boolean).join('. ');
  return (
    <YStack>
      <Row
        title={waking ? 'Waking…' : 'Wake on LAN'}
        detail={sending ? undefined : waking ? result?.text : before}
        icon={Power}
        busy={waking}
        disabled={!waking && whyNobodyWakes(device) !== undefined}
        trailing={null}
        onPress={wake}
      />
      {error ? (
        <YStack px="$4" pb="$2.5" bg="$surface">
          <Problem message={failureMessage(error)} />
        </YStack>
      ) : null}
    </YStack>
  );
}

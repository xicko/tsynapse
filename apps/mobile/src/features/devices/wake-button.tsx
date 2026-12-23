import { Power } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { Problem } from './problem';
import { useWake, type Sleeper } from './use-wake';

export function WakeButton({ device }: { readonly device: Sleeper }) {
  const { wake, sending, waking, result, error } = useWake(device);
  return (
    <YStack>
      <Row
        title={waking ? 'Waking…' : 'Wake on LAN'}
        detail={sending ? undefined : result?.text}
        icon={Power}
        busy={waking}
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

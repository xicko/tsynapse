import { CheckCircle2, XCircle } from '@tamagui/lucide-icons';
import { View } from 'tamagui';

import { useEventsStatus } from './use-events-status';

export function ConnectionIndicator() {
  const connected = useEventsStatus() === 'open';
  return (
    <View
      role="status"
      aria-label={connected ? 'Connected to the hub' : 'Not connected to the hub'}
      mr="$4"
      items="center"
      justify="center"
    >
      {connected ? <CheckCircle2 color="$successText" /> : <XCircle color="$dangerText" />}
    </View>
  );
}

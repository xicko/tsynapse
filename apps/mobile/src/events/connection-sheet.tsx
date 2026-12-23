import { Globe, RefreshCw, SquareArrowOutUpRight } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { Text } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { openScreen } from '@/features/services/open-screen';
import { useHub } from '@/hub/hub-session';
import { useOffline } from '@/hub/use-offline';

import { useEventsStatus } from './use-events-status';

const sheetId = 'connection-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'connection-sheet': SheetDefinition;
  }
}

function explain(connected: boolean, offline: boolean): string {
  if (connected) return 'The hub answers again.';
  if (offline) return 'Turn on Wi-Fi or mobile data. The app connects by itself.';
  return 'Check that Tailscale is on, here and on the computer that runs the hub. The app keeps trying by itself.';
}

const close = () => SheetManager.hide(sheetId);

export function ConnectionSheet() {
  const { hubUrl, events } = useHub();
  const connected = useEventsStatus() === 'open';
  const offline = useOffline();
  const { tailscale } = tsynapseNative;
  return (
    <BottomSheet
      id={sheetId}
      title={
        connected ? 'Connected' : offline ? 'This device is offline' : 'No connection to the hub'
      }
      subtitle={hubUrl}
    >
      <Text role="status" color="$textMuted">
        {explain(connected, offline)}
      </Text>
      <Group>
        <Row
          title="Try again now"
          icon={RefreshCw}
          trailing={null}
          disabled={connected}
          onPress={events.reconnect}
        />
        {tailscale ? (
          <Row
            title="Open Tailscale"
            icon={SquareArrowOutUpRight}
            onPress={() => openScreen(tailscale.open)}
          />
        ) : null}
        <Row
          title="Change hub address"
          icon={Globe}
          onPress={() => void close().then(() => SheetManager.show('hub-address-sheet'))}
        />
      </Group>
    </BottomSheet>
  );
}

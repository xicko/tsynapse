import { Globe, Link2, RefreshCw, SquareArrowOutUpRight } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { Text } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { useWaitingChanges } from '@/changes/use-pending-changes';
import { connectTailscale } from '@/features/services/connect-tailscale';
import { openScreen } from '@/features/services/open-screen';
import { useHub } from '@/hub/hub-session';
import { useTailnetStore } from '@/hub/tailnet';
import { clockTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ExitNodeNote } from './exit-node-note';
import { OtherAddressNote } from './other-address-note';
import { useShownAge } from './shown-age';
import { useEventsStatus } from './use-events-status';
import { useReach, type Reach } from './use-reach';

const sheetId = 'connection-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'connection-sheet': SheetDefinition;
  }
}

const connectedText = { title: 'Connected', message: 'The hub answers again.' };
const noHub = {
  title: 'No connection to the hub',
  message:
    'Check that Tailscale is on, here and on the computer that runs the hub. The app keeps trying by itself.',
};

const textFor: Readonly<Record<Reach, { readonly title: string; readonly message: string }>> = {
  ok: noHub,
  'no-hub': noHub,
  'no-tailnet': {
    title: 'Tailscale is off',
    message: 'The hub can only be reached through it. The app connects by itself once it is on.',
  },
  'no-network': {
    title: 'This device is offline',
    message: 'Turn on Wi-Fi or mobile data. The app connects by itself.',
  },
};

const close = () => SheetManager.hide(sheetId);

function useWhatWaits(): string {
  const updatedAt = useShownAge();
  const waiting = useWaitingChanges();
  const now = useNow();
  const age =
    updatedAt !== undefined &&
    `The page shows what was known at ${clockTime(updatedAt, now)}, ${timeAgo(new Date(updatedAt).toISOString(), now)}.`;
  const changes =
    waiting === 1
      ? 'One change of yours waits and is sent when the hub is back.'
      : waiting > 1 && `${waiting} changes of yours wait and are sent when the hub is back.`;
  return [age, changes].filter(Boolean).join(' ');
}

export function ConnectionSheet() {
  const { hubUrl, events } = useHub();
  const connected = useEventsStatus() === 'open';
  const canConnect = useTailnetStore(({ state }) => state === 'off');
  const reach = useReach();
  const { title, message } = connected ? connectedText : textFor[reach];
  const whatWaits = useWhatWaits();
  const { tailscale } = tsynapseNative;
  return (
    <BottomSheet id={sheetId} title={title} subtitle={hubUrl}>
      <Text role="status" color="$textMuted">
        {message}
      </Text>
      {connected || !whatWaits ? null : <Text color="$textMuted">{whatWaits}</Text>}
      <ExitNodeNote inGap="$4" />
      <OtherAddressNote inGap="$4" />
      <Group>
        {tailscale && reach === 'no-tailnet' && canConnect ? (
          <Row
            title="Connect Tailscale"
            icon={Link2}
            trailing={null}
            onPress={() => connectTailscale(tailscale)}
          />
        ) : null}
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

import { plural, t } from '@lingui/core/macro';
import { BottomSheet, Group, Row, Text } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { tsynapseNative } from 'tsynapse-native';

import { useWaitingChanges } from '@/changes/use-pending-changes';
import { connectTailscale } from '@/features/services/connect-tailscale';
import { openScreen } from '@/features/services/open-screen';
import { useHub } from '@/hub/hub-session';
import { useTailnetStore } from '@/hub/tailnet';
import { openSheet } from '@/sheets/open-sheet';
import { clockTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ExitNodeNote } from './exit-node-note';
import { OtherAddressNote } from './other-address-note';
import { useShownAge } from './shown-age';
import { useEventsStatus } from './use-events-status';
import { useReach, type Reach } from './use-reach';

const sheetId = 'connection-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'connection-sheet': SheetDefinition;
  }
}

const connectedText = { title: t`Connected`, message: t`The hub answers again.` };
const noHub = {
  title: t`No connection to the hub`,
  message: t`Check that Tailscale is on, here and on the computer that runs the hub. The app keeps trying by itself.`,
};

const textFor: Readonly<Record<Reach, { readonly title: string; readonly message: string }>> = {
  ok: noHub,
  'no-hub': noHub,
  'no-tailnet': {
    title: t`Tailscale is off`,
    message: t`The hub can only be reached through it. The app connects by itself once it is on.`,
  },
  'no-network': {
    title: t`This device is offline`,
    message: t`Turn on Wi-Fi or mobile data. The app connects by itself.`,
  },
};

function ageOfThePage(updatedAt: number, now: number): string {
  const known = clockTime(updatedAt, now);
  const ago = timeAgo(new Date(updatedAt).toISOString(), now);
  return t`The page shows what was known at ${known}, ${ago}.`;
}

function useWhatWaits(): string {
  const updatedAt = useShownAge();
  const waiting = useWaitingChanges();
  const now = useNow();
  const changes =
    waiting > 0 &&
    plural(waiting, {
      one: 'One change of yours waits and is sent when the hub is back.',
      other: '# changes of yours wait and are sent when the hub is back.',
    });
  return [updatedAt !== undefined && ageOfThePage(updatedAt, now), changes]
    .filter(Boolean)
    .join(' ');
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
            title={t`Connect Tailscale`}
            icon="connect"
            trailing={null}
            onPress={() => connectTailscale(tailscale)}
          />
        ) : null}
        <Row
          title={t`Try again now`}
          icon="again"
          trailing={null}
          disabled={connected}
          onPress={events.reconnect}
        />
        {tailscale ? (
          <Row title={t`Open Tailscale`} icon="open" onPress={() => openScreen(tailscale.open)} />
        ) : null}
        <Row
          title={t`Change hub address`}
          icon="address"
          onPress={() => void openSheet('hub-address-sheet')}
        />
      </Group>
    </BottomSheet>
  );
}

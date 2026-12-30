import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';

import { openDeviceSettings } from '@/features/devices/open-device';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { useAdbConnections, useConnectAdb } from './adb-connections';
import { findMissingNode } from './missing-node';
import { explain, offlineSince, toDevices, wayOutOf, type WayOut } from './obstacles';
import { useConnectsByItself } from './use-connects-by-itself';

export type PhoneConnection =
  | { readonly kind: 'checking' | 'connecting'; readonly text: string }
  | { readonly kind: 'ready' | 'resting'; readonly text: string }
  | {
      readonly kind: 'missing' | 'unknown';
      readonly text: string;
      readonly note?: string | undefined;
      readonly wayOut: WayOut | undefined;
    };

export const resting = t`Connects with the next action`;

export function usePhoneConnection(device: Device): PhoneConnection {
  const focused = useIsFocused();
  const now = useNow();
  const { api } = useHub();
  const { id: deviceId, displayName, online } = device;
  const { data: connections, error: unread } = useAdbConnections(focused ? deviceId : undefined);
  const known = useNodes();
  useTellMissing(known, t`computers`);
  const nodes = known.data;
  const { connect, connecting, answer, refusal, forgetAttempt } = useConnectAdb(deviceId);

  const found = connections?.filter((connection) => connection.deviceId === deviceId) ?? [];
  const listed = found.find(({ state }) => state === 'device');
  const isReachable = online || Boolean(listed?.cable) || answer?.state === 'device';
  const ready = isReachable ? listed : undefined;
  const asking = [answer, ...found].find((connection) => connection?.state === 'unauthorized');
  const missing = ready ? undefined : findMissingNode(nodes);
  const isKnown = connections !== undefined && nodes !== undefined;
  useConnectsByItself({
    deviceId,
    focused,
    online,
    isReady: ready !== undefined,
    isMissing: missing?.text !== undefined,
    mayConnect: isKnown && !asking && !connecting,
    connect,
    forgetAttempt,
  });

  const nameOf = (nodeId: string) =>
    nodes?.find(({ id }) => id === nodeId)?.displayName ?? t`the computer`;
  const retry = { label: t`Try again`, onPress: connect };

  if (connecting) return { kind: 'connecting', text: t`Connecting…` };
  if (ready) {
    const computer = nameOf(ready.nodeId);
    const text = ready.cable
      ? t`Connected through ${computer}, by cable`
      : t`Connected through ${computer}`;
    return { kind: 'ready', text };
  }
  if (missing) {
    const { text, node } = missing;
    const wayOut = node
      ? {
          label: t`Show ${{ computer: node.displayName }}`,
          onPress: () => openDeviceSettings(node),
        }
      : toDevices;
    return { kind: 'missing', text, wayOut };
  }
  if (refusal) {
    const wayOut = wayOutOf(refusal, device, api, connect);
    return { kind: 'missing', text: explain(refusal, device, now), wayOut };
  }
  if (!online) return { kind: 'missing', text: offlineSince(device, now), wayOut: retry };
  if (asking) {
    const text = t`Allow ${{ computer: nameOf(asking.nodeId) }} on the screen of ${displayName}. Tick “Always allow from this computer”, or it asks every time, not only after 7 days without use.`;
    const { fingerprint } = asking;
    const note = fingerprint && t`The fingerprint there has to be ${fingerprint}.`;
    return { kind: 'missing', text, note, wayOut: retry };
  }
  if (unread && !connections) {
    return { kind: 'unknown', text: explain(unread, device, now), wayOut: retry };
  }
  if (!connections) return { kind: 'checking', text: t`Checking…` };
  return { kind: 'resting', text: resting };
}

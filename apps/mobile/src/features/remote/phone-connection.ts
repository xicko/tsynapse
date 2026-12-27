import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import { useEffect, useRef } from 'react';

import { openDeviceSettings } from '@/features/devices/open-device';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { useAdbConnections, useConnectAdb } from './adb-connections';
import { remoteKeys } from './keys';
import { findMissingNode } from './missing-node';
import { explain, offlineSince, toDevices, wayOutOf, type WayOut } from './obstacles';

export type PhoneConnection =
  | { readonly kind: 'checking' | 'connecting'; readonly text: string }
  | { readonly kind: 'ready' | 'resting'; readonly text: string }
  | {
      readonly kind: 'missing' | 'unknown';
      readonly text: string;
      readonly wayOut: WayOut | undefined;
    };

export const resting = t`Connects with the next action`;

const nodeKeepsIdleFor = 10 * 60_000;

export function usePhoneConnection(device: Device): PhoneConnection {
  const focused = useIsFocused();
  const queryClient = useQueryClient();
  const now = useNow();
  const { data: connections, error: unread } = useAdbConnections(focused ? device.id : undefined);
  const known = useNodes();
  useTellMissing(known, t`computers`);
  const nodes = known.data;
  const { connect, connecting, answer, refusal, forgetAttempt } = useConnectAdb(device.id);
  const tried = useRef(false);
  const readyAt = useRef(0);
  const before = useRef({ focused, online: device.online });
  const { id: deviceId, displayName, online } = device;

  const found = connections?.filter((connection) => connection.deviceId === deviceId) ?? [];
  const listed = found.find(({ state }) => state === 'device');
  const ready =
    listed !== undefined && (online || Boolean(listed.cable) || answer?.state === 'device');
  const asking = [answer, ...found].find((connection) => connection?.state === 'unauthorized');
  const missing = ready ? undefined : findMissingNode(nodes);
  const missingNode = missing?.text;
  const mayConnect =
    focused && online && connections !== undefined && nodes !== undefined && !missingNode;
  const connectsNow = mayConnect && !ready && !asking && !connecting;

  useEffect(() => {
    if (ready) {
      readyAt.current = Date.now();
      return () => {
        if (Date.now() - readyAt.current < nodeKeepsIdleFor) tried.current = false;
      };
    }
    return undefined;
  }, [ready]);

  useEffect(() => {
    if (!focused || !online || missingNode !== undefined) tried.current = false;
  }, [focused, online, missingNode]);

  useEffect(() => {
    if (!connectsNow || tried.current) return;
    tried.current = true;
    connect();
  }, [connectsNow, connect]);

  useEffect(() => {
    if ((ready && online) || missingNode !== undefined) forgetAttempt();
  }, [ready, online, missingNode, forgetAttempt]);

  useEffect(() => {
    const last = before.current;
    before.current = { focused, online };
    if (last.online && !online) forgetAttempt();
    if (last.online !== online || (focused && !last.focused)) {
      void queryClient.invalidateQueries({ queryKey: remoteKeys.connections });
    }
  }, [focused, online, forgetAttempt, queryClient]);

  useEffect(() => {
    if (!ready) return;
    void queryClient.refetchQueries({
      queryKey: remoteKeys.apps(deviceId),
      type: 'active',
      predicate: ({ state }) => state.status === 'error',
    });
  }, [ready, deviceId, queryClient]);

  const nameOf = (nodeId: string) =>
    nodes?.find(({ id }) => id === nodeId)?.displayName ?? t`the computer`;
  const retry = { label: t`Try again`, onPress: connect };

  if (connecting) return { kind: 'connecting', text: t`Connecting…` };
  if (ready) {
    const computer = nameOf(listed.nodeId);
    const text = listed.cable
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
    const wayOut = wayOutOf(refusal, device, connect);
    return { kind: 'missing', text: explain(refusal, device, now), wayOut };
  }
  if (!online) return { kind: 'missing', text: offlineSince(device, now), wayOut: retry };
  if (asking) {
    const text = t`Allow ${{ computer: nameOf(asking.nodeId) }} on the screen of ${displayName}.`;
    return { kind: 'missing', text, wayOut: retry };
  }
  if (unread && !connections) {
    return { kind: 'unknown', text: explain(unread, device, now), wayOut: retry };
  }
  if (!connections) return { kind: 'checking', text: t`Checking…` };
  return { kind: 'resting', text: resting };
}

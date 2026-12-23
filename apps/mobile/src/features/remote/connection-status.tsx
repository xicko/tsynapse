import { Button } from '@tsynapse/ui';
import type { AdbConnection, Device, Node } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';
import { useEffect } from 'react';
import { Spinner, Text, XStack } from 'tamagui';

import { lackOf, sentence } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';

import { useAdbConnections, useConnectAdb } from './adb-connections';

export const notConnected = 'ADB connects with the first command';

export const noAdbNode =
  'No connected computer can run ADB. Start tsyn node with the adb capability on one.';

type Status = {
  readonly text: string;
  readonly ready: boolean;
  readonly canConnect: boolean;
};

function explainMissingNode(connected: readonly Node[]): string {
  for (const { displayName, withheldCapabilities } of connected) {
    const withheld = withheldCapabilities.find(({ capability }) => capability === 'adb');
    if (withheld) return `The hub does not use ADB on ${displayName}: ${withheld.reason}.`;
  }
  for (const node of connected) {
    const lack = lackOf(node, 'adb');
    if (lack) return `ADB is not available on ${node.displayName}. ${sentence(lack.reason)}`;
  }
  return noAdbNode;
}

function statusOf(
  connection: AdbConnection | undefined,
  nodes: readonly Node[] | undefined,
  asked: string | undefined,
): Status {
  const nameOf = (nodeId: string) =>
    nodes?.find(({ id }) => id === nodeId)?.displayName ?? 'the computer';
  if (connection?.state === 'device') {
    const text = `Connected through ${nameOf(connection.nodeId)}`;
    return { text, ready: true, canConnect: false };
  }
  const connected = nodes?.filter((node) => node.connected);
  if (connected && !connected.some(({ capabilities }) => capabilities.includes('adb'))) {
    return { text: explainMissingNode(connected), ready: false, canConnect: false };
  }
  const asking = asked ?? (connection?.state === 'unauthorized' ? connection.nodeId : undefined);
  if (asking) {
    const text = `Allow ${nameOf(asking)} on its screen, then connect again.`;
    return { text, ready: false, canConnect: true };
  }
  return { text: notConnected, ready: false, canConnect: true };
}

export function ConnectionStatus({ device }: { readonly device: Device }) {
  const focused = useIsFocused();
  const {
    data: connections,
    isPending: checking,
    error: unread,
  } = useAdbConnections(focused ? device.id : undefined);
  const { data: nodes } = useNodes();
  const { connect, connecting, asking, refusal, forgetAttempt } = useConnectAdb(device.id);

  const found = connections?.filter(({ deviceId }) => deviceId === device.id) ?? [];
  const connection = found.find(({ state }) => state === 'device') ?? found[0];
  const { text, ready, canConnect } = statusOf(connection, nodes, asking);
  const waiting = connecting || checking;
  const failure = refusal ?? (connections ? null : unread);
  const problem = failure && canConnect && !waiting ? failureMessage(failure) : undefined;

  useEffect(() => {
    if (!canConnect) forgetAttempt();
  }, [canConnect, forgetAttempt]);

  return (
    <XStack
      items="center"
      justify="center"
      gap="$3"
      px="$3"
      py="$1.5"
      minH={44}
      borderBottomWidth={1}
      borderBottomColor="$borderColor"
    >
      {waiting ? <Spinner size="small" color="$color" /> : null}
      <Text
        role="status"
        shrink={1}
        select="text"
        fontSize="$2"
        color={problem ? '$dangerText' : ready ? '$successText' : '$textMuted'}
      >
        {connecting ? 'Connecting ADB…' : checking ? 'Checking ADB…' : (problem ?? text)}
      </Text>
      {canConnect && !waiting ? (
        <Button look="ghost" height={44} px="$3" onPress={connect}>
          Connect
        </Button>
      ) : null}
    </XStack>
  );
}

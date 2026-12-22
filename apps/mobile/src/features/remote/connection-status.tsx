import type { AdbConnection, Device, Node } from '@tsynapse/api';
import { Button, Spinner, Text, XStack } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';

import { useAdbConnections, useConnectAdb } from './adb-connections';

export const noAdbNode =
  'No connected computer can run ADB. Start tsyn node with the adb capability on one.';

type Status = {
  readonly text: string;
  readonly ready: boolean;
  readonly canConnect: boolean;
};

function explainMissingNode(connected: readonly Node[]): string {
  for (const { name, withheldCapabilities } of connected) {
    const withheld = withheldCapabilities.find(({ capability }) => capability === 'adb');
    if (withheld) return `The hub does not use ADB on ${name}: ${withheld.reason}.`;
  }
  return noAdbNode;
}

function statusOf(
  connection: AdbConnection | undefined,
  nodes: readonly Node[] | undefined,
): Status {
  if (connection?.state === 'device') {
    const node = nodes?.find(({ id }) => id === connection.nodeId);
    const text = `Connected through ${node?.name ?? 'a computer'}`;
    return { text, ready: true, canConnect: false };
  }
  const connected = nodes?.filter((node) => node.connected);
  if (connected && !connected.some(({ capabilities }) => capabilities.includes('adb'))) {
    return { text: explainMissingNode(connected), ready: false, canConnect: false };
  }
  if (connection?.state === 'unauthorized') {
    const text = 'Accept the debugging prompt on its screen, then connect again.';
    return { text, ready: false, canConnect: true };
  }
  return { text: 'ADB is not connected', ready: false, canConnect: true };
}

export function ConnectionStatus({ device }: { readonly device: Device }) {
  const { data: connections, isPending } = useAdbConnections();
  const { data: nodes } = useNodes();
  const { connect, connecting, answer, error } = useConnectAdb(device.id);

  const found = connections?.filter(({ deviceId }) => deviceId === device.id) ?? [];
  const connection = found.find(({ state }) => state === 'device') ?? found[0] ?? answer;
  const status = statusOf(connection, nodes);
  const waiting = connecting || (isPending && !answer);
  const text = connecting ? 'Connecting ADB…' : isPending ? 'Checking ADB…' : status.text;
  const problem = error && !connecting && !status.ready ? failureMessage(error) : undefined;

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
        color={problem ? '$red9' : status.ready ? '$green10' : '$color10'}
      >
        {problem ?? text}
      </Text>
      {status.canConnect && !waiting ? (
        <Button chromeless height={44} px="$3" onPress={connect}>
          Connect
        </Button>
      ) : null}
    </XStack>
  );
}

import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Button, EmptyState, PlatformIcon, Row } from '@tsynapse/ui';
import { View } from 'tamagui';

import { useNode } from '@/features/nodes/nodes-queries';
import { RemoveComputer } from '@/features/nodes/remove-computer';

import { linkOf } from './computer-section';
import { openDevice } from './open-device';

type GoneComputerRowProps = {
  readonly node: Node;
  readonly now: number;
  readonly shown: boolean | undefined;
};

export function GoneComputerRow({ node, now, shown }: GoneComputerRowProps) {
  return (
    <Row
      title={node.displayName}
      titleLines={1}
      shown={shown}
      detail={linkOf(node, now)}
      leading={
        <View width="$7" items="center">
          <PlatformIcon platform={node.os} />
        </View>
      }
      onPress={() => openDevice(node)}
    />
  );
}

type GoneDeviceProps = { readonly deviceId: string; readonly leave: () => void };

export function GoneDevice({ deviceId, leave }: GoneDeviceProps) {
  const node = useNode(deviceId);
  return (
    <EmptyState
      title={node?.displayName ?? t`Device not found`}
      message={t`It is not on your tailnet any more.`}
    >
      {node?.leftTailnet ? <RemoveComputer node={node} onRemoved={leave} /> : null}
      <Button onPress={leave}>{t`Go to devices`}</Button>
    </EmptyState>
  );
}

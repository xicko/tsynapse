import type { Device } from '@tsynapse/api';
import { Button, Card, FadeIn } from '@tsynapse/ui';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { useOffline } from '@/hub/use-offline';
import { useNow } from '@/time/use-now';

import { ObstacleLine } from '../obstacle-line';
import { explain, wayOutOf } from '../obstacles';

import type { ConnectionState } from './screen-connection';

type Action = { readonly label: string; readonly onPress: () => void };

type ScreenNoticeProps = {
  readonly device: Device;
  readonly state: ConnectionState;
  readonly isUnable: boolean;
  readonly onRetry: () => void;
  readonly onLeave: () => void;
};

type NoticeProps = {
  readonly title: string;
  readonly message?: string;
  readonly actions?: readonly Action[];
};

const inFront = { position: 'absolute', t: 0, r: 0, b: 0, l: 0 } as const;

function Notice({ title, message, actions = [] }: NoticeProps) {
  return (
    <YStack role="status" gap="$2">
      <Text fontWeight="600">{title}</Text>
      {message ? (
        <Text fontSize="$2" color="$textMuted">
          {message}
        </Text>
      ) : null}
      {actions.length > 0 ? (
        <XStack gap="$2" flexWrap="wrap">
          {actions.map(({ label, onPress }) => (
            <Button key={label} height={44} onPress={onPress}>
              {label}
            </Button>
          ))}
        </XStack>
      ) : null}
    </YStack>
  );
}

function NoticeOf({ device, state, isUnable, onRetry, onLeave }: ScreenNoticeProps) {
  const isOffline = useOffline();
  const now = useNow();
  const leave = { label: 'Leave', onPress: onLeave };
  if (isUnable) {
    return (
      <Notice
        title="This app cannot show video here"
        message="Update the system, or open tsynapse in another browser."
        actions={[leave]}
      />
    );
  }
  switch (state.kind) {
    case 'failed':
      return (
        <YStack gap="$2">
          <ObstacleLine
            text={explain(state.error, device, now)}
            wayOut={wayOutOf(state.error, device, onRetry)}
          />
          <Button height={44} onPress={onRetry}>
            Try again
          </Button>
        </YStack>
      );
    case 'taken':
      return (
        <Notice
          title="Open somewhere else"
          message="Another window or device shows this screen now."
          actions={[{ label: 'Take it back', onPress: onRetry }, leave]}
        />
      );
    case 'waiting':
      return (
        <Notice
          title={isOffline ? 'This device is offline' : 'Connection lost, trying again…'}
          message="What you press now is not sent."
          actions={[{ label: 'Try now', onPress: onRetry }]}
        />
      );
    case 'idle':
    case 'opening':
    case 'live':
      return (
        <XStack role="status" items="center" gap="$2.5">
          <Spinner size="small" color="$color" />
          <Text shrink={1}>{`Connecting to ${device.displayName}…`}</Text>
        </XStack>
      );
  }
}

export function ScreenNotice(props: ScreenNoticeProps) {
  return (
    <View {...inFront} items="center" justify="center" p="$4" pointerEvents="box-none">
      <FadeIn after={props.state.kind === 'opening' ? 150 : 0} style={{ maxWidth: 420 }}>
        <Card>
          <NoticeOf {...props} />
        </Card>
      </FadeIn>
    </View>
  );
}
